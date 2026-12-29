/**
 * [INPUT]: Oceanus 2019-04-22 SDK、公共变量读取器、按任务绑定的云作业及已提交的 Flink 配置。
 * [OUTPUT]: 构造 SQL 或 JAR 配置，按创建返回的版本启动，支持查态、停止、暂停和恢复。
 * [POS]: 云端只接受服务端的作业映射。异步回执和运行状态分开，不自动重放变更。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	tc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	oc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/oceanus/v20190422"
)

type Oceanus struct {
	api     *oc.Client
	options OceanusOptions
}
type Flink struct {
	Task, SQL, URI, MainClass, Args string
	Jar                             bool
}
type Receipt struct {
	Job           string `json:"job"`
	State         string `json:"state"`
	Version       uint64 `json:"version"`
	Published     int64  `json:"published"`
	ConfigRequest string `json:"configRequest,omitempty"`
	Request       string `json:"request,omitempty"`
	Order         uint64 `json:"order,omitempty"`
}

func (o OceanusOptions) Connect(runtime string) (*Oceanus, error) {
	if !o.Enabled {
		return nil, nil
	}
	if o.Environment != runtime || runtime == "" || strings.TrimSpace(o.Region) == "" || strings.TrimSpace(o.Workspace) == "" || len(o.Jobs) == 0 {
		return nil, errors.New("Oceanus 需绑定运行环境、地域、工作空间和作业")
	}
	used := map[string]bool{}
	for task, job := range o.Jobs {
		if strings.TrimSpace(task) == "" || strings.TrimSpace(job.ID) == "" || used[job.ID] || job.Parallelism == 0 {
			return nil, errors.New("Oceanus 作业绑定需唯一，并指定并行度")
		}
		if job.Metadata != "" {
			var meta map[string]json.RawMessage
			if json.Unmarshal([]byte(job.Metadata), &meta) != nil || len(meta["Metadata"]) == 0 {
				return nil, errors.New("Oceanus metadata 必须是含 Metadata 的 JSON 对象")
			}
		}
		if (job.Resource != "") != (job.ResourceVersion > 0) {
			return nil, errors.New("JAR 需同时绑定资源与版本")
		}
		used[job.ID] = true
	}
	id, key, token := o.Env.Get(o.IDEnv), o.Env.Get(o.SecretEnv), o.Env.Get(o.TokenEnv)
	if id == "" || key == "" || o.TokenEnv != "" && token == "" {
		return nil, errors.New("缺少 Oceanus 凭据")
	}
	profile := profile.NewClientProfile()
	profile.HttpProfile.ReqTimeout = 8
	profile.NetworkFailureMaxRetries = 0
	profile.UnsafeRetryOnConnectionFailure = false
	api, err := oc.NewClient(tc.NewTokenCredential(id, key, token), o.Region, profile)
	if err != nil {
		return nil, errors.New("Oceanus 客户端初始化失败")
	}
	return &Oceanus{api, o}, nil
}

func (o *Oceanus) Bound(task string) bool {
	return o != nil && o.options.Jobs[task].ID != ""
}

// Flink SQL 可包含多条建表和写入。只消除注释，保留字符串内的标点和换行。
func FlinkSQL(sql string, vars Variables) (string, error) {
	if len(sql) > 512<<10 {
		return "", errors.New("Flink SQL 超过 512 KB")
	}
	var body strings.Builder
	for sql != "" {
		rest := strings.TrimLeftFunc(sql, unicode.IsSpace)
		if rest == "" {
			break
		}
		body.WriteString(sql[:len(sql)-len(rest)])
		tok, err := ReadToken(rest)
		if err != nil {
			return "", err
		}
		sql = rest[len(tok.Text):]
		if tok.Comment && !strings.HasPrefix(tok.Text, "/*+") {
			body.WriteByte(' ')
		} else {
			body.WriteString(tok.Text)
		}
	}
	text := strings.TrimSpace(body.String())
	if strings.Trim(text, "; \r\n\t") == "" {
		return "", errors.New("Flink SQL 不能为空")
	}
	return vars.BindSQL(text)
}

func (o *Oceanus) config(job OceanusJob, spec Flink) (*oc.CreateJobConfigRequest, error) {
	req := oc.NewCreateJobConfigRequest()
	req.WorkSpaceId = &o.options.Workspace
	req.JobId = &job.ID
	req.DefaultParallelism = &job.Parallelism
	if spec.Jar {
		expected := fmt.Sprintf("oceanus://%s/%d.jar", job.Resource, job.ResourceVersion)
		if job.Resource == "" || spec.URI != expected || spec.MainClass == "" {
			return nil, errors.New("JAR 地址、入口类或已绑定的云资源版本不匹配")
		}
		req.EntrypointClass = &spec.MainClass
		req.ProgramArgs = &spec.Args
		req.ResourceRefs = []*oc.ResourceRef{{ResourceId: &job.Resource, Version: &job.ResourceVersion, Type: ptr(int64(1))}}
	} else {
		if strings.TrimSpace(spec.SQL) == "" || job.Resource != "" {
			return nil, errors.New("请核对 SQL 内容及作业类型")
		}
		metadata := job.Metadata
		if metadata == "" {
			metadata = `{"Metadata":{"ReferenceTables":[],"Variables":[]}}`
		}
		encode := base64.StdEncoding.EncodeToString
		payload, err := json.Marshal(map[string]string{"SqlCode": encode([]byte(spec.SQL)), "Metadata": encode([]byte(metadata))})
		if err != nil {
			return nil, err
		}
		req.ProgramArgs = ptr(string(payload))
	}
	return req, nil
}

var jobStates = map[int64]string{1: "new", 2: "draft", 3: "changing", 4: "running", 5: "stopped", 6: "paused", -1: "failed"}

func (o *Oceanus) inspect(ctx context.Context, job OceanusJob, jar bool, old Receipt) (Receipt, error) {
	q := oc.NewDescribeJobsRequest()
	q.WorkSpaceId = &o.options.Workspace
	q.JobIds = []*string{&job.ID}
	res, err := o.api.DescribeJobsWithContext(ctx, q)
	if err != nil || res == nil || res.Response == nil || len(res.Response.JobSet) != 1 {
		return old, errors.New("Oceanus 查态失败，请核对作业和权限")
	}
	info := res.Response.JobSet[0]
	if info == nil || value(info.JobId) != job.ID || info.WorkSpaceId != nil && *info.WorkSpaceId != o.options.Workspace {
		return old, errors.New("Oceanus 作业与工作空间不匹配")
	}
	if value(info.JobType) != 1 && !jar || value(info.JobType) != 2 && jar {
		return old, errors.New("Oceanus 作业类型不匹配")
	}
	if old.Job != job.ID {
		old = Receipt{Job: job.ID}
	}
	old.Published = value(info.PublishedJobConfigVersion)
	old.State = jobStates[value(info.Status)]
	old.Request = value(res.Response.RequestId)
	if old.State == "" {
		return old, errors.New("云端状态无法识别")
	}
	if old.State == "running" && old.Version > 0 && uint64(old.Published) != old.Version {
		old.State = "mismatch"
	}
	return old, nil
}

func (o *Oceanus) Execute(ctx context.Context, spec Flink, action string, prior Receipt) (Receipt, error) {
	if !o.Bound(spec.Task) {
		return prior, errors.New("未绑定 Oceanus 作业")
	}
	job := o.options.Jobs[spec.Task]
	if action == "check" {
		_, err := o.config(job, spec)
		return prior, err
	}
	now, err := o.inspect(ctx, job, spec.Jar, prior)
	if err != nil || action == "status" {
		return now, err
	}
	if now.State == "changing" || now.State == "mismatch" {
		return now, errors.New("Oceanus 操作中或运行版本不一致，请先核对")
	}
	switch action {
	case "start", "resume":
		kind := int64(1)
		if action == "start" {
			if now.State != "new" && now.State != "draft" && now.State != "stopped" && now.State != "failed" {
				return now, errors.New("启动前请先核对作业已停止")
			}
			config, err := o.config(job, spec)
			if err != nil {
				return now, err
			}
			saved, err := o.api.CreateJobConfigWithContext(ctx, config)
			if err != nil || saved == nil || saved.Response == nil || value(saved.Response.Version) == 0 {
				return uncertain(now)
			}
			now.Version = *saved.Response.Version
			now.ConfigRequest = value(saved.Response.RequestId)
			now.Order = 0
		} else {
			if now.State != "paused" || now.Published <= 0 || uint64(now.Published) != now.Version {
				return now, errors.New("仅支持恢复本平台暂停且版本匹配的作业")
			}
			kind = 2
		}
		run := oc.NewRunJobsRequest()
		run.WorkSpaceId = &o.options.Workspace
		run.RunJobDescriptions = []*oc.RunJobDescription{{JobId: &job.ID, RunType: &kind, JobConfigVersion: &now.Version}}
		out, err := o.api.RunJobsWithContext(ctx, run)
		if err != nil || out == nil || out.Response == nil || value(out.Response.RequestId) == "" {
			return uncertain(now)
		}
		now.Request = *out.Response.RequestId
		now.State = "starting"
		for _, order := range out.Response.JobRunningOrders {
			if order == nil || value(order.JobId) != job.ID {
				return uncertain(now)
			}
			now.Order = value(order.RunningOrderId)
		}
	case "pause", "stop":
		if now.State != "running" && !(action == "stop" && now.State == "paused") {
			return now, errors.New("作业未运行")
		}
		if now.Version == 0 || uint64(now.Published) != now.Version {
			return now, errors.New("仅能停止本平台启动且版本匹配的作业")
		}
		kind := int64(1)
		now.State = "stopping"
		if action == "pause" {
			kind = 2
			now.State = "pausing"
		}
		q := oc.NewStopJobsRequest()
		q.WorkSpaceId = &o.options.Workspace
		q.StopJobDescriptions = []*oc.StopJobDescription{{JobId: &job.ID, StopType: &kind}}
		out, err := o.api.StopJobsWithContext(ctx, q)
		if err != nil || out == nil || out.Response == nil || value(out.Response.RequestId) == "" {
			return uncertain(now)
		}
		now.Request = *out.Response.RequestId
	default:
		return now, errors.New("未知 Oceanus 操作")
	}
	return now, nil
}

func uncertain(r Receipt) (Receipt, error) {
	r.State = "uncertain"
	return r, errors.New("Oceanus 变更结果待核对，请查询云端状态，切勿重复提交")
}
