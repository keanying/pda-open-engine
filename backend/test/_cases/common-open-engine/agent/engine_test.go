/**
 * [INPUT]: 测试变量、独立回环模型端点、内存 Eino 消息与公共 Agent。
 * [OUTPUT]: 验证环境隔离、Eino 请求与校验、截断、取消、并发、错误和重定向。核对分析选择、历史边界和任务隔离。
 * [POS]: 模型用例不访问外部服务。只使用临时测试凭据与人工构造的元数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"pda-open-engine/backend/common-open-engine/config"
)

func TestAssistantSettings(t *testing.T) {
	t.Setenv("PDA_TEST_MODEL", "test-coder")
	t.Setenv("PDA_TEST_AI_KEY", "test-secret")
	t.Setenv("PDA_TEST_INACTIVE", "")
	env := config.Environment{}
	active := Settings{"dev": {BaseURL: "http://127.0.0.1:9999/v1/", Model: "${PDA_TEST_MODEL}", APIKey: "${PDA_TEST_AI_KEY}"}, "pre": {Model: "${PDA_TEST_INACTIVE:-}"}}
	if err := active.Bind(env, []string{"dev"}); err != nil {
		t.Fatal(err)
	}
	cfg := active["dev"]
	if len(active) != 1 || !cfg.local || cfg.Model != "test-coder" || cfg.BaseURL != "http://127.0.0.1:9999/v1" || cfg.APIKey != "test-secret" {
		t.Fatal("模型配置未按环境绑定")
	}
	for _, cfg := range []Config{
		{BaseURL: "https://example.org/v1"}, {Model: "missing"},
		{BaseURL: "http://example.org/v1", Model: "external"},
		{BaseURL: "https://user:test-secret@example.org/v1", Model: "external"},
		{BaseURL: "https://example.org/v1?key=test-secret", Model: "external"},
		{BaseURL: "https://example.org/v1", Model: "external", APIKey: "test-secret"},
		{BaseURL: "https://example.org/v1", Model: "external", APIKey: "${PDA_TEST_AI_KEY:-test-secret}"},
	} {
		if err := (Settings{"dev": cfg}).Bind(env, []string{"dev"}); err == nil || strings.Contains(err.Error(), "test-secret") {
			t.Fatal("错误配置未被安全拒绝")
		}
	}
	if err := (Settings{"pre": cfg}).Bind(env, []string{"dev"}); err == nil {
		t.Fatal("接受了未启用的环境")
	}
	if err := (Settings{"prod": {BaseURL: "https://model.example.org/v1", Model: "instruct"}}).Bind(env, []string{"prod"}); err != nil {
		t.Fatal(err)
	}
}

func testModel(t *testing.T, fn http.HandlerFunc) Registry {
	t.Helper()
	server := httptest.NewServer(fn)
	t.Cleanup(server.Close)
	engines, err := Open(t.Context(), Settings{"dev": {Model: "local-test", BaseURL: server.URL + "/v1", APIKey: "test-only"}})
	if err != nil {
		t.Fatal(err)
	}
	return engines
}

func TestEinoScopedDraft(t *testing.T) {
	var calls atomic.Int32
	const sql = "SELECT city, SUM(amount) AS total FROM payment GROUP BY city"
	engines := testModel(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Error("调用地址或认证错误")
		}
		var input struct {
			Model    string
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
			return
		}
		if input.Model != "local-test" || len(input.Messages) != 2 || input.Messages[0].Role != "system" || input.Messages[1].Role != "user" || !strings.Contains(input.Messages[1].Content, "payment 支付 (city, amount)") || !strings.Contains(input.Messages[1].Content, "原始语句") {
			t.Error("上下文错误")
		}
		answer := "```sql\n" + sql + "\n```"
		finish := "stop"
		switch calls.Add(1) {
		case 2:
			answer = "DELETE FROM payment"
		case 3:
			answer = "？需要按哪列分组？"
		case 4:
			finish = "length"
		case 5:
			http.Error(w, "upstream private body test-only", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"index": 0, "finish_reason": finish, "message": map[string]string{"role": "assistant", "content": answer}}}})
	})
	var engine *Engine
	engines.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		engine = From(r.Context(), "dev")
		if From(r.Context(), "pre").Status().Enabled || engine.Status() != (Status{Enabled: true, Model: "local-test", Local: true}) {
			t.Error("环境串用")
		}
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	task := SQLTask([]SQLModel{{"payment", "支付", []string{"city", "amount"}}}, "分组", "原始语句", false, func(code string) error {
		if code != sql {
			return errors.New("不通过")
		}
		return nil
	})
	if got, err := engine.Suggest(t.Context(), task); err != nil || got.Draft != sql {
		t.Fatalf("草稿 %v %v", got, err)
	}
	if got, err := engine.Suggest(t.Context(), task); !errors.Is(err, ErrDraft) || got.Draft != "" {
		t.Fatal("错误语句写回")
	}
	if got, err := engine.Suggest(t.Context(), task); err != nil || got.Ask != "需要按哪列分组？" || got.Draft != "" {
		t.Fatal("追问有误")
	}
	if got, err := engine.Suggest(t.Context(), task); !errors.Is(err, ErrDraft) || got.Draft != "" {
		t.Fatal("接受了被截断的语句")
	}
	if _, err := engine.Suggest(t.Context(), task); !errors.Is(err, ErrModel) {
		t.Fatal("上游错误未转换")
	}
	if _, err := From(t.Context(), "dev").Suggest(t.Context(), task); !errors.Is(err, ErrOffline) {
		t.Fatal("跨环境回退到模型")
	}
	invalid := task
	invalid.Metadata = strings.Repeat("x", 8193)
	if _, err := engine.Suggest(t.Context(), invalid); !errors.Is(err, ErrScope) {
		t.Fatal("过大目录进入上游")
	}
	for _, mutate := range []func(*Task){
		func(v *Task) { v.Validate = nil }, func(v *Task) { v.Question = "   " }, func(v *Task) { v.Question = strings.Repeat("问", 601) }, func(v *Task) { v.Current = strings.Repeat("a", 4001) },
	} {
		invalid = task
		mutate(&invalid)
		if _, err := engine.Suggest(t.Context(), invalid); !errors.Is(err, ErrInput) {
			t.Fatal("不完整任务进入上游")
		}
	}
	if calls.Load() != 5 {
		t.Fatal("模型调用数量有误")
	}
}

func TestAnalysisTask(t *testing.T) {
	var choice Choice
	task := AnalysisTask(Resources{
		Metrics:    map[string]string{"refund": "退款金额"},
		Models:     map[string]string{"ticket": "售票\n明细"},
		Dimensions: map[string]string{"scenic": "景区"},
	}, "按景区查退款和售票记录数", &choice)
	for _, entry := range []string{"退款金额=refund", "售票 明细=ticket", "景区=scenic"} {
		if !strings.Contains(task.Metadata, entry) {
			t.Errorf("缺少授权项目 %s", entry)
		}
	}
	const answer = `{"sources":["refund","ticket"],"group":["scenic"],"where":{"scenic":["A","C"]}}`
	want := Choice{Sources: []string{"refund", "ticket"}, Group: []string{"scenic"}, Where: map[string][]string{"scenic": {"A", "C"}}}
	if err := task.Validate(answer); err != nil || !reflect.DeepEqual(choice, want) {
		t.Fatalf("混合查询选择错误 %v %v", choice, err)
	}
	var second Choice
	other := AnalysisTask(Resources{Models: map[string]string{"trade": "日成交"}}, "查成交明细", &second)
	if err := other.Validate(`{"sources":["trade"]}`); err != nil || strings.Contains(other.Metadata, "refund") ||
		!reflect.DeepEqual(second, Choice{Sources: []string{"trade"}}) || !reflect.DeepEqual(choice, want) {
		t.Fatal("不同分析任务串用授权范围或选择结果")
	}
	for _, raw := range []string{
		`{"sources":`, `{"sources":[]}`, `{"sources":["refund"],"where":{"scenic":"A"}}`,
		`{"sources":["refund"],"sql":"SELECT 1"}`, `{"sources":["refund"],"tool_calls":[]}`,
		"SELECT 1", answer + " SELECT 1", answer + "{}",
	} {
		if !errors.Is(task.Validate(raw), ErrDraft) || !reflect.DeepEqual(choice, want) {
			t.Errorf("未拒绝无效响应或覆盖了已选内容 %q", raw)
		}
	}
}

func TestAnalysisTaskLimits(t *testing.T) {
	resources := Resources{Metrics: map[string]string{}, Dimensions: map[string]string{}}
	pick := Choice{Where: map[string][]string{}}
	for i := range 33 {
		code := fmt.Sprintf("metric%d", i)
		resources.Metrics[code] = code
		if i < 32 {
			pick.Sources = append(pick.Sources, code)
		}
	}
	for i := range 25 {
		code := fmt.Sprintf("dim%d", i)
		resources.Dimensions[code] = code
		if i < 12 {
			pick.Group = append(pick.Group, code)
		}
		if i < 24 {
			pick.Where[code] = []string{"A"}
		}
	}
	task := AnalysisTask(resources, "分组查询", new(Choice))
	check := func(c Choice, want error) {
		t.Helper()
		body, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if err := task.Validate(string(body)); !errors.Is(err, want) {
			t.Fatalf("来源 %d 分组 %d 筛选 %d，得到 %v，预期 %v", len(c.Sources), len(c.Group), len(c.Where), err, want)
		}
	}
	check(pick, nil)
	check(Choice{Sources: append(pick.Sources, "metric32")}, ErrDraft)
	check(Choice{Sources: pick.Sources, Group: append(pick.Group, "dim12")}, ErrDraft)
	pick.Where["dim24"] = []string{"A"}
	check(pick, ErrDraft)
}

func TestAnalysisTaskRejectsToolCall(t *testing.T) {
	// 正文可通过校验，单独确认工具调用会阻断选择。
	call := schema.ToolCall{ID: "call1", Type: "function", Function: schema.FunctionCall{Name: "query", Arguments: "{}"}}
	model := compose.InvokableLambda(func(context.Context, Task) (*schema.Message, error) {
		return &schema.Message{Role: schema.Assistant, Content: `{"sources":["refund"]}`, ToolCalls: []schema.ToolCall{call}}, nil
	})
	flow, err := compose.NewChain[Task, *schema.Message]().AppendLambda(model).Compile(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	engine := Engine{flow: flow, slots: make(chan struct{}, 1)}
	var picked Choice
	task := AnalysisTask(Resources{Metrics: map[string]string{"refund": "退款金额"}}, "查退款", &picked)
	if got, err := engine.Suggest(t.Context(), task); !errors.Is(err, ErrDraft) || got != (Answer{}) || picked.Sources != nil {
		t.Fatalf("包含工具调用的回答进入选择 %v %v %v", got, err, picked)
	}
}

func TestTaskWithHistory(t *testing.T) {
	base := AnalysisTask(Resources{Models: map[string]string{"ticket": "售票明细"}}, "只看景区 A", new(Choice))
	history := []string{strings.Repeat("问", 600), "查售票记录\n按“景区”分组"}
	next, err := base.WithHistory(history)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(history)
	msgs, err := messages(t.Context(), next)
	if err != nil || len(msgs) != 2 || msgs[0].Content != base.Instruction ||
		!strings.Contains(msgs[1].Content, string(raw)) || !strings.HasSuffix(msgs[1].Content, base.Question) {
		t.Fatalf("历史提问和当前问题未按顺序送入本轮 %v", err)
	}
	selected := next.WithSelection(Choice{Sources: []string{"ticket"}, Group: []string{"scenic"}, Where: map[string][]string{"scenic": {"不应带出的筛选值"}}})
	if !strings.Contains(selected.Metadata, `"group":["scenic"]`) || strings.Contains(selected.Metadata, "不应带出的筛选值") || strings.Contains(next.Metadata, "上轮选择") {
		t.Fatal("上轮选择只传来源和分组编码")
	}
	other, err := base.WithHistory([]string{"统计门票数"})
	if err != nil || strings.Contains(other.Metadata, history[0]) || strings.Contains(base.Metadata, history[0]) || !strings.Contains(other.Metadata, "统计门票数") {
		t.Fatal("同一模板的两次提问串用历史")
	}
	if empty, err := base.WithHistory(nil); err != nil || empty.Metadata != base.Metadata {
		t.Fatal("无历史时改变了任务")
	}
	for _, prior := range [][]string{{"一", "二", "三"}, {"第一问", " \t\n"}, {"第一问", strings.Repeat("问", 601)}} {
		if _, err := base.WithHistory(prior); !errors.Is(err, ErrInput) {
			t.Errorf("接受了无效历史 %v", err)
		}
	}
}

func TestAgentCancelAndCapacity(t *testing.T) {
	arrived := make(chan struct{}, 2)
	done := make(chan error, 2)
	engines := testModel(t, func(w http.ResponseWriter, r *http.Request) {
		var v any
		_ = json.NewDecoder(r.Body).Decode(&v)
		arrived <- struct{}{}
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
			t.Error("未取消模型请求")
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	engine := engines["dev"]
	task := Task{Instruction: "只读", Question: "门票数", Validate: func(string) error { return nil }}
	for range 2 {
		go func() { _, err := engine.Suggest(ctx, task); done <- err }()
	}
	for range 2 {
		select {
		case <-arrived:
		case <-ctx.Done():
			t.Fatal("等待并发调用超时")
		}
	}
	if _, err := engine.Suggest(ctx, task); !errors.Is(err, ErrBusy) {
		t.Fatal("没有限制并发")
	}
	cancel()
	for range 2 {
		if !errors.Is(<-done, ErrModel) {
			t.Fatal("取消后仍收到草稿")
		}
	}
	if len(engine.slots) != 0 {
		t.Fatal("取消未释放额度")
	}
}

func TestAgentNoRedirect(t *testing.T) {
	redirected := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("不应转发请求到其他地址") }))
	defer redirected.Close()
	engines := testModel(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, redirected.URL, http.StatusTemporaryRedirect)
	})
	_, err := engines["dev"].Suggest(t.Context(), Task{Instruction: "只读", Question: "门票数", Validate: func(string) error { return nil }})
	if !errors.Is(err, ErrModel) {
		t.Fatal("未阻止重定向")
	}
}
