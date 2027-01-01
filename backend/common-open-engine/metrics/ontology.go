/**
 * [INPUT]: 当前环境的授权目录、模型字段和人工确认的业务概念。
 * [OUTPUT]: 登记和停用带版本的字段映射。时间概念可声明每个来源的最细粒度。查询时核对指定的概念、层级及其来源版本。
 * [POS]: 属于 PDT 共享指标。PDS 控制映射、对照表和来源字段的访问。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
)

type Mapping struct {
	Model string `json:"model"`
	From  string `json:"from"`
	To    string `json:"to"`
}
type Binding struct {
	Model string   `json:"model"`
	Field string   `json:"field"`
	Space string   `json:"space"`
	Via   *Mapping `json:"via,omitempty"`
	Grain string   `json:"grain,omitempty"`
}
type Concept struct {
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Space    string    `json:"space"`
	Meaning  string    `json:"meaning"`
	Bindings []Binding `json:"bindings"`
	Disabled bool      `json:"disabled,omitempty"`
}

var staleConcept = errors.New("业务本体已更新或停用，请核对映射并重新提交")

func validText(s string, n int) bool {
	return strings.TrimSpace(s) != "" && s == strings.TrimSpace(s) && len(s) <= n
}

func checkConcept(c auth.Catalog, u auth.Account, v Concept) error {
	if u.Data == nil {
		return denied
	}
	if !identifier.MatchString(v.Code) || !validText(v.Name, 150) || !validText(v.Space, 128) || !validText(v.Meaning, 1200) ||
		!slices.Contains([]string{"entity", "time", "category"}, v.Kind) || len(v.Bindings) < 1 || len(v.Bindings) > 32 {
		return errors.New("请填写概念编码、名称、类型、标准编码体系、业务含义和 1 至 32 项来源")
	}
	seen := map[string]bool{}
	for _, b := range v.Bindings {
		if !identifier.MatchString(b.Model) || !validField(c, u, b.Model, b.Field) {
			return denied
		}
		if seen[b.Model] {
			return errors.New("同一概念在一个模型只能绑定一个字段，请为不同业务角色分别定义概念")
		}
		seen[b.Model] = true
		if !validText(b.Space, 128) {
			return errors.New("请确认每个来源字段的编码体系")
		}
		if b.Space == v.Space {
			if b.Via != nil {
				return errors.New("相同编码体系应直接绑定，请移除对照表")
			}
			continue
		}
		m := b.Via
		if m == nil || m.From == m.To {
			return fmt.Errorf("%s 与标准编码不同，请配置来源到标准编码的对照表", b.Model)
		}
		if !identifier.MatchString(m.Model) || !validField(c, u, m.Model, m.From) || !validField(c, u, m.Model, m.To) {
			return denied
		}
	}
	return checkTimeSources(v)
}

type conceptView struct {
	asset
	Partial bool `json:"partial,omitempty"`
}

// 目录只展示有权查看的字段。部分可见的概念可用于查询，不允许覆盖未显示的绑定。
func projectConcept(c auth.Catalog, u auth.Account, v Concept) Concept {
	visible := v
	visible.Bindings = nil
	for _, b := range v.Bindings {
		one := v
		one.Bindings = []Binding{b}
		if checkConcept(c, u, one) == nil {
			visible.Bindings = append(visible.Bindings, b)
		}
	}
	return visible
}

func concepts(r request) ([]conceptView, error) {
	list, err := r.list(r.Context(), "concept", "")
	if err != nil {
		return nil, err
	}
	out := []conceptView{}
	for _, a := range list {
		var v Concept
		if json.Unmarshal(a.Body, &v) != nil || a.Code != v.Code {
			return nil, unavailable
		}
		view := projectConcept(r.catalog, r.user, v)
		if len(view.Bindings) > 0 {
			a.Body, _ = json.Marshal(view)
			out = append(out, conceptView{a, len(view.Bindings) < len(v.Bindings)})
		}
	}
	return out, nil
}

func saveConcept(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in struct {
		Revision   int64   `json:"revision"`
		Confirmed  bool    `json:"confirmed"`
		Definition Concept `json:"definition"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	v := in.Definition
	r.audit.Subject = v.Code
	if !in.Confirmed {
		return nil, errors.New("请逐项确认业务含义、来源字段和编码体系")
	}
	admin := r.user.HasFeature("system")
	if in.Revision > 0 || v.Disabled {
		a, err := r.latest(r.Context(), "concept", v.Code)
		if err != nil {
			return nil, err
		}
		if a.Revision == 0 || a.Revision != in.Revision {
			return nil, conflict
		}
		var old Concept
		if json.Unmarshal(a.Body, &old) != nil {
			return nil, unavailable
		}
		if checkConcept(r.catalog, r.user, old) != nil {
			return nil, denied
		}
		if v.Disabled {
			if old.Disabled {
				return nil, conflict
			}
			r.audit.Action = "concept.disable"
			v = old
			v.Disabled = true
		}
	}
	if err := checkConcept(r.catalog, r.user, v); err != nil {
		return nil, err
	}
	return r.appendPlan(r.Context(), "concept", v.Code, r.user.ID, in.Revision, v, admin, nil)
}

// 任务与接口固定概念版本。禁止自动跟随新的映射，也不允许回退到未经确认的同名字段。
func (e *environment) currentPlan(ctx context.Context, u auth.Account, p Plan) (compiled, error) {
	if len(p.Query.Concepts) > 24 {
		return compiled{}, errors.New("一次查询最多引用 24 个业务概念")
	}
	p.Concepts = map[string]Concept{}
	p.Hierarchy = nil
	if ref := p.Query.Hierarchy; ref != nil {
		h, err := e.hierarchyAt(ctx, u, *ref, p.Concepts)
		if err != nil {
			return compiled{}, err
		}
		p.Hierarchy = h
	}
	for code, rev := range p.Query.Concepts {
		if _, duplicate := p.Concepts[code]; duplicate {
			return compiled{}, invalidView
		}
		v, err := e.conceptAt(ctx, code, rev)
		if err != nil {
			return compiled{}, err
		}
		p.Concepts[code] = v
	}
	return compile(e.catalog, u, p)
}
