/**
 * [INPUT]: 回环 Chat Completions 端点和不含业务行的目录回调。
 * [OUTPUT]: 验证 Eino 原生多轮调用、JSON Schema 本机协议、批量校验、结束条件与工具隔离。
 * [POS]: 工具协议回归。授权与真实业务目录由 metrics 的测试覆盖。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudwego/eino/schema"
)

type wireRequest struct {
	Messages []struct {
		Role       string
		Content    string
		ToolCallID string            `json:"tool_call_id"`
		ToolCalls  []schema.ToolCall `json:"tool_calls"`
	}
	Tools []struct {
		Function struct {
			Name       string
			Parameters map[string]any
		}
	}
	Choice any             `json:"tool_choice"`
	Format json.RawMessage `json:"response_format"`
}

func toolModel(t *testing.T, mode string, respond func(wireRequest) (string, string, []schema.ToolCall)) *Engine {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request wireRequest
		if r.URL.Path != "/v1/chat/completions" || json.NewDecoder(r.Body).Decode(&request) != nil {
			t.Error("请求不符合协议")
			http.Error(w, "bad request", 400)
			return
		}
		finish, text, calls := respond(request)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": map[string]any{"role": "assistant", "content": text, "tool_calls": calls}}}})
	}))
	t.Cleanup(s.Close)
	registry, err := Open(t.Context(), Settings{"dev": {Model: "model", BaseURL: s.URL + "/v1", ToolCalling: mode}})
	if err != nil {
		t.Fatal(err)
	}
	return registry["dev"]
}

func invocation(id, name, args string) schema.ToolCall {
	return schema.ToolCall{ID: id, Type: "function", Function: schema.FunctionCall{Name: name, Arguments: args}}
}

func TestNativeToolCalling(t *testing.T) {
	var round atomic.Int32
	engine := toolModel(t, "native", func(r wireRequest) (string, string, []schema.ToolCall) {
		n := round.Add(1)
		if n == 4 {
			if len(r.Tools) > 0 || len(r.Format) > 0 || r.Choice != nil {
				t.Error("草稿链继承了检索工具")
			}
			return "stop", "SELECT 1", nil
		}
		if len(r.Tools) != 3 || len(r.Format) != 0 || r.Tools[0].Function.Name != SearchMetrics || r.Tools[0].Function.Parameters["type"] != "object" {
			t.Error("没有按本次权限声明工具")
		}
		switch n {
		case 1:
			if r.Choice != "required" || len(r.Messages) != 2 || r.Messages[1].Content != "查支付和售票" {
				t.Error("首次检索不应发送全量目录", r.Choice)
			}
			return "tool_calls", "", []schema.ToolCall{invocation("m", SearchMetrics, `{"keyword":"支付"}`), invocation("t", SearchModels, `{"keyword":"售票"}`)}
		case 2:
			if r.Choice != "auto" || len(r.Messages) != 5 || len(r.Messages[2].ToolCalls) != 2 ||
				r.Messages[3].Role != "tool" || r.Messages[3].ToolCallID != "m" || !strings.Contains(r.Messages[3].Content, "paid") ||
				r.Messages[4].ToolCallID != "t" || !strings.Contains(r.Messages[4].Content, "ticket") {
				t.Error("工具结果没有按调用 ID 返回模型", r.Choice)
			}
			return "tool_calls", "", []schema.ToolCall{invocation("f", ListFields, `{"keyword":"ticket"}`)}
		default:
			if len(r.Messages) != 7 || r.Messages[6].ToolCallID != "f" || !strings.Contains(r.Messages[6].Content, "cents") {
				t.Error("缺少二次检索的字段")
			}
			return "stop", "不可信的原始模型文本", nil
		}
	})
	out, err := engine.Explore(t.Context(), "查支付和售票", []string{SearchMetrics, SearchModels, ListFields}, func(ctx context.Context, name, word string) (Finding, error) {
		row := Hit{Kind: "model", Code: "ticket", Name: "售票"}
		if name == SearchMetrics {
			row = Hit{Kind: "metric", Code: "paid", Name: "支付"}
		}
		if name == ListFields {
			if word != "ticket" {
				t.Error(word)
			}
			row.Fields = []string{"cents"}
		}
		return Finding{Items: []Hit{row}}, nil
	})
	if err != nil || len(out) != 3 || out[2].Tool != ListFields || round.Load() != 3 {
		t.Fatal(err, out)
	}
	if _, err := engine.Suggest(t.Context(), Task{Question: "写查询", Instruction: "SQL", Validate: func(x string) error { return nil }}); err != nil || round.Load() != 4 {
		t.Fatal(err)
	}
}

func TestToolRequiredSources(t *testing.T) {
	names := []string{SearchModels, SearchMetrics, ListFields, GetLineage}
	lookup := func(_ context.Context, name, word string) (Finding, error) {
		return Finding{Items: []Hit{{Kind: name, Code: word}}}, nil
	}
	for _, mode := range []string{"native", "local"} {
		t.Run(mode, func(t *testing.T) {
			var round atomic.Int32
			engine := toolModel(t, mode, func(r wireRequest) (string, string, []schema.ToolCall) {
				n := round.Add(1)
				name, keyword := SearchMetrics, "refund"
				if n == 2 {
					name, keyword = SearchModels, "ticket"
				}
				if mode == "local" {
					if strings.Contains(r.Messages[0].Content, SearchAPIs) || strings.Contains(string(r.Format), SearchAPIs) ||
						n == 2 && (strings.Contains(string(r.Format), SearchMetrics) || strings.Contains(r.Messages[0].Content, ListFields)) {
						t.Error("回环示例和枚举不能引入未开放工具")
					}
					return "stop", `{"calls":[{"name":"` + name + `","arguments":{"keyword":"` + keyword + `"}}]}`, nil
				}
				if n == 3 {
					if len(r.Tools) != len(names) || r.Choice != "auto" || len(r.Messages) != 6 {
						t.Error("补齐后未恢复本轮工具")
					}
					return "stop", "DONE", nil
				}
				forced := map[string]any{"type": "function", "function": map[string]any{"name": SearchModels}}
				if n == 1 && r.Choice != "required" || n == 2 && (!reflect.DeepEqual(r.Choice, forced) || len(r.Tools) != 1 || r.Tools[0].Function.Name != SearchModels || r.Messages[len(r.Messages)-1].ToolCallID != SearchMetrics) {
					t.Error("第二轮只补查模型")
				}
				return "tool_calls", "", []schema.ToolCall{invocation(name, name, `{"keyword":"`+keyword+`"}`)}
			})
			out, err := engine.Explore(t.Context(), "比较退款和售票", names, lookup, SearchModels, SearchMetrics)
			if err != nil || len(out) != 2 || out[0].Tool != SearchMetrics || out[1].Tool != SearchModels {
				t.Fatal(err, out)
			}
			if _, err := engine.Explore(t.Context(), "查接口", names, lookup, SearchAPIs); !errors.Is(err, ErrTools) {
				t.Fatal(err)
			}
		})
	}
}

func TestToolCallBoundary(t *testing.T) {
	valid := invocation("a", ListFields, `{"keyword":"ticket"}`)
	for _, bad := range []schema.ToolCall{
		invocation("", ListFields, `{"keyword":"ok"}`),
		invocation("a", ListFields, `{"keyword":"other"}`),
		invocation("b", SearchAPIs, `{"keyword":""}`),
		invocation("b", "execute_sql", `{"keyword":"SELECT 1"}`),
		invocation("b", ListFields, `{"keyword":"x","stage":"prod"}`),
		invocation("b", ListFields, `{"keyword":"x","account":"admin"}`),
		invocation("b", ListFields, `{"keyword":"x","keyword":"y"}`),
		invocation("b", ListFields, `{"Keyword":"x"}`),
		invocation("b", ListFields, `{"keyword":null}`),
		invocation("b", ListFields, `{"keyword":"x"}{}`),
		invocation("b", ListFields, `{"keyword":"ticket "}`),
		invocation("b", ListFields, `{"keyword":"a\nb"}`),
		invocation("b", ListFields, `{"keyword":"`+strings.Repeat("数", 97)+`"}`),
	} {
		if _, err := checkBatch([]schema.ToolCall{valid, bad}, map[string]bool{ListFields: true}, map[string]bool{}, map[lookupKey]bool{}); !errors.Is(err, ErrTools) {
			t.Error(bad)
		}
	}
	for _, test := range []struct {
		finish, content string
		calls           []schema.ToolCall
	}{
		{"length", "", []schema.ToolCall{valid}}, {"stop", `{"calls":[]}`, nil},
		{"tool_calls", "", []schema.ToolCall{valid, invocation("b", SearchAPIs, `{"keyword":""}`)}},
		{"tool_calls", "", slices.Repeat([]schema.ToolCall{valid}, maxCalls+1)},
	} {
		engine := toolModel(t, "native", func(wireRequest) (string, string, []schema.ToolCall) { return test.finish, test.content, test.calls })
		_, err := engine.Explore(t.Context(), "查字段", []string{ListFields}, func(context.Context, string, string) (Finding, error) {
			t.Fatal("不应执行批次中的任何一个工具")
			return Finding{}, nil
		})
		if !errors.Is(err, ErrTools) {
			t.Error(err)
		}
	}
}

func TestLocalToolSchemaAndIsolation(t *testing.T) {
	if _, err := Open(t.Context(), Settings{"dev": {Model: "m", BaseURL: "https://example.com", ToolCalling: "local"}}); err == nil {
		t.Fatal("回环协议不可外发")
	}
	if _, err := Open(t.Context(), Settings{"dev": {Model: "m", BaseURL: "http://localhost", ToolCalling: "typo"}}); err == nil {
		t.Fatal("未知协议")
	}
	lookup := func(context.Context, string, string) (Finding, error) { return Finding{}, nil }
	valid := `{"calls":[{"name":"list_fields","arguments":{"keyword":"金额"}}]}`
	for _, text := range []string{valid, valid + "{}", strings.Replace(valid, "list_fields", "search_apis", 1), `{"calls":[],"calls":[]}`, "说明" + valid, "```json\n" + valid + "\n```"} {
		engine := toolModel(t, "local", func(r wireRequest) (string, string, []schema.ToolCall) {
			if len(r.Tools) > 0 || !strings.Contains(string(r.Format), "list_fields") || strings.Contains(string(r.Format), "search_apis") {
				t.Error("回环约束未限定为已选模型")
			}
			return "stop", text, nil
		})
		out, err := engine.Explore(t.Context(), "字段", []string{ListFields}, lookup)
		if text != valid {
			if !errors.Is(err, ErrTools) {
				t.Fatal(text, err)
			}
		} else if err != nil || !reflect.DeepEqual(out, []Finding{{Tool: ListFields, Items: []Hit{}}}) {
			t.Fatal(err, out)
		}
	}
}

func TestToolCallBudgets(t *testing.T) {
	var calls atomic.Int32
	engine := toolModel(t, "native", func(wireRequest) (string, string, []schema.ToolCall) {
		id := string('a' + rune(calls.Add(1)))
		return "tool_calls", "", []schema.ToolCall{invocation(id, SearchModels, `{"keyword":"`+id+`"}`)}
	})
	lookup := func(context.Context, string, string) (Finding, error) { return Finding{}, nil }
	out, err := engine.Explore(t.Context(), "可用模型", []string{SearchModels}, lookup)
	if err != nil || len(out) != maxRounds || calls.Load() != maxRounds {
		t.Fatal("未限制工具轮数", out, err)
	}
	_, err = engine.Explore(t.Context(), "可用模型", []string{SearchModels}, func(context.Context, string, string) (Finding, error) {
		return Finding{Items: []Hit{{Code: strings.Repeat("X", maxToolBytes)}}}, nil
	})
	if !errors.Is(err, ErrScope) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	_, err = engine.Explore(ctx, "可用模型", []string{SearchModels}, func(context.Context, string, string) (Finding, error) { cancel(); return Finding{}, nil })
	if !errors.Is(err, ErrModel) || len(engine.slots) != 0 {
		t.Fatal("取消时没有回收并发额度", err)
	}
	engine.slots <- struct{}{}
	engine.slots <- struct{}{}
	if _, err = engine.Explore(t.Context(), "模型", []string{SearchModels}, lookup); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
}
