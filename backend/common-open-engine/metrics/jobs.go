/**
 * [INPUT]: PDT 编排的指标、概念与层级版本、分组、固定筛选及计算周期。
 * [OUTPUT]: 冻结任务前核验物理模型。标记失效引用及范围变更。给目录附上已对齐的时间粒度。血缘只读指定指标的可见发布引用。按批次号向 PDQ 和 PDD 提供同一份结果。PDQ 可请求精确数值文本。
 * [POS]: 任务与接口各自维护版本。两端引用任务时共用一个批次指针。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"strings"
)

func emptyQuery(q Query) bool {
	return q.Hierarchy == nil && len(q.Metrics)+len(q.Group)+len(q.Periods)+len(q.Where)+len(q.Versions)+len(q.Concepts) == 0
}

func saveJob(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in struct {
		JobRef
		Name     string `json:"name"`
		Query    Query  `json:"query"`
		Mode     string `json:"mode"`
		Interval int    `json:"interval"`
		Disabled bool   `json:"disabled"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	r.audit.Subject = in.Code
	if in.Disabled {
		r.audit.Action = "job.disable"
	}
	admin := r.user.HasFeature("system")
	if in.Disabled {
		a, pub, err := r.publication("job", in.Code)
		if err != nil {
			return nil, err
		}
		if pub.Disabled || a.Revision != in.Revision {
			return nil, conflict
		}
		pub.Disabled = true
		return r.save(r.Context(), "job", a.Code, r.user.ID, a.Revision, pub, admin)
	}
	if r.warehouse.db == nil {
		return nil, unavailable
	}
	if in.Mode == "" {
		in.Mode = "scheduled"
	}
	if in.Mode == "scheduled" && in.Interval == 0 {
		in.Interval = 60
	}
	if in.Mode == "precomputed" {
		in.Interval = 0
	}
	if strings.TrimSpace(in.Name) == "" || len(in.Name) > 300 || (in.Mode != "scheduled" && in.Mode != "precomputed") || (in.Mode == "scheduled" && (in.Interval < 1 || in.Interval > 43200)) {
		return nil, invalid
	}
	p, err := r.resolve(in.Query)
	if err != nil {
		return nil, err
	}
	if err := r.verifyModels(p); err != nil {
		return nil, err
	}
	pub := Publication{Name: strings.TrimSpace(in.Name), Plan: p.Plan, Mode: in.Mode, Interval: in.Interval}
	return r.save(r.Context(), "job", in.Code, r.user.ID, in.Revision, pub, admin)
}

var staleJob = errors.New("计算任务已改版或停用，请重新选择任务版本")

func (r request) linked(ref JobRef) (asset, Publication, error) {
	a, pub, err := r.publication("job", ref.Code)
	if err != nil {
		return a, pub, err
	}
	if a.Revision != ref.Revision || pub.Disabled {
		return a, pub, staleJob
	}
	return a, pub, nil
}

func readJob(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	var in struct {
		JobRef
		Navigation
		Page  int    `json:"page"`
		Size  int    `json:"pageSize"`
		Batch string `json:"batch"`
	}
	if err := r.decode(&in); err != nil || !pagination(&in.Page, &in.Size) || in.Page > 1 && in.Batch == "" {
		return nil, invalid
	}
	r.audit.Subject, r.audit.Revision = in.Code, in.Revision
	a, pub, err := r.linked(in.JobRef)
	if err != nil {
		return nil, err
	}
	p, err := r.currentPlan(r.Context(), r.user, pub.Plan)
	if err != nil {
		return nil, err
	}
	state, err := r.state(r.Context(), a)
	if err != nil {
		return nil, err
	}
	data, err := r.readView(r.Context(), state, p, in.Navigation, in.Batch)
	if err != nil {
		return nil, err
	}
	return r.tableResponse(data, in.Page, in.Size, &state), nil
}

// 目录传空编码。查血缘时先过滤冻结计划，跳过订阅和批次状态读取。
func (r request) publications(kind string, index ontologyIndex, metric string) ([]row, error) {
	visible := []row{}
	if kind == "service" && !r.user.HasModule("PDD") {
		return visible, nil
	}
	assets, err := r.list(r.Context(), kind, "")
	if err != nil {
		return nil, err
	}
	for _, a := range assets {
		var v Publication
		if json.Unmarshal(a.Body, &v) != nil {
			return nil, unavailable
		}
		if metric != "" && (v.Disabled || v.Plan.Query.Versions[metric] == 0) {
			continue
		}
		item := row{"code": a.Code, "revision": a.Revision, "owner": a.Owner, "name": v.Name, "method": v.Method, "mode": v.Mode, "interval": v.Interval, "disabled": v.Disabled}
		allowed, stale := index.status(v.Plan.Query)
		plan, planErr := compile(r.catalog, r.user, v.Plan)
		if planErr != nil || !allowed {
			if metric == "" && (a.Owner == r.user.ID || r.user.HasFeature("system") || (kind == "service" && r.user.HasFeature("grant"))) {
				visible = append(visible, item)
			}
			continue
		}
		if stale {
			item["stale"] = true
		}
		item["query"] = v.Plan.Query
		if len(plan.timeKeys) > 0 {
			item["timeGrains"] = plan.timeKeys
		}
		item["parameters"] = v.Parameters
		if metric == "" && kind == "service" {
			err := r.subscribed(r.Context(), a, r.user.ID)
			if err != nil && !errors.Is(err, denied) {
				return nil, err
			}
			item["subscribed"] = err == nil
		}
		if v.Job != nil {
			item["job"] = v.Job
			var err error
			a, _, err = r.linked(*v.Job)
			if errors.Is(err, staleJob) {
				item["stale"] = true
				visible = append(visible, item)
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		if metric == "" && v.Mode != "realtime" && !stale && !v.Disabled {
			state, err := r.state(r.Context(), a)
			if err != nil {
				return nil, err
			}
			// 目录不能把另一行范围下的批次展示成当前账号可用的结果。
			if state.Batch != "" && state.Scope != r.signature(plan) {
				state = refreshState{State: "scope_changed"}
			}
			item["refresh"] = state
		}
		visible = append(visible, item)
	}
	return visible, nil
}
