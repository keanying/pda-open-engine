/**
 * [INPUT]: 按用户权限裁剪的资源名与编码、本轮问题和最近两次提问。
 * [OUTPUT]: AnalysisTask 选择来源、分组和筛选。ValidateHistory 核对长度和条数，WithHistory 追加已复核的提问。WithSelection 只复用来源与分组。
 * [POS]: 只向推理服务发送提问和元数据。业务模块负责解释编码、复核授权和执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import (
	"encoding/json"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

type Resources struct {
	Metrics    map[string]string
	Models     map[string]string
	Dimensions map[string]string
}

type Choice struct {
	Sources []string            `json:"sources"`
	Group   []string            `json:"group"`
	Where   map[string][]string `json:"where,omitempty"`
}

const sourcePrompt = "你是数据查询助手。只返回一行 JSON，没有提出具体查询需求时只回复 ?需要查询什么数据？\n" +
	"格式 {\"sources\":[],\"group\":[]}。只用清单中现有英文编码。sources 选择指标或模型，优先已定义的指标。查明细、记录数、模型字段时选模型，也可与指标混合。group 只选用户明确指定的分组，缺省 []。不要把分组放进 sources。只有原文明确筛选条件时加 where，键为维度编码，值为原文取值的字符串数组。\n" +
	"例如有“客流=visitors，门店明细=store”，维度“区域=area”，问“按区域看客流和门店记录数”输出 {\"sources\":[\"visitors\",\"store\"],\"group\":[\"area\"]}。"

// ValidateHistory 让业务模块在复核历史提问的来源之前，先限制输入量。
func ValidateHistory(history []string) error {
	if len(history) > 2 {
		return ErrInput
	}
	for _, q := range history {
		if strings.TrimSpace(q) == "" || utf8.RuneCountInString(q) > 600 {
			return ErrInput
		}
	}
	return nil
}

func (t Task) WithHistory(history []string) (Task, error) {
	if len(history) == 0 {
		return t, nil
	}
	if err := ValidateHistory(history); err != nil {
		return Task{}, err
	}
	previous, _ := json.Marshal(history)
	t.Metadata += "\n此前用户提问（仅限本轮追问参考，以最新需求为准）" + string(previous) + "\n"
	return t, nil
}

// 追问不把筛选值、结果行或生成的 SQL 放入上轮选择。
func (t Task) WithSelection(c Choice) Task {
	c.Where = nil
	prior, _ := json.Marshal(c)
	t.Metadata += "上轮选择 " + string(prior) + "\n"
	return t
}

func resourceNames(names map[string]string) string {
	entries := make([]string, 0, len(names))
	for _, code := range slices.Sorted(maps.Keys(names)) {
		entries = append(entries, strings.Join(strings.Fields(names[code]), " ")+"="+code)
	}
	return strings.Join(entries, "，") + "\n"
}

// 选择与 SQL 起草分开。此阶段没有工具调用，也不接受自由 SQL。
func AnalysisTask(resources Resources, question string, out *Choice) Task {
	meta := "来源清单\n指标：" + resourceNames(resources.Metrics) + "模型：" + resourceNames(resources.Models) + "维度清单\n分组：" + resourceNames(resources.Dimensions)
	return Task{Instruction: sourcePrompt, Question: question, Metadata: meta, Validate: func(answer string) error {
		decoder := json.NewDecoder(strings.NewReader(answer))
		decoder.DisallowUnknownFields()
		var choice Choice
		if decoder.Decode(&choice) != nil || decoder.Decode(new(any)) != io.EOF || len(choice.Sources) == 0 || len(choice.Sources) > 32 || len(choice.Group) > 12 || len(choice.Where) > 24 {
			return ErrDraft
		}
		*out = choice
		return nil
	}}
}
