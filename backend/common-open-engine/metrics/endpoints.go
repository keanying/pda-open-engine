/**
 * [INPUT]: PDD 会话、环境业务库、只读分析库与 PDS 授权。
 * [OUTPUT]: 普通 API 提供目录、识别列、草稿、发布、下线、删除、自助订阅与调用。
 * [POS]: 编辑修订号保护并发写。上线版本独立递增，修改草稿不变更已发布版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

const endpointKind = "endpoint"
const endpointPrefix = "api:"

type endpointState struct {
	Draft    *endpointDefinition `json:"draft,omitempty"`
	Live     *endpointDefinition `json:"live,omitempty"`
	Version  int64               `json:"version"`
	Disabled bool                `json:"disabled,omitempty"`
	Deleted  bool                `json:"deleted,omitempty"`
}

func RegisterEndpoints(mux *http.ServeMux) {
	handle(mux, "GET /endpoints", "", endpoints)
	handle(mux, "POST /endpoints/inspect", "", inspectEndpoint)
	handle(mux, "POST /endpoints/save", "endpoint.save", saveEndpoint)
	handle(mux, "POST /endpoints/debug", "endpoint.debug", debugEndpoint)
	handle(mux, "POST /endpoints/publish", "endpoint.publish", changeEndpoint)
	handle(mux, "POST /endpoints/disable", "endpoint.disable", changeEndpoint)
	handle(mux, "POST /endpoints/delete", "endpoint.delete", changeEndpoint)
	handle(mux, "POST /endpoints/subscription", "endpoint.subscribe", subscribeEndpoint)
	handle(mux, "/serve/{path...}", "invoke", invokeEndpoint)
}

func (r request) canManage(a asset) bool {
	return canEdit(r.user) && (a.Owner == "" || a.Owner == r.user.ID || r.user.HasFeature("system"))
}
func (s endpointState) online() bool { return s.Live != nil && !s.Disabled && !s.Deleted }
func (s endpointState) subscription(id string) asset {
	return asset{Code: endpointPrefix + id, Revision: s.Version}
}

func parseEndpoint(a asset) (endpointState, error) {
	var state endpointState
	if a.Revision == 0 {
		return state, nil
	}
	if json.Unmarshal(a.Body, &state) != nil || state.Live != nil && state.Live.Spec.ID != a.Code || state.Draft != nil && state.Draft.Spec.ID != a.Code {
		return endpointState{}, unavailable
	}
	return state, nil
}

func (r request) readEndpoint(id string) (asset, endpointState, error) {
	r.audit.Subject = id
	if !identifier.MatchString(id) || len(id) > 96 {
		return asset{}, endpointState{}, invalid
	}
	a, err := r.latest(r.Context(), endpointKind, id)
	if err != nil {
		return asset{}, endpointState{}, err
	}
	s, err := parseEndpoint(a)
	return a, s, err
}

func (r request) editableEndpoint(id string, revision int64) (asset, endpointState, error) {
	a, state, err := r.readEndpoint(id)
	if err != nil {
		return a, state, err
	}
	if !r.canManage(a) {
		return a, state, denied
	}
	if state.Deleted || revision != a.Revision {
		return a, state, conflict
	}
	return a, state, nil
}

func (r request) saveEndpointState(id string, revision int64, s endpointState) (any, error) {
	a, err := r.appendPlan(r.Context(), endpointKind, id, r.user.ID, revision, s, r.user.HasFeature("system"), nil)
	if err != nil {
		return nil, err
	}
	r.audit.Revision = s.Version
	return row{"apiId": id, "revision": a.Revision, "version": s.Version, "online": s.online()}, nil
}

func (r request) endpointSubscriptions() (map[string]int64, error) {
	rows, err := r.db.QueryContext(r.Context(), r.sql("SELECT api_code,revision_no FROM pda.src_opr_pdd_subscription_f WHERE "+scopeSQL+" AND account_id=? AND api_code LIKE ?"), r.args(r.user.ID, endpointPrefix+"%")...)
	if err != nil {
		return nil, unavailable
	}
	defer rows.Close()
	subs := map[string]int64{}
	for rows.Next() {
		var code string
		var version int64
		if rows.Scan(&code, &version) != nil {
			return nil, unavailable
		}
		subs[strings.TrimPrefix(code, endpointPrefix)] = version
	}
	if rows.Err() != nil {
		return nil, unavailable
	}
	return subs, nil
}

func endpoints(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	engine := ""
	if r.warehouse.db != nil {
		engine = "StarRocks"
		if r.warehouse.local {
			engine = "SQLite"
		}
	}
	out := row{"engine": engine, "editable": canEdit(r.user), "items": []row{}}
	if engine == "" {
		return out, nil
	}
	hasKey, err := r.hasCredential(r.Context(), r.user.ID)
	if err != nil {
		return nil, err
	}
	out["hasKey"] = hasKey
	models := map[string]row{}
	for model, table := range r.endpointScope().Models {
		models[model] = row{"name": r.catalog.Models[model].Name, "fields": table.Fields}
	}
	out["models"] = models
	entries, err := r.list(r.Context(), endpointKind, "")
	if err != nil {
		return nil, err
	}
	subs, err := r.endpointSubscriptions()
	if err != nil {
		return nil, err
	}
	items := []row{}
	for _, a := range entries {
		state, err := parseEndpoint(a)
		if err != nil {
			return nil, err
		}
		editable := r.canManage(a)
		if state.Deleted || !editable && !state.online() {
			continue
		}
		if !editable {
			if _, err := r.prepareEndpoint(state.Live, false, false); err != nil {
				if errors.Is(err, unavailable) {
					return nil, err
				}
				continue
			}
		}
		item := row{"apiId": a.Code, "owner": a.Owner, "revision": a.Revision, "version": state.Version, "editable": editable,
			"updated": a.Created, "online": state.online(), "subscribed": state.online() && subs[a.Code] == state.Version}
		if editable && state.Draft != nil {
			item["draft"] = state.Draft.Spec
		}
		if state.Live != nil {
			item["published"] = state.Live.Spec
		}
		items = append(items, item)
	}
	out["items"] = items
	return out, nil
}

func inspectEndpoint(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var spec endpoint.Spec
	if err := r.decode(&spec); err != nil {
		return nil, err
	}
	columns, err := r.prepareEndpoint(&endpointDefinition{Spec: spec}, true, false)
	return row{"fields": columns}, err
}

func saveEndpoint(r request) (any, error) {
	var in struct {
		Spec     endpoint.Spec `json:"spec"`
		Revision int64         `json:"revision"`
		Publish  bool          `json:"publish"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	_, s, err := r.editableEndpoint(in.Spec.ID, in.Revision)
	if err != nil {
		return nil, err
	}
	d := &endpointDefinition{Spec: in.Spec}
	if _, err := r.prepareEndpoint(d, false, in.Publish); err != nil {
		return nil, err
	}
	s.Draft = d
	if in.Publish {
		r.audit.Action = "endpoint.publish"
		s.promote()
	}
	return r.saveEndpointState(in.Spec.ID, in.Revision, s)
}

func (s *endpointState) promote() {
	s.Live, s.Draft, s.Disabled = s.Draft, nil, false
	s.Version++
}

func changeEndpoint(r request) (any, error) {
	var in struct {
		ID       string `json:"apiId"`
		Revision int64  `json:"revision"`
	}
	if err := r.decode(&in); err != nil || in.Revision < 1 {
		return nil, invalid
	}
	_, s, err := r.editableEndpoint(in.ID, in.Revision)
	if err != nil {
		return nil, err
	}
	switch r.audit.Action {
	case "endpoint.publish":
		if s.Draft == nil && s.Disabled {
			s.Draft = s.Live
		}
		if s.Draft == nil {
			return nil, errors.New("请先保存要发布的草稿")
		}
		if _, err := r.prepareEndpoint(s.Draft, false, true); err != nil {
			return nil, err
		}
		s.promote()
	case "endpoint.disable":
		if !s.online() {
			return nil, conflict
		}
		s.Disabled = true
	case "endpoint.delete":
		if s.online() {
			return nil, errors.New("请先下线接口再删除")
		}
		s = endpointState{Deleted: true, Version: s.Version}
	}
	return r.saveEndpointState(in.ID, in.Revision, s)
}

// 自助订阅不新增数据权限。仅当前账号可以订阅，调用时再次核验授权。
func subscribeEndpoint(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	var in struct {
		ID      string `json:"apiId"`
		Version int64  `json:"version"`
		Remove  bool   `json:"remove"`
	}
	if err := r.decode(&in); err != nil || in.Version < 1 {
		return nil, invalid
	}
	r.audit.Target, r.audit.Revision = r.user.ID, in.Version
	_, s, err := r.readEndpoint(in.ID)
	if err != nil {
		return nil, err
	}
	if s.Version != in.Version || !s.online() {
		return nil, conflict
	}
	if in.Remove {
		r.audit.Action = "endpoint.unsubscribe"
	} else if _, err := r.prepareEndpoint(s.Live, false, false); err != nil {
		return nil, err
	}
	if err := r.subscribe(r.Context(), s.subscription(in.ID), r.user.ID, r.user.ID, in.Remove); err != nil {
		return nil, err
	}
	return row{"subscribed": !in.Remove, "version": in.Version}, nil
}
