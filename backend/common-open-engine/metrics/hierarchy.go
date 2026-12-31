/**
 * [INPUT]: PDT 人工确认的从细到粗的概念链、字段对照和 PDS 授权目录。
 * [OUTPUT]: 保存、查看和停用层级。固定概念版本并拒绝重复节点或不完整的路径。
 * [POS]: 复用环境资产的版本与所有权。画布只提交概念编码及上级对照，不提交 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"pda-open-engine/backend/common-open-engine/auth"
)

const maxLevels = 8

type Level struct {
	Code     string   `json:"code"`
	Revision int64    `json:"revision"`
	Via      *Mapping `json:"via,omitempty"`
}

type Hierarchy struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Levels   []Level `json:"levels"`
	Disabled bool    `json:"disabled,omitempty"`
}

type HierarchyRef struct {
	Code     string `json:"code"`
	Revision int64  `json:"revision"`
	Level    string `json:"level"`
	Finest   string `json:"finest,omitempty"`
}

func (h Hierarchy) index(code string) int {
	for i, level := range h.Levels {
		if level.Code == code {
			return i
		}
	}
	return -1
}

var staleHierarchy = errors.New("层级关系已更新或停用，请核对连线并重新提交")

// 相邻两层共用一个来源模型的两列。一个层级只有一条上卷路径。
func (h Hierarchy) validate(c auth.Catalog, u auth.Account) error {
	if !identifier.MatchString(h.Code) || !validText(h.Name, 150) || len(h.Levels) < 2 || len(h.Levels) > maxLevels {
		return fmt.Errorf("请填写层级编码和名称，并连接 2 至 %d 个概念", maxLevels)
	}
	for i, level := range h.Levels {
		if !identifier.MatchString(level.Code) || level.Revision < 1 || i != h.index(level.Code) {
			return errors.New("概念编码或版本无效，层级不能重复或成环")
		}
		m := level.Via
		if i == len(h.Levels)-1 {
			if m != nil {
				return errors.New("最上层不能再指定上级对照")
			}
			continue
		}
		if m == nil || m.From == m.To {
			return errors.New("请为每条连线指定对照表、下级码和上级码")
		}
		if u.Data == nil || !identifier.MatchString(m.Model) || !validField(c, u, m.Model, m.From) || !validField(c, u, m.Model, m.To) {
			return denied
		}
	}
	return nil
}

func (e *environment) conceptAt(ctx context.Context, code string, rev int64) (Concept, error) {
	a, err := e.latest(ctx, "concept", code)
	if err != nil {
		return Concept{}, err
	}
	if rev <= 0 || a.Revision != rev {
		return Concept{}, staleConcept
	}
	var v Concept
	if json.Unmarshal(a.Body, &v) != nil || v.Code != code {
		return Concept{}, unavailable
	}
	if v.Disabled {
		return Concept{}, staleConcept
	}
	return v, nil
}

func (e *environment) loadLevels(ctx context.Context, u auth.Account, h Hierarchy, into map[string]Concept) error {
	if err := h.validate(e.catalog, u); err != nil {
		return err
	}
	for _, level := range h.Levels {
		v, err := e.conceptAt(ctx, level.Code, level.Revision)
		if err != nil {
			return err
		}
		if v.Kind == "time" {
			return errors.New("时间概念请使用年、月、日分组")
		}
		if len(projectConcept(e.catalog, u, v).Bindings) == 0 {
			return denied
		}
		into[level.Code] = v
	}
	return nil
}

func (e *environment) hierarchyAt(ctx context.Context, u auth.Account, ref HierarchyRef, into map[string]Concept) (*Hierarchy, error) {
	a, err := e.latest(ctx, "hierarchy", ref.Code)
	if err != nil {
		return nil, err
	}
	if ref.Revision <= 0 || a.Revision != ref.Revision {
		return nil, staleHierarchy
	}
	var h Hierarchy
	if json.Unmarshal(a.Body, &h) != nil || h.Code != ref.Code {
		return nil, unavailable
	}
	if h.Disabled {
		return nil, staleHierarchy
	}
	if err := e.loadLevels(ctx, u, h, into); err != nil {
		return nil, err
	}
	return &h, nil
}

type hierarchyView struct {
	asset
	Stale bool `json:"stale,omitempty"`
}

// 目录在一次请求中只读取一遍各类版本。单个失效或越权的依赖不能中断整页。
type ontologyIndex struct {
	concepts map[string]int64
	chains   map[string]int64
}

func (index ontologyIndex) status(q Query) (allowed, stale bool) {
	if ref := q.Hierarchy; ref != nil {
		v, ok := index.chains[ref.Code]
		if !ok {
			return false, false
		}
		stale = v != ref.Revision
	}
	for code, rev := range q.Concepts {
		v, ok := index.concepts[code]
		if !ok {
			return false, false
		}
		if v != rev {
			stale = true
		}
	}
	return true, stale
}

func hierarchies(r request, visible []conceptView) ([]hierarchyView, ontologyIndex, error) {
	index := ontologyIndex{map[string]int64{}, map[string]int64{}}
	all, err := r.list(r.Context(), "hierarchy", "")
	if err != nil {
		return nil, index, err
	}
	for _, a := range visible {
		var c Concept
		if json.Unmarshal(a.Body, &c) != nil {
			return nil, index, unavailable
		}
		if c.Disabled {
			index.concepts[a.Code] = 0
		} else {
			index.concepts[a.Code] = a.Revision
		}
	}
	out := []hierarchyView{}
	for _, a := range all {
		var h Hierarchy
		if json.Unmarshal(a.Body, &h) != nil || h.Code != a.Code {
			return nil, index, unavailable
		}
		if h.validate(r.catalog, r.user) != nil {
			continue
		}
		stale, allowed := false, true
		for _, l := range h.Levels {
			rev, ok := index.concepts[l.Code]
			if !ok {
				allowed = false
				break
			}
			if rev != l.Revision {
				stale = true
			}
		}
		if allowed {
			out = append(out, hierarchyView{a, stale})
			if h.Disabled || stale {
				index.chains[a.Code] = 0
			} else {
				index.chains[a.Code] = a.Revision
			}
		}
	}
	return out, index, nil
}

// 停用或修复旧版本时允许概念已改版，但使用者必须仍能看到所有节点。
func (r request) checkPrevious(h Hierarchy) error {
	if err := h.validate(r.catalog, r.user); err != nil {
		return err
	}
	for _, level := range h.Levels {
		a, err := r.latest(r.Context(), "concept", level.Code)
		if err != nil {
			return err
		}
		var c Concept
		if json.Unmarshal(a.Body, &c) != nil || c.Code != level.Code {
			return unavailable
		}
		if len(projectConcept(r.catalog, r.user, c).Bindings) == 0 {
			return denied
		}
	}
	return nil
}

func saveHierarchy(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in struct {
		Revision   int64     `json:"revision"`
		Confirmed  bool      `json:"confirmed"`
		Definition Hierarchy `json:"definition"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	h := in.Definition
	r.audit.Subject = h.Code
	if !in.Confirmed {
		return nil, errors.New("请确认每个下级编码只归属一个上级")
	}
	if in.Revision > 0 || h.Disabled {
		a, err := r.latest(r.Context(), "hierarchy", h.Code)
		if err != nil {
			return nil, err
		}
		if a.Revision == 0 || a.Revision != in.Revision {
			return nil, conflict
		}
		var old Hierarchy
		if json.Unmarshal(a.Body, &old) != nil {
			return nil, unavailable
		}
		if err := r.checkPrevious(old); err != nil {
			return nil, err
		}
		if h.Disabled {
			if old.Disabled {
				return nil, conflict
			}
			r.audit.Action = "hierarchy.disable"
			h = old
			h.Disabled = true
		}
	}
	if !h.Disabled {
		if err := r.loadLevels(r.Context(), r.user, h, map[string]Concept{}); err != nil {
			return nil, err
		}
	}
	return r.appendPlan(r.Context(), "hierarchy", h.Code, r.user.ID, in.Revision, h, r.user.HasFeature("system"), nil)
}
