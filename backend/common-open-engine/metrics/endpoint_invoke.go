/**
 * [INPUT]: 登录会话的调试参数或通过 xpftkey 鉴权的版本路径。
 * [OUTPUT]: 调试读取指定修订，正式调用核对方法、路径、API ID 和版本订阅。
 * [POS]: 两条链路共用参数校验和执行计划，审计区分调试与实际调用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime"
	"net/url"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

func debugEndpoint(r request) (any, error) {
	var in struct {
		ID        string          `json:"apiId"`
		Revision  int64           `json:"revision"`
		Published bool            `json:"published"`
		Args      json.RawMessage `json:"args"`
	}
	if err := r.decode(&in); err != nil || in.Revision < 1 {
		return nil, invalid
	}
	a, state, err := r.editableEndpoint(in.ID, in.Revision)
	if err != nil {
		return nil, err
	}
	r.audit.Subject, r.audit.Revision = a.Code, a.Revision
	definition := state.Draft
	if definition == nil || in.Published {
		definition = state.Live
	}
	if definition == nil {
		return nil, conflict
	}
	args, err := endpoint.ReadObject(bytes.NewReader(in.Args))
	if err != nil {
		return envelope(4002, err.Error()), nil
	}
	return r.runEndpoint(*definition, args), nil
}

func parseEndpointArgs(r request) (endpoint.Args, error) {
	if r.Method == "GET" {
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(r.URL.RawQuery) > 65536 || r.ContentLength != 0 {
			return nil, invalid
		}
		args := endpoint.Args{}
		for k, vs := range values {
			if len(vs) != 1 {
				return nil, errors.New("同名参数只能传一次")
			}
			args[k] = vs[0]
		}
		return args, nil
	}
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" || r.URL.RawQuery != "" {
		return nil, errors.New("POST 请用 application/json 在请求体中传参")
	}
	return endpoint.ReadObject(r.Body)
}

func invokeEndpoint(r request) (any, error) {
	if auth.Current(r.Request).Session != "application" || !r.user.HasFeature("query") {
		return errResponse(denied), nil
	}
	if r.Method != "GET" && r.Method != "POST" {
		return envelope(4005, "调用方式与发布版本不一致"), nil
	}
	args, err := parseEndpointArgs(r)
	if err != nil {
		return envelope(4002, err.Error()), nil
	}
	if args["apiId"] == nil || args["apiId"] == "" {
		return envelope(4001, "请提供 apiId"), nil
	}
	id, ok := args["apiId"].(string)
	if !ok {
		return envelope(4002, "apiId 应为 string"), nil
	}
	_, state, err := r.readEndpoint(id)
	if errors.Is(err, unavailable) {
		return endpointFailure(err), nil
	}
	if err != nil || !state.online() || state.Live.Spec.Path != "/"+r.PathValue("path") {
		return envelope(4041, "API 不存在或未上线"), nil
	}
	r.audit.Revision = state.Version
	if r.Method != state.Live.Spec.Method {
		return envelope(4005, "调用方式与发布版本不一致"), nil
	}
	if err := r.subscribed(r.Context(), state.subscription(id), r.user.ID); err != nil {
		return endpointFailure(err), nil
	}
	out := r.runEndpoint(*state.Live, args)
	out["version"] = state.Version
	return out, nil
}
