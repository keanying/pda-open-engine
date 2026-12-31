/**
 * [INPUT]: PDS 验证的应用身份、固定版本订阅及 GET 或 POST 参数。
 * [OUTPUT]: 返回层级导航、分页结果、计算时间、结构版本和追踪编号。拒绝未发布筛选。
 * [POS]: 执行前核对冻结的本体版本与 PDD 计划。权限校验与 PDQ 共用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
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
func response(data result, page, size int, batch string) row {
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
	if batch != "" {
		out["batch"] = batch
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
	if in.parse(r) != nil || !pagination(&in.Page, &in.Size) {
		return envelope(4002, "参数类型、名称或分页范围无效"), nil
	}
	if in.Code == "" {
		return envelope(4001, "请提供 apiId"), nil
	}
	r.audit.Subject = in.Code
	a, pub, err := r.publication("service", in.Code)
	r.audit.Revision = a.Revision
	if errors.Is(err, unavailable) {
		return errResponse(err), nil
	}
	if err != nil || pub.Disabled {
		return envelope(4041, "接口尚未发布"), nil
	}
	if err = r.subscribed(r.Context(), a, r.user.ID); err != nil {
		return errResponse(err), nil
	}
	version := a.Revision
	if pub.Method != r.Method {
		return envelope(4005, "调用方式与发布版本不一致"), nil
	}
	if pub.Plan.Query.Where == nil {
		pub.Plan.Query.Where = map[string][]string{}
	}
	for k, v := range in.Params {
		if !slices.Contains(pub.Parameters, k) || len(v) == 0 || len(v) > 100 {
			return envelope(4002, "请核对可用筛选参数及取值数量"), nil
		}
		pub.Plan.Query.Where[k] = v
	}
	p, err := r.currentPlan(r.Context(), r.user, pub.Plan)
	if err != nil {
		return errResponse(err), nil
	}
	var data result
	var batch string
	if pub.Mode == "realtime" {
		if in.Batch != "" {
			return envelope(4002, "实时接口没有固定批次"), nil
		}
		data, err = r.explore(r.Context(), p, in.Navigation)
	} else {
		var state refreshState
		if pub.Job != nil {
			a, _, err = r.linked(*pub.Job)
			if err != nil {
				return errResponse(err), nil
			}
		}
		state, err = r.state(r.Context(), a)
		if err == nil {
			batch = state.Batch
			if in.Batch != "" && in.Batch != batch {
				return envelope(4091, "批次已更新，请重新从第一页读取"), nil
			}
			data, err = r.readView(r.Context(), state, p, in.Navigation)
		}
	}
	if err != nil {
		return errResponse(err), nil
	}
	out := response(data, in.Page, in.Size, batch)
	out["revision"] = version
	log.Ctx(r.Context()).Info().Str("trace_id", out["traceId"].(string)).Str("api", in.Code).Int64("revision", version).Str("stage", r.stage).Str("account", r.user.ID).Int("groups", len(data.Rows)).Msg("数据服务调用")
	return out, nil
}
func errResponse(err error) row {
	switch {
	case errors.Is(err, denied):
		return envelope(4031, "未订阅此版本或当前授权不足")
	case errors.Is(err, invalidView):
		return envelope(4002, invalidView.Error())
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
