/**
 * [INPUT]: PDQ 可附加本次模型聚合。PDS 鉴权后的模块路由、结构化定义、查询或发布请求。
 * [OUTPUT]: PDT 采集、分层预览和登记。PDQ 校验问数方案，按已执行的层级生成普通 API 来源。两者共用血缘和精确金额。PDD 发布、订阅、轮换密钥、预览与调用。
 * [POS]: 三个模块只挂载各自操作。固定环境和身份来自中间件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"mime"
	"net/http"
	"slices"
	"time"

	"github.com/rs/zerolog/log"
	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/auth"
)

type request struct {
	*environment
	*http.Request
	user  auth.Account
	audit *event
}
type action func(request) (any, error)

var invalid = errors.New("参数格式不正确，请检查 JSON、字段名与类型")

func handle(mux *http.ServeMux, route, operation string, fn action) {
	mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		env, _ := r.Context().Value(envKey{}).(*environment)
		principal := auth.Current(r)
		if env == nil || principal.ID == "" {
			http.Error(w, "缺少可用的指标环境或身份", 403)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 65*time.Second)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		started := time.Now()
		trace := w.Header().Get("X-Request-ID")
		if trace == "" {
			trace = randomID()[:16]
		}
		req := request{env, r.WithContext(ctx), principal.Account, &event{Action: operation, Trace: trace}}
		result, err := fn(req)
		status := 200
		if err != nil {
			status = 422
			switch {
			case errors.Is(err, denied):
				status = 403
			case errors.Is(err, staleModel), errors.Is(err, staleBatch), errors.Is(err, staleJob), errors.Is(err, staleHierarchy), errors.Is(err, staleConcept), errors.Is(err, conflict), errors.Is(err, notReady):
				status = 409
			case errors.Is(err, invalid):
				status = 400
			case errors.Is(err, agent.ErrBusy):
				status = 429
			case errors.Is(err, unavailable), errors.Is(err, agent.ErrOffline), errors.Is(err, agent.ErrModel):
				status = 503
			}
		}
		req.record(started, status, result)
		if err != nil {
			http.Error(w, err.Error(), status)
		} else {
			common.WriteJSON(w, result)
		}
		log.Ctx(ctx).Info().Str("account", principal.ID).Str("stage", env.stage).Str("operation", route).Int("http", status).Int64("duration_ms", time.Since(started).Milliseconds()).Msg("指标操作")
	})
}

func (r request) decode(value any) error {
	mimeType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if mimeType != "application/json" || d.Decode(value) != nil || d.Decode(new(any)) != io.EOF {
		return invalid
	}
	return nil
}

func RegisterPDT(mux *http.ServeMux) {
	handle(mux, "POST /metrics/lineage", "", lineage)
	handle(mux, "GET /metrics/assist", "", assistant(true))
	handle(mux, "POST /metrics/assist", "assistant.metric", assistant(true))
	handle(mux, "GET /metrics/models", "", models)
	handle(mux, "POST /metrics/models", "model.save", saveModel)
	handle(mux, "POST /metrics/models/preview", "model.preview", previewModel)
	handle(mux, "GET /metrics", "", func(r request) (any, error) { return directory(r, canEdit(r.user)) })
	handle(mux, "POST /metrics", "metric.save", saveMetric)
	handle(mux, "POST /metrics/concepts", "concept.save", saveConcept)
	handle(mux, "POST /metrics/hierarchies", "hierarchy.save", saveHierarchy)
	handle(mux, "POST /metrics/hierarchies/check", "hierarchy.check", inspectHierarchy)
	handle(mux, "POST /metrics/preview", "metric.preview", preview)
	handle(mux, "POST /metrics/jobs", "job.save", saveJob)
	handle(mux, "POST /metrics/jobs/refresh", "job.refresh", refreshJob)
}
func RegisterPDQ(mux *http.ServeMux) {
	handle(mux, "POST /metrics/lineage", "", lineage)
	handle(mux, "GET /metrics/assist", "", assistant(false))
	handle(mux, "POST /metrics/assist", "assistant.query", assistant(false))
	handle(mux, "GET /metrics", "", catalog)
	handle(mux, "POST /metrics/query", "metric.query", query)
	handle(mux, "POST /metrics/batch", "job.read", readJob)
}
func RegisterPDD(mux *http.ServeMux) {
	handle(mux, "GET /metrics/history", "", history)
	handle(mux, "GET /metrics", "", catalog)
	handle(mux, "POST /metrics/publish", "service.publish", publish)
	handle(mux, "POST /metrics/preview", "service.preview", previewService)
	handle(mux, "POST /metrics/refresh", "service.refresh", refresh)
	handle(mux, "POST /metrics/subscription", "subscription.grant", subscribe)
	handle(mux, "POST /metrics/key", "key.rotate", credential)
	handle(mux, "GET /invoke", "invoke", invoke)
	handle(mux, "POST /invoke", "invoke", invoke)
}

func (e *environment) definitions(ctx context.Context) ([]asset, map[string]Definition, error) {
	saved, err := e.list(ctx, "metric", "")
	if err != nil {
		return nil, nil, err
	}
	defs := map[string]Definition{}
	for _, a := range saved {
		var d Definition
		if json.Unmarshal(a.Body, &d) != nil || a.Code != d.Code {
			return nil, nil, unavailable
		}
		defs[a.Code] = d
	}
	return saved, defs, nil
}

func catalog(r request) (any, error) { return directory(r, false) }

type reviewMetric struct {
	asset
	Problem string `json:"problem"`
}

// 目录与对话共用可见范围。标签必须连同公式依赖通过授权与编译。
func (r request) visibleMetrics(assets []asset, defs map[string]Definition, review bool) ([]asset, []reviewMetric) {
	items := []asset{}
	pending := []reviewMetric{}
	for _, a := range assets {
		_, err := compile(r.catalog, r.user, Plan{Query: Query{Metrics: []string{a.Code}}, Definitions: defs})
		if err == nil {
			items = append(items, a)
		} else if _, ok := err.(unitProblem); ok && review && defs[a.Code].Formula != nil && (a.Owner == r.user.ID || r.user.HasFeature("system")) {
			pending = append(pending, reviewMetric{a, err.Error()})
		}
	}
	return items, pending
}

func directory(r request, review bool) (any, error) {
	assets, defs, err := r.definitions(r.Context())
	if err != nil {
		return nil, err
	}
	items, pending := r.visibleMetrics(assets, defs, review)
	visible, err := concepts(r)
	if err != nil {
		return nil, err
	}
	chains, index, err := hierarchies(r, visible)
	if err != nil {
		return nil, err
	}
	services, err := r.publications("service", index, "")
	if err != nil {
		return nil, err
	}
	jobs, err := r.publications("job", index, "")
	if err != nil {
		return nil, err
	}
	out := row{"hierarchies": chains, "concepts": visible, "ready": r.warehouse.db != nil, "metrics": items, "jobs": jobs, "services": services}
	if r.catalog.StarRocks {
		names := make(map[string]string)
		for _, item := range items {
			names[item.Code] = r.catalog.Tags[item.Code]
		}
		for _, item := range pending {
			names[item.Code] = r.catalog.Tags[item.Code]
		}
		out["names"] = names
	}
	if review {
		out["reviewMetrics"] = pending
	}
	return out, nil
}

// 草稿自身由 revision 校验。预览和保存核对展开后的依赖，PDQ 与 PDD 还需核对输出指标。
func (p compiled) versions(assets []asset, draft string) map[string]int64 {
	versions := map[string]int64{}
	for _, a := range assets {
		if _, used := p.Definitions[a.Code]; used && a.Code != draft {
			versions[a.Code] = a.Revision
		}
	}
	return versions
}

func saveMetric(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in struct {
		Definition Definition       `json:"definition"`
		Versions   map[string]int64 `json:"versions"`
		Revision   int64            `json:"revision"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	saved, defs, err := r.definitions(r.Context())
	if err != nil {
		return nil, err
	}
	code := in.Definition.Code
	r.audit.Subject = code
	if err := r.bindDefinition(&in.Definition, defs[code]); err != nil {
		return nil, err
	}
	defs[code] = in.Definition
	p, err := compile(r.catalog, r.user, Plan{Query: Query{Metrics: []string{code}}, Definitions: defs})
	if err != nil {
		return nil, err
	}
	if in.Versions != nil && !maps.Equal(in.Versions, p.versions(saved, code)) {
		return nil, conflict
	}
	if err := r.verifyModels(p); err != nil {
		return nil, err
	}
	// 指标版本只追加。所有编码的最新版本之和就是当前目录序号。
	// 两个进程基于同一张依赖图登记时，唯一键只允许一个成功。
	seq := int64(1)
	for _, a := range saved {
		seq += a.Revision
	}
	return r.appendPlan(r.Context(), "metric", code, r.user.ID, in.Revision, in.Definition, r.user.HasFeature("system"), &seq)
}

func preview(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	var in struct {
		Navigation
		Hierarchy  *HierarchyRef    `json:"hierarchy"`
		Definition Definition       `json:"definition"`
		Versions   map[string]int64 `json:"versions"`
		Group      []string         `json:"group"`
		Concepts   map[string]int64 `json:"concepts"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	assets, defs, err := r.definitions(r.Context())
	if err != nil {
		return nil, err
	}
	d := in.Definition
	r.audit.Subject = d.Code
	if err := r.bindDefinition(&d, defs[d.Code]); err != nil {
		return nil, err
	}
	defs[d.Code] = d
	p, err := r.currentPlan(r.Context(), r.user, Plan{Query: Query{Metrics: []string{d.Code}, Group: in.Group, Concepts: in.Concepts, Hierarchy: in.Hierarchy}, Definitions: defs})
	if err != nil {
		return nil, err
	}
	if in.Versions != nil && !maps.Equal(in.Versions, p.versions(assets, d.Code)) {
		return nil, conflict
	}
	data, err := r.explore(r.Context(), p, in.Navigation)
	if err != nil {
		return nil, err
	}
	return r.tableResponse(data, 1, 20, nil), nil
}

// 网页表格只展示数值。先分页再转成原始数字文本，避免浏览器按双精度数舍入。
// 不改动原始结果、批次或 PDD 调用协议。
func (r request) tableResponse(data result, page, size int, state *refreshState) row {
	out := response(data, page, size, state)
	if r.Header.Get("X-PDA-Metric-Numbers") != "text" {
		return out
	}
	rows := out["data"].([]row)
	cells := make([]row, len(rows))
	for i, source := range rows {
		cells[i] = maps.Clone(source)
		for key, value := range cells[i] {
			if n, ok := value.(json.Number); ok {
				cells[i][key] = n.String()
			}
		}
	}
	out["data"] = cells
	return out
}

// 只冻结实际依赖的版本。可选版本声明用于识别页面打开后的口径变更。
func (r request) resolve(q Query) (compiled, error) {
	return r.resolveMixed(q, nil)
}

// 已登记指标沿用既有版本契约。只有 PDQ 可以在一次查询内补充模型聚合。
func (r request) resolveMixed(q Query, measures []modelMeasure) (compiled, error) {
	assets, defs, err := r.definitions(r.Context())
	if err != nil {
		return compiled{}, err
	}
	p, err := r.currentPlan(r.Context(), r.user, Plan{Query: q, Definitions: defs, measures: measures})
	if err != nil {
		return compiled{}, err
	}
	versions := p.versions(assets, "")
	if q.Versions != nil && !maps.Equal(q.Versions, versions) {
		return compiled{}, conflict
	}
	if len(measures) > 0 {
		if err := r.checkMeasures(p, len(q.Metrics)); err != nil {
			return compiled{}, err
		}
	}
	p.Query.Versions = versions
	return p, nil
}

func query(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	var in struct {
		Navigation
		Query      Query          `json:"query"`
		Measures   []modelMeasure `json:"measures,omitempty"`
		Columns    []string       `json:"columns,omitempty"`
		PrepareAPI bool           `json:"prepareAPI,omitempty"`
		Page       int            `json:"page"`
		Size       int            `json:"pageSize"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	if !pagination(&in.Page, &in.Size) {
		return nil, invalid
	}
	if len(in.Query.Metrics) > 0 {
		r.audit.Subject = in.Query.Metrics[0]
	}
	if in.PrepareAPI && (!r.user.HasModule("PDD") || !canEdit(r.user)) {
		return nil, denied
	}
	if (len(in.Measures) > 0 || in.PrepareAPI) && (!r.catalog.StarRocks || in.Query.Versions == nil) {
		return nil, invalid
	}
	p, err := r.resolveMixed(in.Query, in.Measures)
	if err != nil {
		return nil, err
	}
	// 登记同名标签会改变临时列编码。禁止用旧标题解释新顺序。
	if (len(in.Measures) > 0 || in.PrepareAPI || in.Columns != nil) && !slices.Equal(in.Columns, p.Query.Metrics) {
		return nil, conflict
	}
	data, err := r.explore(r.Context(), p, in.Navigation)
	if err != nil {
		return nil, err
	}
	out := r.tableResponse(data, in.Page, in.Size, nil)
	// 仅转出已运行的视图。临时聚合不登记为标签。PDD 保存、发布和调用时各自复核授权。
	if in.PrepareAPI {
		if sql, err := p.forView(data.View).draftSQL(r.endpointScope()); err == nil {
			out["apiSQL"] = sql
		}
	}
	return out, nil
}
