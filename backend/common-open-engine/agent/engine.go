/**
 * [INPUT]: 服务端指定的模型，业务包提供的任务说明、授权元数据和校验器。
 * [OUTPUT]: Open 编译各环境 Eino 草稿链。Explore 独立绑定只读工具。From 取当前环境引擎。
 * [POS]: 草稿与目录检索共用并发额度。工具只在当次检索可见。模型不能直接执行 SQL 或 API。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

const timeout = 45 * time.Second

var (
	ErrOffline = errors.New("当前环境未配置 AI 小数，请联系管理员")
	ErrBusy    = errors.New("AI 小数正在处理其他请求，请稍后重试")
	ErrModel   = errors.New("AI 小数暂时无法响应，请检查模型服务或稍后重试")
	ErrDraft   = errors.New("草稿未通过校验，请明确模型、字段和计算方式")
	ErrInput   = errors.New("请填写 1 至 600 字的需求，并将当前语句缩短到 4000 字以内")
	ErrScope   = errors.New("授权目录过大，请指定一个模型后重试")
)

type Task struct {
	Instruction string
	Question    string
	Metadata    string
	Current     string
	Validate    func(string) error
}

type Answer struct {
	Draft string `json:"draft,omitempty"`
	Ask   string `json:"ask,omitempty"`
}

type Status struct {
	Enabled     bool   `json:"enabled"`
	Model       string `json:"model,omitempty"`
	Local       bool   `json:"local"`
	ToolCalling bool   `json:"toolCalling,omitempty"`
}

type Engine struct {
	status   Status
	flow     compose.Runnable[Task, *schema.Message]
	chat     model.BaseChatModel
	protocol string
	slots    chan struct{}
}

type Registry map[string]*Engine
type registryKey struct{}

func Open(ctx context.Context, settings Settings) (Registry, error) {
	engines := Registry{}
	for stage, cfg := range settings {
		if err := cfg.validate(); err != nil {
			return nil, err
		}
		limit, temp := 512, float32(0)
		// 禁止重定向带走请求正文和认证信息。模型无权指定下游地址。
		client := &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
			BaseURL: cfg.BaseURL, Model: cfg.Model, APIKey: cfg.APIKey, HTTPClient: client,
			Temperature: &temp, MaxTokens: &limit,
		})
		if err != nil {
			return nil, errors.New("AI 模型初始化失败，请检查 agent 配置")
		}
		flow, err := compose.NewChain[Task, *schema.Message]().
			AppendLambda(compose.InvokableLambda(messages)).
			AppendChatModel(model).Compile(ctx)
		if err != nil {
			return nil, errors.New("AI 小数编排初始化失败")
		}
		engines[stage] = &Engine{
			status: Status{Enabled: true, Model: cfg.Model, Local: cfg.local, ToolCalling: cfg.ToolCalling == "native" || cfg.ToolCalling == "local"},
			flow:   flow, chat: model, protocol: cfg.ToolCalling, slots: make(chan struct{}, 2),
		}
	}
	return engines, nil
}

func (s Registry) Wrap(next http.Handler) http.Handler {
	if len(s) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), registryKey{}, s)))
	})
}

func From(ctx context.Context, stage string) *Engine {
	engines, _ := ctx.Value(registryKey{}).(Registry)
	return engines[stage]
}

func (e *Engine) Status() Status {
	if e == nil {
		return Status{}
	}
	return e.status
}

func messages(_ context.Context, t Task) ([]*schema.Message, error) {
	user := "可用资源（仅供参考）\n" + t.Metadata
	if t.Current != "" {
		user += "\n用户选定的当前草稿\n" + t.Current
	}
	user += "\n需求\n" + strings.TrimSpace(t.Question)
	return []*schema.Message{schema.SystemMessage(t.Instruction), schema.UserMessage(user)}, nil
}

func (e *Engine) Suggest(ctx context.Context, t Task) (Answer, error) {
	if e == nil {
		return Answer{}, ErrOffline
	}
	if t.Validate == nil || t.Instruction == "" || strings.TrimSpace(t.Question) == "" || utf8.RuneCountInString(t.Question) > 600 || utf8.RuneCountInString(t.Current) > 4000 {
		return Answer{}, ErrInput
	}
	if len(t.Metadata) > 8192 {
		return Answer{}, ErrScope
	}
	select {
	case e.slots <- struct{}{}:
		defer func() { <-e.slots }()
	default:
		return Answer{}, ErrBusy
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	reply, err := e.flow.Invoke(ctx, t)
	if err != nil || ctx.Err() != nil || reply == nil {
		return Answer{}, ErrModel
	}
	// 即便截断的位置恰好能通过语法检查，也可能丢失筛选条件。
	if len(reply.ToolCalls) != 0 || (reply.ResponseMeta != nil && reply.ResponseMeta.FinishReason != "" && reply.ResponseMeta.FinishReason != "stop") {
		return Answer{}, ErrDraft
	}
	draft := strings.TrimSpace(reply.Content)
	if strings.HasPrefix(draft, "?") || strings.HasPrefix(draft, "？") {
		ask := strings.TrimSpace(strings.TrimLeft(draft, "?？"))
		if ask != "" && !strings.Contains(ask, "\n") && utf8.RuneCountInString(ask) <= 160 {
			return Answer{Ask: ask}, nil
		}
		return Answer{}, ErrDraft
	}
	// 兼容小模型给草稿加标记。混合解释、工具调用或多个代码块不直接采用。
	if strings.HasPrefix(draft, "```") && strings.HasSuffix(draft, "```") {
		_, body, ok := strings.Cut(draft, "\n")
		if !ok {
			return Answer{}, ErrDraft
		}
		draft = strings.TrimSpace(strings.TrimSuffix(body, "```"))
	}
	if draft == "" || len(draft) > 16384 || strings.Contains(draft, "```") || t.Validate(draft) != nil {
		return Answer{}, ErrDraft
	}
	return Answer{Draft: draft}, nil
}
