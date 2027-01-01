/**
 * [INPUT]: 用户选择的输出列、分组、公开参数、任务引用和预期版本。
 * [OUTPUT]: 服务发布前检查物理模型。核验本体参数和下钻范围并冻结指标图。区分手动刷新目标，授权前复核任务版本。普通与指标 API 共用密钥签发、轮换和撤销。
 * [POS]: 发布不接受自行构造的依赖快照。调用端只能选择已发布接口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

type publishInput struct {
	Job        *JobRef  `json:"job,omitempty"`
	Code       string   `json:"apiId"`
	Revision   int64    `json:"revision"`
	Name       string   `json:"name"`
	Query      Query    `json:"query"`
	Method     string   `json:"method"`
	Mode       string   `json:"mode"`
	Interval   int      `json:"interval"`
	Parameters []string `json:"parameters"`
	Disabled   bool     `json:"disabled"`
}

func (r request) publication(kind, code string) (asset, Publication, error) {
	a, err := r.latest(r.Context(), kind, code)
	var pub Publication
	if err != nil {
		return a, pub, err
	}
	if a.Revision == 0 {
		return a, pub, errors.New("服务未发布")
	}
	if json.Unmarshal(a.Body, &pub) != nil {
		return a, pub, unavailable
	}
	return a, pub, nil
}

func publish(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in publishInput
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	r.audit.Subject = in.Code
	if in.Disabled {
		r.audit.Action = "service.disable"
	}
	admin := r.user.HasFeature("system")
	if in.Disabled {
		a, old, err := r.publication("service", in.Code)
		if err != nil {
			return nil, err
		}
		if a.Revision != in.Revision || old.Disabled {
			return nil, conflict
		}
		old.Disabled = true
		return r.save(r.Context(), "service", a.Code, r.user.ID, a.Revision, old, admin)
	}
	if !identifier.MatchString(in.Code) || strings.TrimSpace(in.Name) == "" || len(in.Name) > 300 || !slices.Contains([]string{"GET", "POST"}, in.Method) {
		return nil, invalid
	}
	if in.Job != nil {
		if in.Mode != "materialized" || len(in.Parameters) > 0 || !emptyQuery(in.Query) {
			return nil, invalid
		}
		_, job, err := r.linked(*in.Job)
		if err != nil {
			return nil, err
		}
		plan, err := r.currentPlan(r.Context(), r.user, job.Plan)
		if err != nil {
			return nil, err
		}
		if r.warehouse.db == nil {
			return nil, unavailable
		}
		if err := r.verifyModels(plan); err != nil {
			return nil, err
		}
		pub := Publication{Name: strings.TrimSpace(in.Name), Method: in.Method, Mode: in.Mode, Job: in.Job, Plan: plan.Plan}
		return r.save(r.Context(), "service", in.Code, r.user.ID, in.Revision, pub, admin)
	}
	if in.Mode == "" {
		in.Mode = "scheduled"
	}
	if in.Mode == "scheduled" && in.Interval == 0 {
		in.Interval = 60
	}
	if !slices.Contains([]string{"scheduled", "precomputed", "realtime"}, in.Mode) ||
		(in.Mode == "scheduled" && (in.Interval < 1 || in.Interval > 43200)) {
		return nil, invalid
	}
	if in.Mode != "realtime" && len(in.Parameters) > 0 {
		return nil, errors.New("固定批次不能接受明细筛选，请改为实时计算")
	}
	p, err := r.resolve(in.Query)
	if err != nil {
		return nil, err
	}
	if err := r.verifyModels(p); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, key := range in.Parameters {
		if p.levelIndex(key) >= 0 {
			return nil, errors.New("层级下钻请使用 level 与 path，不能重复开放为筛选参数")
		}
		if !identifier.MatchString(key) || seen[key] || len(in.Query.Where[key]) != 0 {
			return nil, errors.New("参数与固定条件冲突或重复")
		}
		if _, ok := p.bindings[key]; !ok {
			if err := p.rawField(key); err != nil {
				return nil, err
			}
		}
		seen[key] = true
	}
	if r.warehouse.db == nil {
		return nil, unavailable
	}
	pub := Publication{Name: strings.TrimSpace(in.Name), Method: in.Method, Mode: in.Mode, Interval: in.Interval, Parameters: in.Parameters, Plan: p.Plan}
	return r.save(r.Context(), "service", in.Code, r.user.ID, in.Revision, pub, admin)
}

func refresh(r request) (any, error)    { return r.refreshVersion("service") }
func refreshJob(r request) (any, error) { return r.refreshVersion("job") }
func (r request) refreshVersion(kind string) (any, error) {
	var in struct {
		Code     string `json:"apiId"`
		Job      string `json:"jobId"`
		Revision int64  `json:"revision"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	if in.Revision < 1 || (kind == "job" && in.Code != "") || (kind == "service" && in.Job != "") {
		return nil, invalid
	}
	if kind == "job" {
		in.Code = in.Job
	}
	if !identifier.MatchString(in.Code) {
		return nil, invalid
	}
	r.audit.Subject, r.audit.Revision = in.Code, in.Revision
	a, pub, err := r.publication(kind, in.Code)
	if err != nil {
		return nil, err
	}
	if in.Revision != a.Revision || pub.Disabled {
		return nil, conflict
	}
	if !canEdit(r.user) || (a.Owner != r.user.ID && !r.user.HasFeature("system")) {
		return nil, denied
	}
	if pub.Job != nil {
		return nil, errors.New("接口引用计算任务，请在 PDT 刷新来源任务")
	}
	if pub.Mode == "realtime" {
		return nil, errors.New("实时接口按请求计算，无需手动刷新")
	}
	if _, err := r.currentPlan(r.Context(), r.user, pub.Plan); err != nil {
		return nil, err
	}
	if err := r.refresh(r.Context(), a, pub, time.Now(), true); err != nil {
		return nil, err
	}
	return r.state(r.Context(), a)
}
func credential(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	var in struct {
		Action string `json:"action"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	if in.Action == "create" {
		r.audit.Action = "key.create"
		key, err := r.issue(r.Context(), r.user.ID)
		return row{"key": key}, err
	}
	if in.Action != "rotate" && in.Action != "revoke" {
		return nil, invalid
	}
	if in.Action == "revoke" {
		r.audit.Action = "key.revoke"
	}
	key, err := r.rotate(r.Context(), r.user.ID, in.Action == "revoke")
	return row{"key": key}, err
}
func subscribe(r request) (any, error) {
	if !r.user.HasFeature("grant") {
		return nil, denied
	}
	var in struct {
		Code     string `json:"apiId"`
		Revision int64  `json:"revision"`
		Account  string `json:"account"`
		Remove   bool   `json:"remove"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	r.audit.Subject, r.audit.Revision, r.audit.Target = in.Code, in.Revision, in.Account
	if in.Remove {
		r.audit.Action = "subscription.revoke"
	}
	a, pub, err := r.publication("service", in.Code)
	if err != nil {
		return nil, err
	}
	if a.Revision != in.Revision || pub.Disabled {
		return nil, conflict
	}
	if in.Account == "" || len(in.Account) > 96 {
		return nil, invalid
	}
	if !in.Remove {
		if pub.Job != nil {
			if _, _, err := r.linked(*pub.Job); err != nil {
				return nil, err
			}
		}
		u, err := r.lookup(r.Context(), r.stage, in.Account)
		if err != nil {
			return nil, unavailable
		}
		if u.ID == "" || !u.HasModule("PDD") || !u.HasFeature("query") {
			return nil, denied
		}
		if _, err := r.currentPlan(r.Context(), u, pub.Plan); err != nil {
			return nil, err
		}
	}
	if err := r.subscribe(r.Context(), a, in.Account, r.user.ID, in.Remove); err != nil {
		return nil, err
	}
	return row{"subscribed": !in.Remove}, nil
}
