/**
 * [INPUT]: PDS 验证的应用身份或开发会话、固定版本订阅及 GET 或 POST 参数。
 * [OUTPUT]: 以同一执行口径返回接口结果和带追踪号的预览 JSON。校验明细筛选、共同周期参数和翻页批次。
 * [POS]: 结构变化返回复核提示。执行前核对冻结的本体版本与 PDD 计划。权限校验与 PDQ 共用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
	"pda-open-engine/backend/common-open-engine/auth"
)

type invocation struct {
	Navigation
	Code   string              `json:"apiId"`
	Page   int                 `json:"page"`
	Size   int                 `json:"pageSize"`
	Batch  string              `json:"batch"`
	Params map[string][]string `json:"params"`
}

func pagination(page, size *int) bool {
	if *page == 0 {
		*page = 1
	}
	if *size == 0 {
		*size = 50
	}
	return *page > 0 && *page <= maxGroups && *size > 0 && *size <= 500
}
func envelope(code int, msg string) row {
	return row{"code": code, "msg": msg, "data": []row{}, "traceId": randomID()[:24], "schemaVersion": "1.0.0"}
}
func response(data result, page, size int, state *refreshState) row {
	n := len(data.Rows)
	start := min((page-1)*size, n)
	end := min(start+size, n)
	out := envelope(0, "成功")
	if end == start {
		out = envelope(3001, "查询结果为空")
	}
	out["data"] = data.Rows[start:end]
	out["page"], out["pageSize"], out["total"] = page, size, n
	out["asOf"] = data.AsOf
	if data.View != nil {
		out["hierarchy"] = data.View
	}
	if len(data.Units) > 0 {
		out["units"] = data.Units
	}
	if state != nil {
		out["batch"] = state.Batch
		out["batchState"] = state.State
	}
	return out
}

func (in *invocation) parse(r request) error {
	if r.Method == "POST" {
		if r.URL.RawQuery != "" {
			return invalid
		}
		return r.decode(in)
	}
	if r.Method != "GET" {
		return invalid
	}
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return invalid
	}
	in.Params = map[string][]string{}
	for key, values := range params {
		if strings.HasPrefix(key, "params.") {
			in.Params[strings.TrimPrefix(key, "params.")] = values
			continue
		}
		if len(values) != 1 {
			return invalid
		}
		if strings.HasPrefix(key, "path.") {
			if in.Path == nil {
				in.Path = map[string]string{}
			}
			in.Path[strings.TrimPrefix(key, "path.")] = values[0]
			continue
		}
		switch key {
		case "level":
			in.Level = values[0]
		case "apiId":
			in.Code = values[0]
		case "page":
			in.Page, err = strconv.Atoi(values[0])
		case "pageSize":
			in.Size, err = strconv.Atoi(values[0])
		case "batch":
			in.Batch = values[0]
		default:
			return invalid
		}
		if err != nil {
			return invalid
		}
	}
	return nil
}

func invoke(r request) (any, error) {
	if auth.Current(r.Request).Session != "application" || !r.user.HasFeature("query") {
		return nil, denied
	}
	var in invocation
	if in.parse(r) != nil {
		return envelope(4002, "参数类型、名称或分页范围无效"), nil
	}
	return r.serviceResult(in, r.Method, 0), nil
}

// 预览只接受已发布服务的输入。浏览器不接收应用密钥，不执行调用方提供的查询定义。
func previewService(r request) (any, error) {
	if !canEdit(r.user) || auth.Current(r.Request).Session == "application" {
		return nil, denied
	}
	var in struct {
		Revision int64      `json:"revision"`
		Method   string     `json:"method"`
		Request  invocation `json:"request"`
	}
	if r.URL.RawQuery != "" || r.decode(&in) != nil || in.Revision < 1 || (in.Method != "GET" && in.Method != "POST") {
		return nil, invalid
	}
	result := r.serviceResult(in.Request, in.Method, in.Revision)
	// 直接排版原始 JSON 数字，避免浏览器把超出安全整数范围的金额改写。
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, unavailable
	}
	return row{"traceId": result["traceId"], "code": result["code"], "msg": result["msg"], "json": string(raw)}, nil
}

// 正式调用取已订阅的当前版本。预览还要核对用户打开详情时的版本。
func (r request) serviceResult(in invocation, method string, revision int64) row {
	if !pagination(&in.Page, &in.Size) {
		return envelope(4002, "参数类型、名称或分页范围无效")
	}
	if in.Code == "" {
		return envelope(4001, "请提供 apiId")
	}
	r.audit.Subject = in.Code
	a, pub, err := r.publication("service", in.Code)
	r.audit.Revision = a.Revision
	if errors.Is(err, unavailable) {
		return errResponse(err)
	}
	if err != nil || pub.Disabled {
		return envelope(4041, "接口尚未发布")
	}
	if revision > 0 && a.Revision != revision {
		return envelope(4091, "接口版本已变更，请刷新后核对订阅")
	}
	if err = r.subscribed(r.Context(), a, r.user.ID); err != nil {
		return errResponse(err)
	}
	version := a.Revision
	if pub.Method != method {
		return envelope(4005, "调用方式与发布版本不一致")
	}
	if pub.Plan.Query.Where == nil {
		pub.Plan.Query.Where = map[string][]string{}
	}
	if len(in.Params)+len(pub.Plan.Query.Where) > maxFilterFields {
		return envelope(4002, "固定和动态筛选合计不能超过 24 个字段")
	}
	for k, v := range in.Params {
		if !slices.Contains(pub.Parameters, k) {
			return envelope(4002, "请核对可用筛选参数及取值数量")
		}
		if err := validateFilter(v); err != nil {
			return envelope(4002, err.Error())
		}
		pub.Plan.Query.Where[k] = v
	}
	p, err := r.currentPlan(r.Context(), r.user, pub.Plan)
	if err != nil {
		return errResponse(err)
	}
	var data result
	var current *refreshState
	if pub.Mode == "realtime" {
		if in.Batch != "" {
			return envelope(4002, "实时接口没有固定批次")
		}
		data, err = r.explore(r.Context(), p, in.Navigation)
	} else {
		if in.Page > 1 && in.Batch == "" {
			return envelope(4002, "固定批次翻页需传回第一页的 batch")
		}
		var state refreshState
		if pub.Job != nil {
			a, _, err = r.linked(*pub.Job)
			if err != nil {
				return errResponse(err)
			}
		}
		state, err = r.state(r.Context(), a)
		if err == nil {
			current = &state
			data, err = r.readView(r.Context(), state, p, in.Navigation, in.Batch)
		}
	}
	if err != nil {
		return errResponse(err)
	}
	out := response(data, in.Page, in.Size, current)
	out["revision"] = version
	if revision == 0 {
		log.Ctx(r.Context()).Info().Str("trace_id", out["traceId"].(string)).Str("api", in.Code).Int64("revision", version).Str("stage", r.stage).Str("account", r.user.ID).Int("groups", len(data.Rows)).Msg("数据服务调用")
	}
	return out
}
func errResponse(err error) row {
	switch {
	case errors.Is(err, denied):
		return envelope(4031, "未订阅此版本或当前授权不足")
	case errors.Is(err, invalidPeriodFilter):
		return envelope(4002, err.Error())
	case errors.Is(err, invalidView):
		return envelope(4002, invalidView.Error())
	case errors.Is(err, staleModel):
		return envelope(4091, staleModel.Error())
	case errors.Is(err, staleBatch):
		return envelope(4091, staleBatch.Error())
	case errors.Is(err, staleJob):
		return envelope(4091, staleJob.Error())
	case errors.Is(err, staleHierarchy):
		return envelope(4091, staleHierarchy.Error())
	case errors.Is(err, staleConcept):
		return envelope(4091, staleConcept.Error())
	case errors.Is(err, notReady):
		return envelope(4091, notReady.Error())
	default:
		return envelope(5001, "指标执行失败，请核对来源与口径")
	}
}
