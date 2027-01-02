/**
 * [INPUT]: SDK 本地传输与回执、跨页数据、取消竞态和临时配置。
 * [OUTPUT]: 验证空配置离线探针、两种引擎与真实模式缺项拦截。验证提交次数、身份边界、任务归属、结果完整性和失败分类。
 * [POS]: PDG 与 PDQ 共用的执行契约测试。客户端不连接腾讯云。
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
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	tcerrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	dlc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dlc/v20210125"
)

type stubCloud struct {
	t        *testing.T
	sent     []*dlc.CreateTasksRequest
	problem  error
	states   []int64
	pages    []*dlc.TaskResultInfo
	tokens   []string
	attempts int
	canceled int
}

func (c *stubCloud) CreateTasksWithContext(_ context.Context, req *dlc.CreateTasksRequest) (*dlc.CreateTasksResponse, error) {
	c.sent = append(c.sent, req)
	if c.problem != nil {
		return nil, c.problem
	}
	return &dlc.CreateTasksResponse{Response: &dlc.CreateTasksResponseParams{BatchId: ptr("batch1"), TaskIdSet: []*string{ptr("task1")}, RequestId: ptr("req1")}}, nil
}

func (c *stubCloud) DescribeTasksWithContext(_ context.Context, req *dlc.DescribeTasksRequest) (*dlc.DescribeTasksResponse, error) {
	if len(req.Filters) != 1 || value(req.Filters[0].Name) != "task-id" || len(req.Filters[0].Values) != 1 || value(req.Filters[0].Values[0]) != "task1" {
		c.t.Fatal("状态查询未限定任务")
	}
	c.attempts++
	list := []*dlc.TaskResponseInfo{{Id: ptr("other"), State: ptr(int64(2))}}
	if len(c.states) > 0 {
		list = append(list, &dlc.TaskResponseInfo{Id: ptr("task1"), State: &c.states[0]})
		c.states = c.states[1:]
	}
	return &dlc.DescribeTasksResponse{Response: &dlc.DescribeTasksResponseParams{TaskList: list}}, nil
}

func (c *stubCloud) DescribeTaskResultWithContext(_ context.Context, req *dlc.DescribeTaskResultRequest) (*dlc.DescribeTaskResultResponse, error) {
	if value(req.TaskId) != "task1" || value(req.MaxResults) < 1 || value(req.MaxResults) > 500 {
		c.t.Fatal("取数参数不正确")
	}
	c.tokens = append(c.tokens, value(req.NextToken))
	if len(c.pages) == 0 {
		c.t.Fatal("不应额外取数")
	}
	page := c.pages[0]
	c.pages = c.pages[1:]
	return &dlc.DescribeTaskResultResponse{Response: &dlc.DescribeTaskResultResponseParams{TaskInfo: page}}, nil
}

func (c *stubCloud) CancelTaskWithContext(ctx context.Context, req *dlc.CancelTaskRequest) (*dlc.CancelTaskResponse, error) {
	if ctx.Err() != nil || value(req.TaskId) != "task1" {
		c.t.Fatal("取消应使用独立的有界上下文和原任务 ID")
	}
	if _, ok := ctx.Deadline(); !ok {
		c.t.Fatal("取消必须限时")
	}
	c.canceled++
	return &dlc.CancelTaskResponse{}, nil
}

func cloudClient(t *testing.T, states ...int64) (*DLC, *stubCloud) {
	api := &stubCloud{t: t, states: states}
	return &DLC{api: api, poll: time.Microsecond, options: Options{Database: "sales", Engine: "daily", TaskType: "SparkSQLTask", Catalog: "catalog", ResourceGroup: "group"}}, api
}
func batch(rows, next string) *dlc.TaskResultInfo {
	return &dlc.TaskResultInfo{TaskId: ptr("task1"), State: ptr(int64(2)), ResultSchema: []*dlc.Column{{Name: ptr("金额")}, {Name: ptr("备注")}}, ResultSet: &rows, NextToken: &next}
}

func TestDLCSubmissionAndRead(t *testing.T) {
	d, c := cloudClient(t, 0, 4, 1, 1, 3, 2)
	second := batch("", "")
	second.ResultSetEncode = ptr(base64.StdEncoding.EncodeToString([]byte(`[[9007199254740993,"门店"]]`)))
	c.pages = []*dlc.TaskResultInfo{batch("[[1.200,null]]", "opaque"), second}
	var log []Event
	const sql = "SELECT amount,note FROM orders"
	v, err := d.Run(context.Background(), sql, 1000, func(e Event) { log = append(log, e) })
	if err != nil || len(c.sent) != 1 || c.attempts != 6 || c.canceled != 0 || len(log) != 6 || log[0].TaskID != "task1" || log[0].RequestID != "req1" || log[0].BatchID != "batch1" {
		t.Fatal(v, err, log)
	}
	req := c.sent[0]
	if value(req.DatabaseName) != "sales" || value(req.DataEngineName) != "daily" || value(req.Tasks.TaskType) != "SparkSQLTask" || value(req.Tasks.FailureTolerance) != "Terminate" || value(req.DatasourceConnectionName) != "catalog" || value(req.ResourceGroupName) != "group" || value(req.Tasks.SQL) != base64.StdEncoding.EncodeToString([]byte(sql)) {
		t.Fatal("提交参数错误")
	}
	if !slices.Equal(c.tokens, []string{"", "opaque"}) || len(v.Rows) != 2 || v.Truncated || v.Rows[0][0] != "1.200" || v.Rows[0][1] != nil || v.Rows[1][0] != "9007199254740993" || v.Rows[1][1] != "门店" {
		t.Fatal(v, c.tokens)
	}
}

func TestDLCProtectsPageBoundary(t *testing.T) {
	for _, kind := range []string{"cursor", "owner", "schema", "width", "state", "invalid", "encoding", "truncated"} {
		t.Run(kind, func(t *testing.T) {
			d, c := cloudClient(t, 2)
			first := batch("[[1,2]]", "cursor")
			second := batch("[[3,4]]", "")
			switch kind {
			case "cursor":
				second.NextToken = ptr("cursor")
			case "owner":
				second.TaskId = ptr("other")
			case "schema":
				second.ResultSchema[0].Name = ptr("其他")
			case "width":
				second.ResultSet = ptr("[[1]]")
			case "state":
				second.State = ptr(int64(-1))
			case "invalid":
				second.ResultSet = ptr("[[1,2]] garbage")
			case "encoding":
				second.ResultSet = nil
				second.ResultSetEncode = ptr("%")
			case "truncated":
				first.ResultSet = ptr("[[1,2],[3,4]]")
			}
			c.pages = []*dlc.TaskResultInfo{first, second}
			v, err := d.Run(context.Background(), "SELECT a,b FROM orders", 2, func(Event) {})
			if kind == "truncated" {
				if err != nil || !v.Truncated || len(v.Rows) != 2 || len(c.tokens) != 1 {
					t.Fatal(v, err)
				}
			} else if err == nil || v != nil {
				t.Fatal("不完整结果不应视作成功", v)
			}
		})
	}
}

func TestDLCTerminalAndCancel(t *testing.T) {
	for _, tc := range []struct {
		state int64
		want  error
	}{{-3, ErrCanceled}, {-1, ErrFailed}, {2, nil}, {9, ErrUncertain}} {
		for _, canceling := range []bool{false, true} {
			d, c := cloudClient(t, tc.state)
			ctx, cancel := context.WithCancel(context.Background())
			_, err := d.Run(ctx, "SELECT 1", 0, func(e Event) {
				if canceling && e.TaskID != "" {
					cancel()
				}
			})
			cancel()
			if !errors.Is(err, tc.want) || (c.canceled == 1) != canceling || len(c.tokens) > 0 || len(c.sent) != 1 {
				t.Fatal(tc, err, c.canceled)
			}
		}
	}
	d, c := cloudClient(t)
	_, err := d.Run(context.Background(), "SELECT 1", 0, func(Event) {})
	if !errors.Is(err, ErrUncertain) || c.attempts != 5 {
		t.Fatal(err, c.attempts)
	}
}

func TestDLCNoReplayOrLeak(t *testing.T) {
	for _, code := range []string{"AuthFailure.SecretIdNotFound", "InvalidParameter", "RequestLimitExceeded", "InternalError", "network"} {
		d, c := cloudClient(t)
		c.problem = tcerrors.NewTencentCloudSDKError(code, "private-detail", "request")
		if code == "network" {
			c.problem = errors.New("private-detail")
		}
		_, err := d.Run(context.Background(), "INSERT INTO t VALUES (1)", 0, func(e Event) {
			if strings.Contains(e.Message, "private-detail") {
				t.Fatal("泄漏原始错误")
			}
		})
		uncertain := code == "network" || code == "InternalError"
		if err == nil || errors.Is(err, ErrUncertain) != uncertain || len(c.sent) != 1 || c.attempts != 0 || strings.Contains(err.Error(), "private-detail") {
			t.Fatal(code, err)
		}
	}
}

func testOptions(t *testing.T) Options {
	t.Helper()
	o := Options{Region: "ap-guangzhou", Engine: "test", Database: "demo", TaskType: "SQLTask", IDEnv: "TEST_PDA_ID", SecretEnv: "TEST_PDA_SECRET", TokenEnv: "TEST_PDA_TOKEN", GatewayEnv: "TEST_PDA_GW"}
	key := strings.Repeat("x", 32)
	t.Setenv(o.IDEnv, "identifier")
	t.Setenv(o.SecretEnv, "secret")
	t.Setenv(o.GatewayEnv, key)
	t.Setenv(o.TokenEnv, "token")
	return o
}

func TestTrustedGateway(t *testing.T) {
	o := testOptions(t)
	key := strings.Repeat("x", 32)
	t.Setenv(o.TokenEnv, "")
	if _, err := o.Connect(); err == nil {
		t.Fatal("缺令牌时不能放行")
	}
	t.Setenv(o.TokenEnv, "token")
	d, err := o.Connect()
	if err != nil {
		t.Fatal(err)
	}
	root := http.NewServeMux()
	d.Routes(root).HandleFunc("GET /queries", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-PDA-Gateway-Key") != "" {
			t.Fatal("业务层不应读到密钥")
		}
		w.WriteHeader(204)
	})
	for _, tc := range []struct {
		user, secret string
		status       int
	}{{"", "", 403}, {"user", "", 403}, {" ", key, 403}, {"user", key, 204}} {
		req := httptest.NewRequest("GET", "/queries", nil)
		req.Header.Set("X-PDA-User", tc.user)
		req.Header.Set("X-PDA-Gateway-Key", tc.secret)
		w := httptest.NewRecorder()
		root.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatal(w.Code)
		}
	}
}

// 替换 HTTP 传输层。保留 SDK 序列化、请求头和解码流程，全程离线。
type offlineTransport func(*http.Request) (*http.Response, error)

func (f offlineTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestDLCSDKWireFormat(t *testing.T) {
	o := testOptions(t)
	d, err := o.Connect()
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	d.api.(*dlc.Client).WithHttpTransport(offlineTransport(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		action := r.Header.Get("X-TC-Action")
		actions = append(actions, action)
		if r.Method != http.MethodPost || r.Header.Get("X-TC-Version") != "2021-01-25" ||
			r.Header.Get("X-TC-Region") != o.Region || r.Header.Get("X-TC-Token") != "token" || r.Header.Get("Authorization") == "" {
			t.Errorf("SDK 请求头缺失或版本错误 %s", action)
		}
		var body struct {
			DatabaseName, DataEngineName, TaskId string
			Tasks                                struct{ SQL, TaskType string }
			Filters                              []struct {
				Name   string
				Values []string
			}
			MaxResults int
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		var res string
		switch action {
		case "CreateTasks":
			if body.DatabaseName != o.Database || body.DataEngineName != o.Engine || body.Tasks.TaskType != o.TaskType ||
				body.Tasks.SQL != base64.StdEncoding.EncodeToString([]byte("SELECT 100")) {
				t.Error("提交请求未按约定编码")
			}
			res = `{"Response":{"BatchId":"batch","TaskIdSet":["task"],"RequestId":"create"}}`
		case "DescribeTasks":
			if len(body.Filters) != 1 || body.Filters[0].Name != "task-id" || !slices.Equal(body.Filters[0].Values, []string{"task"}) {
				t.Error("任务筛选字段错误")
			}
			res = `{"Response":{"TaskList":[{"Id":"task","State":2}],"RequestId":"state"}}`
		case "DescribeTaskResult":
			if body.TaskId != "task" || body.MaxResults != 10 {
				t.Error("取数请求错误")
			}
			res = `{"Response":{"TaskInfo":{"TaskId":"task","State":2,"ResultSchema":[{"Name":"id"}],"ResultSet":"[[100]]"},"RequestId":"page"}}`
		default:
			return nil, errors.New("未预期的 SDK 调用")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(res)), Header: make(http.Header), Request: r}, nil
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	table, err := d.Run(ctx, "SELECT 100", 10, func(Event) {})
	if err != nil || len(table.Rows) != 1 || len(table.Rows[0]) != 1 || table.Rows[0][0] != "100" ||
		!slices.Equal(actions, []string{"CreateTasks", "DescribeTasks", "DescribeTaskResult"}) {
		t.Fatal(table, err, actions)
	}
}

func TestProbeDLC(t *testing.T) {
	for _, kind := range []string{"", "SQLTask", "SparkSQLTask"} {
		o := Options{TaskType: kind}
		if err := ProbeDLC(context.Background(), o, false, func(Event) {}); err != nil {
			t.Fatal(err)
		}
		if err := ProbeDLC(context.Background(), o, true, func(Event) {}); err == nil {
			t.Fatal("真实模式不能使用离线默认值")
		}
	}
	if err := ProbeDLC(context.Background(), Options{TaskType: "typo"}, false, func(Event) {}); err == nil {
		t.Fatal("不能用默认引擎覆盖无效任务类型")
	}
}
