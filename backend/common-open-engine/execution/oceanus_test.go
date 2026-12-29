/**
 * [INPUT]: 腾讯云 SDK 的内存传输层、示例 SQL 与已有云资源标识。
 * [OUTPUT]: 校验工作空间、SQL 与元数据编码、JAR 资源、发布版本和停止类型。
 * [POS]: 不连接云端。回执丢失时验证不重放创建或启动。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func oceanusOptions(t *testing.T) OceanusOptions {
	t.Helper()
	t.Setenv("TEST_OC_ID", "offline-id")
	t.Setenv("TEST_OC_SECRET", "offline-secret")
	return OceanusOptions{Enabled: true, Environment: "pre", Region: "ap-guangzhou", Workspace: "space-test", IDEnv: "TEST_OC_ID", SecretEnv: "TEST_OC_SECRET", Jobs: map[string]OceanusJob{
		"task": {ID: "cql-test", Parallelism: 2},
		"jar":  {ID: "cql-jar", Parallelism: 4, Resource: "resource-1", ResourceVersion: 3},
	}}
}

func TestOceanusProtocol(t *testing.T) {
	opts := oceanusOptions(t)
	if _, err := opts.Connect("prod"); err == nil {
		t.Fatal("跨环境复用作业")
	}
	o, err := opts.Connect("pre")
	if err != nil {
		t.Fatal(err)
	}
	if o.Bound("unmapped") {
		t.Fatal("没有映射的任务可下发")
	}
	code, err := FlinkSQL("# 文件\n-- 用途\nCREATE TABLE T (id STRING);\nINSERT INTO T VALUES ('a;b');", nil)
	if err != nil || strings.Contains(code, "文件") || !strings.Contains(code, "'a;b'") {
		t.Fatal(code, err)
	}
	if _, err = FlinkSQL("# 只有注释", nil); err == nil {
		t.Fatal("空任务未拒绝")
	}
	spec := Flink{Task: "task", SQL: code}
	var actions []string
	state, version := 2, 0
	run, stop := 1, 2
	o.api.WithHttpTransport(offlineTransport(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		action := r.Header.Get("X-TC-Action")
		actions = append(actions, action)
		if r.Header.Get("X-TC-Version") != "2019-04-22" || r.Header.Get("X-TC-Region") != opts.Region || r.Header.Get("Authorization") == "" {
			t.Error("SDK 未签名或版本错误")
		}
		var body struct {
			WorkSpaceId, JobId, ProgramArgs string
			DefaultParallelism              int
			JobIds                          []string
			RunJobDescriptions              []struct {
				JobId                     string
				RunType, JobConfigVersion int
			}
			StopJobDescriptions []struct {
				JobId    string
				StopType int
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		if body.WorkSpaceId != opts.Workspace {
			t.Fatal("缺少工作空间")
		}
		var res string
		switch action {
		case "DescribeJobs":
			if !slices.Equal(body.JobIds, []string{"cql-test"}) {
				t.Error("作业筛选错误")
			}
			res = fmt.Sprintf(`{"Response":{"RequestId":"query","JobSet":[{"JobId":"cql-test","JobType":1,"Status":%d,"PublishedJobConfigVersion":%d,"WorkSpaceId":"space-test"}]}}`, state, version)
		case "CreateJobConfig":
			var args struct{ SqlCode, Metadata string }
			if json.Unmarshal([]byte(body.ProgramArgs), &args) != nil || body.JobId != "cql-test" || body.DefaultParallelism != 2 {
				t.Fatal("作业配置错误")
			}
			sql, err := base64.StdEncoding.DecodeString(args.SqlCode)
			if err != nil || string(sql) != code {
				t.Error("SQL 未按协议编码")
			}
			metadata, err := base64.StdEncoding.DecodeString(args.Metadata)
			if err != nil || !json.Valid(metadata) || !strings.Contains(string(metadata), "ReferenceTables") {
				t.Error("元数据缺失")
			}
			res = `{"Response":{"RequestId":"config","Version":7}}`
		case "RunJobs":
			rows := body.RunJobDescriptions
			if len(rows) != 1 || rows[0].JobId != "cql-test" || rows[0].RunType != run || rows[0].JobConfigVersion != 7 {
				t.Fatalf("运行未使用指定版本 %+v", rows)
			}
			res = `{"Response":{"RequestId":"run","JobRunningOrders":[{"JobId":"cql-test","RunningOrderId":19}]}}`
		case "StopJobs":
			rows := body.StopJobDescriptions
			if len(rows) != 1 || rows[0].JobId != "cql-test" || rows[0].StopType != stop {
				t.Error("停止类型错误")
			}
			res = `{"Response":{"RequestId":"stop"}}`
		default:
			t.Fatalf("未预期的接口 %s", action)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(res)), Header: make(http.Header), Request: r}, nil
	}))
	ctx := context.Background()
	var rec Receipt
	do := func(action, want string) {
		t.Helper()
		rec, err = o.Execute(ctx, spec, action, rec)
		if err != nil || rec.State != want {
			t.Fatalf("%s %#v %v", action, rec, err)
		}
	}
	do("check", "")
	if len(actions) != 0 {
		t.Fatal("校验请求访问云端")
	}
	do("start", "starting")
	if rec.Version != 7 || rec.Order != 19 || !slices.Equal(actions, []string{"DescribeJobs", "CreateJobConfig", "RunJobs"}) {
		t.Fatal(rec, actions)
	}
	state, version = 4, 7
	do("status", "running")
	if _, err = o.Execute(ctx, spec, "start", rec); err == nil {
		t.Fatal("重复启动")
	}
	do("pause", "pausing")
	state, run = 6, 2
	do("resume", "starting")
	state, stop = 4, 1
	do("stop", "stopping")
	state = 5
	do("status", "stopped")
	state, version = 4, 9
	do("status", "mismatch")
	if _, err = o.Execute(ctx, spec, "stop", rec); err == nil {
		t.Fatal("不允许停止其他版本")
	}
}

func TestOceanusJarAndUnknown(t *testing.T) {
	opt := oceanusOptions(t)
	o, err := opt.Connect("pre")
	if err != nil {
		t.Fatal(err)
	}
	jar := Flink{Task: "jar", Jar: true, URI: "oceanus://resource-1/3.jar", MainClass: "org.example.App", Args: "--mode prod"}
	c, err := o.config(opt.Jobs["jar"], jar)
	if err != nil || value(c.EntrypointClass) != jar.MainClass || value(c.ProgramArgs) != jar.Args ||
		len(c.ResourceRefs) != 1 || value(c.ResourceRefs[0].Version) != 3 || value(c.ResourceRefs[0].Type) != 1 {
		t.Fatal("JAR 配置无效", err)
	}
	jar.URI = "project://local/3.jar"
	if _, err = o.config(opt.Jobs["jar"], jar); err == nil {
		t.Fatal("不能直接下发本机程序包")
	}
	count := 0
	o.api.WithHttpTransport(offlineTransport(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		count++
		if count != 1 {
			return nil, errors.New("private-raw-error")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Request: r, Body: io.NopCloser(strings.NewReader(`{"Response":{"RequestId":"check","JobSet":[{"JobId":"cql-test","JobType":1,"Status":5}]}}`))}, nil
	}))
	rec, err := o.Execute(context.Background(), Flink{Task: "task", SQL: "SELECT 1"}, "start", Receipt{})
	if err == nil || strings.Contains(err.Error(), "private-raw-error") || count != 2 || rec.State != "uncertain" {
		t.Fatal("重放或原始错误泄漏", count, rec.State)
	}
}
