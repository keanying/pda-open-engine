/**
 * [INPUT]: 标准调用的参数对象。回环模型另接收只含当次工具枚举的 JSON Schema。
 * [OUTPUT]: nativeCalls 读取原生调用。localCalls 转换回环结构化响应。exactObject 拒绝重名键和多余内容。
 * [POS]: local 是显式选择的本机协议。远程服务只能走原生 tool_calls。两种协议共用同一套执行前检查。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

func (e *Engine) nativeCalls(ctx context.Context, history []*schema.Message, tools []*schema.ToolInfo, force bool) ([]schema.ToolCall, error) {
	choice := schema.ToolChoiceAllowed
	if force {
		choice = schema.ToolChoiceForced
	}
	reply, err := e.chat.Generate(ctx, history, model.WithTools(tools), model.WithToolChoice(choice))
	if err != nil || reply == nil || ctx.Err() != nil {
		return nil, ErrModel
	}
	if reply.ResponseMeta == nil {
		return nil, ErrTools
	}
	finish := reply.ResponseMeta.FinishReason
	if finish != "stop" && finish != "tool_calls" {
		return nil, ErrTools
	}
	if len(reply.ToolCalls) == 0 && (force || finish != "stop") {
		return nil, ErrTools
	}
	// 模型只决定何时停止查找。自由文本不作为目录、SQL 或查询结果。
	return reply.ToolCalls, nil
}

// DisallowUnknownFields 仍接受重复键和大小写变体。逐个读取固定键，保留原文供下一层验证。
func exactObject(data []byte, keys ...string) (map[string]json.RawMessage, error) {
	if !utf8.Valid(data) {
		return nil, ErrTools
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, ErrTools
	}
	out := map[string]json.RawMessage{}
	for d.More() {
		t, err := d.Token()
		name, ok := t.(string)
		var value json.RawMessage
		if err != nil || !ok || !slices.Contains(keys, name) || out[name] != nil || d.Decode(&value) != nil {
			return nil, ErrTools
		}
		out[name] = value
	}
	if t, err := d.Token(); err != nil || t != json.Delim('}') || len(out) != len(keys) || d.Decode(new(any)) != io.EOF {
		return nil, ErrTools
	}
	return out, nil
}

func localFormat(names []string) map[string]any {
	type object = map[string]any
	arguments := object{"type": "object", "properties": object{"keyword": object{"type": "string"}}, "required": []string{"keyword"}, "additionalProperties": false}
	call := object{"type": "object", "properties": object{"name": object{"type": "string", "enum": names}, "arguments": arguments}, "required": []string{"name", "arguments"}, "additionalProperties": false}
	limit := min(len(names), maxCalls)
	calls := object{"type": "array", "items": call, "minItems": 1, "maxItems": limit}
	format := object{"type": "object", "properties": object{"calls": calls}, "required": []string{"calls"}, "additionalProperties": false}
	return object{"type": "json_schema", "json_schema": object{"name": "catalog_tools", "strict": true, "schema": format}}
}

func (e *Engine) localCalls(ctx context.Context, question string, names []string) ([]schema.ToolCall, error) {
	if !e.status.Local {
		return nil, ErrTools
	}
	var prompt strings.Builder
	prompt.WriteString("按用户需要返回 JSON 工具调用。禁止执行 SQL。按名称或编码检索，关键词来自问题，没有则用空字符串。\n")
	for _, name := range names {
		prompt.WriteString(name + " " + descriptions[name] + "\n")
	}
	if slices.Contains(names, SearchModels) && slices.Contains(names, SearchMetrics) {
		if slices.Contains(names, ListFields) && slices.Contains(names, GetLineage) {
			prompt.WriteString("例如“订单有哪些字段”选择 list_fields，“支付金额怎么算”选择 get_lineage，")
		}
		if slices.Contains(names, SearchAPIs) {
			prompt.WriteString("“销售接口”选择 search_apis，")
		}
		prompt.WriteString(`“统计销售额和订单记录数”输出 {"calls":[{"name":"search_metrics","arguments":{"keyword":"销售额"}},{"name":"search_models","arguments":{"keyword":"订单"}}]}。`)
	}
	messages := []*schema.Message{schema.SystemMessage(prompt.String()), schema.UserMessage(question)}
	reply, err := e.chat.Generate(ctx, messages, openai.WithExtraFields(map[string]any{"response_format": localFormat(names)}))
	if err != nil || reply == nil || ctx.Err() != nil {
		return nil, ErrModel
	}
	if reply.ResponseMeta == nil || reply.ResponseMeta.FinishReason != "stop" || len(reply.ToolCalls) != 0 || len(reply.Content) > 8192 {
		return nil, ErrTools
	}
	obj, err := exactObject([]byte(reply.Content), "calls")
	var raw []json.RawMessage
	if err != nil || json.Unmarshal(obj["calls"], &raw) != nil || len(raw) == 0 || len(raw) > min(len(names), maxCalls) {
		return nil, ErrTools
	}
	calls := make([]schema.ToolCall, 0, len(raw))
	for _, data := range raw {
		fields, err := exactObject(data, "name", "arguments")
		var name string
		if err != nil || json.Unmarshal(fields["name"], &name) != nil {
			return nil, ErrTools
		}
		calls = append(calls, schema.ToolCall{Type: "function", Function: schema.FunctionCall{Name: name, Arguments: string(fields["arguments"])}})
	}
	return calls, nil
}
