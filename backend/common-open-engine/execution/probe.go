/**
 * [INPUT]: PDG 或 PDQ 的 DLC 配置、联调开关和超时上下文。
 * [OUTPUT]: ProbeDLC 使用固定只读 SQL，验证签名请求、任务状态和单行结果。
 * [POS]: 离线探针缺省使用 Spark SQL 与内存传输。真实请求只使用显式配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	dlc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dlc/v20210125"
)

const probeSQL = "SELECT 1 AS pda_probe"

type probeTransport struct {
	step    int
	options Options
}

func (p *probeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	invalid := errors.New("DLC 离线请求校验失败")
	if r.Method != "POST" || r.Header.Get("Authorization") == "" || r.Header.Get("X-TC-Region") != p.options.Region || r.Header.Get("X-TC-Version") != "2021-01-25" {
		return nil, invalid
	}
	var req struct {
		DatabaseName, DataEngineName, TaskId, DatasourceConnectionName, ResourceGroupName string
		Tasks                                                                             struct{ SQL, TaskType string }
		Filters                                                                           []struct {
			Name   string
			Values []string
		}
		MaxResults int
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		return nil, invalid
	}
	action := r.Header.Get("X-TC-Action")
	var data string
	switch {
	case p.step == 0 && action == "CreateTasks":
		if req.DatabaseName != p.options.Database || req.DataEngineName != p.options.Engine || req.DatasourceConnectionName != p.options.Catalog || req.ResourceGroupName != p.options.ResourceGroup || req.Tasks.TaskType != p.options.TaskType || req.Tasks.SQL != base64.StdEncoding.EncodeToString([]byte(probeSQL)) {
			return nil, invalid
		}
		data = `{"Response":{"BatchId":"offline-batch","TaskIdSet":["offline-task"],"RequestId":"offline-submit"}}`
	case p.step == 1 && action == "DescribeTasks":
		if len(req.Filters) != 1 || req.Filters[0].Name != "task-id" || len(req.Filters[0].Values) != 1 || req.Filters[0].Values[0] != "offline-task" {
			return nil, invalid
		}
		data = `{"Response":{"TaskList":[{"Id":"offline-task","State":2}],"RequestId":"offline-status"}}`
	case p.step == 2 && action == "DescribeTaskResult":
		if req.TaskId != "offline-task" || req.MaxResults != 1 {
			return nil, invalid
		}
		data = `{"Response":{"TaskInfo":{"TaskId":"offline-task","State":2,"ResultSchema":[{"Name":"pda_probe"}],"ResultSet":"[[1]]"},"RequestId":"offline-result"}}`
	default:
		return nil, invalid
	}
	p.step++
	return &http.Response{StatusCode: 200, Header: make(http.Header), Request: r, Body: io.NopCloser(strings.NewReader(data))}, nil
}

func ProbeDLC(ctx context.Context, o Options, live bool, report func(Event)) error {
	var d *DLC
	var err error
	if live {
		d, err = o.Connect()
	} else {
		if o.TaskType == "" {
			o.TaskType = "SparkSQLTask"
			report(Event{Message: "离线探针使用默认任务类型 SparkSQLTask"})
		}
		if o.Region == "" {
			o.Region = "ap-guangzhou"
		}
		if o.Engine == "" {
			o.Engine = "offline-engine"
		}
		if o.Database == "" {
			o.Database = "offline-db"
		}
		if err = o.validate(); err != nil {
			return err
		}
		d, err = o.client("offline-id", "offline-secret", "")
		if err == nil {
			d.api.(*dlc.Client).WithHttpTransport(&probeTransport{options: o})
		}
	}
	if err != nil {
		return err
	}
	table, err := d.Run(ctx, probeSQL, 1, report)
	if err != nil {
		return err
	}
	if table == nil || table.Truncated || len(table.Columns) != 1 || !strings.EqualFold(table.Columns[0], "pda_probe") || len(table.Rows) != 1 || len(table.Rows[0]) != 1 || table.Rows[0][0] != "1" {
		return errors.New("DLC 探针结果与期望不符")
	}
	return nil
}
