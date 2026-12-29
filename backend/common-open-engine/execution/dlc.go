/**
 * [INPUT]: 腾讯云 DLC 2021-01-25 Go SDK、单条已校验的 SQL 和运行上下文。
 * [OUTPUT]: Run 提交一次，按任务 ID 查状态，取消时确认终态。按需读取有限行集。
 * [POS]: PDG 和 PDQ 的云执行边界。不向调用方传播云端原始错误或 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	tcerrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	dlc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dlc/v20210125"
)

type client interface {
	CreateTasksWithContext(context.Context, *dlc.CreateTasksRequest) (*dlc.CreateTasksResponse, error)
	DescribeTasksWithContext(context.Context, *dlc.DescribeTasksRequest) (*dlc.DescribeTasksResponse, error)
	DescribeTaskResultWithContext(context.Context, *dlc.DescribeTaskResultRequest) (*dlc.DescribeTaskResultResponse, error)
	CancelTaskWithContext(context.Context, *dlc.CancelTaskRequest) (*dlc.CancelTaskResponse, error)
}

type DLC struct {
	api     client
	options Options
	gate    string
	poll    time.Duration
}

var (
	ErrUncertain = errors.New("DLC 任务状态待核对，请勿重复提交")
	ErrCanceled  = errors.New("DLC 已确认取消")
	ErrFailed    = errors.New("DLC 执行失败，请在云端核对任务日志")
)

type Event struct {
	Message   string
	TaskID    string
	RequestID string
	BatchID   string
}

func value[T any](p *T) (zero T) {
	if p == nil {
		return zero
	}
	return *p
}

func ptr[T any](v T) *T { return &v }

// 只把带 RequestId 的明确拒绝作为提交失败。网络错误与内部错误保留待核对状态。
func rejected(err error, report func(Event)) error {
	var cloud *tcerrors.TencentCloudSDKError
	if !errors.As(err, &cloud) || cloud.RequestId == "" {
		return ErrUncertain
	}
	category, _, _ := strings.Cut(cloud.Code, ".")
	report(Event{Message: "DLC 返回提交回执", RequestID: cloud.RequestId})
	switch category {
	case "AuthFailure", "UnauthorizedOperation", "InvalidCredential":
		return errors.New("DLC 拒绝访问，请核对执行身份与权限")
	case "InvalidParameter", "InvalidParameterValue", "MissingParameter", "UnsupportedRegion", "ResourceNotFound":
		return errors.New("DLC 拒绝提交，请核对地域、引擎和任务参数")
	case "RequestLimitExceeded", "LimitExceeded":
		return errors.New("DLC 拒绝提交，请核对频率与配额")
	}
	return ErrUncertain
}

func (d *DLC) submit(ctx context.Context, sql string, report func(Event)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	o := d.options
	req := dlc.NewCreateTasksRequest()
	req.DatabaseName = &o.Database
	req.DataEngineName = &o.Engine
	if o.Catalog != "" {
		req.DatasourceConnectionName = &o.Catalog
	}
	if o.ResourceGroup != "" {
		req.ResourceGroupName = &o.ResourceGroup
	}
	req.Tasks = &dlc.TasksInfo{TaskType: &o.TaskType, FailureTolerance: ptr("Terminate"), SQL: ptr(base64.StdEncoding.EncodeToString([]byte(sql)))}
	// 未收到响应时，远端可能已经接受写入。绝不因超时重放提交。
	out, err := d.api.CreateTasksWithContext(ctx, req)
	if err != nil {
		return "", rejected(err, report)
	}
	if out == nil || out.Response == nil {
		return "", ErrUncertain
	}
	ids := out.Response.TaskIdSet
	if len(ids) != 1 || value(ids[0]) == "" {
		report(Event{Message: "提交回执未匹配唯一任务", RequestID: value(out.Response.RequestId), BatchID: value(out.Response.BatchId)})
		return "", ErrUncertain
	}
	id := *ids[0]
	report(Event{Message: "DLC 已接收任务", TaskID: id, RequestID: value(out.Response.RequestId), BatchID: value(out.Response.BatchId)})
	return id, nil
}

func (d *DLC) state(ctx context.Context, id string) (int64, bool) {
	req := dlc.NewDescribeTasksRequest()
	req.Filters = []*dlc.Filter{{Name: ptr("task-id"), Values: []*string{&id}}}
	req.Limit = ptr(int64(1))
	req.Offset = ptr(int64(0))
	out, err := d.api.DescribeTasksWithContext(ctx, req)
	if err != nil || out == nil || out.Response == nil {
		return 0, false
	}
	for _, t := range out.Response.TaskList {
		if t != nil && value(t.Id) == id && t.State != nil {
			return *t.State, true
		}
	}
	return 0, false
}

func pause(ctx context.Context, delay time.Duration) bool {
	t := time.NewTimer(delay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

var progress = map[int64]string{0: "初始化", 1: "运行中", 3: "写入中", 4: "排队中"}

func (d *DLC) wait(ctx context.Context, id string, report func(Event)) error {
	last := ""
	missing := 0
	delay := d.poll
	for ctx.Err() == nil {
		state, ok := d.state(ctx, id)
		if !ok {
			missing++
			if missing >= 5 && ctx.Err() == nil {
				return ErrUncertain
			}
		} else {
			missing = 0
			switch state {
			case 2:
				return nil
			case -1:
				return ErrFailed
			case -3:
				return ErrCanceled
			}
			label, known := progress[state]
			if !known {
				return ErrUncertain
			}
			if label != last {
				report(Event{Message: "DLC " + label})
				last = label
				delay = d.poll
			}
		}
		if !pause(ctx, delay) {
			break
		}
		delay = min(delay*2, 5*time.Second)
	}
	// 取消请求只表示意图。使用有界的独立上下文核实取消与成功的竞态。
	report(Event{Message: "正在向 DLC 核对取消结果"})
	check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 6*time.Second)
	defer cancel()
	req := dlc.NewCancelTaskRequest()
	req.TaskId = &id
	_, _ = d.api.CancelTaskWithContext(check, req)
	for i := 0; i < 4 && check.Err() == nil; i++ {
		if state, ok := d.state(check, id); ok {
			switch state {
			case 2:
				report(Event{Message: "取消前云任务已成功"})
				return nil
			case -1:
				return ErrFailed
			case -3:
				return ErrCanceled
			}
		}
		if !pause(check, d.poll) {
			break
		}
	}
	return ErrUncertain
}

// maxRows 为零时只等待完成。PDG 写入任务不读取结果或下载地址。
func (d *DLC) Run(ctx context.Context, sql string, maxRows int, report func(Event)) (*Table, error) {
	id, err := d.submit(ctx, sql, report)
	if err != nil {
		return nil, err
	}
	if err = d.wait(ctx, id, report); err != nil {
		return nil, err
	}
	if maxRows == 0 {
		return nil, nil
	}
	report(Event{Message: "DLC 已成功，正在读取结果"})
	table, err := d.read(ctx, id, maxRows)
	if err != nil {
		return nil, fmt.Errorf("DLC 已执行成功，%w", err)
	}
	return table, nil
}
