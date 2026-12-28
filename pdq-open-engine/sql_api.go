/**
 * [INPUT]: PDQ 子路由、SQL 词表、格式化器和 common.WriteJSON。
 * [OUTPUT]: GET /sql/catalog 返回编辑词表。POST /sql/format 返回排版结果。
 * [POS]: 编辑辅助接口只处理文本，不执行或记录 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	common "github.com/keanying/pda-open-engine/common-open-engine"
)

func registerSQL(mux *http.ServeMux, _ *common.Clients) {
	mux.HandleFunc("GET /sql/catalog", func(w http.ResponseWriter, r *http.Request) {
		common.WriteJSON(w, sqlCatalog)
	})
	mux.HandleFunc("POST /sql/format", formatQuery)
}

func formatQuery(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var request struct {
		SQL string `json:"sql"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			http.Error(w, "格式化请求不能超过 1 MiB", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "读取 SQL 失败", http.StatusBadRequest)
		}
		return
	}
	if json.Unmarshal(body, &request) != nil || strings.TrimSpace(request.SQL) == "" {
		http.Error(w, "请提供非空 SQL", http.StatusBadRequest)
		return
	}
	result, err := formatSQL(request.SQL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	common.WriteJSON(w, map[string]string{"sql": result})
}
