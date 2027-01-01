/**
 * [INPUT]: PDQ 在当前会话中已核验的结果列与数据。请求仅能选择列序号、格式与用途。
 * [OUTPUT]: 生成最长七日且不超过临时授权到期时间的导出申请。只保存确认的投影。
 * [POS]: 连接 PDQ 查询缓存和 PDS 申请。审批人仅能看到列名与行数。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"
)

type approvalKey struct{}

func QueueExport(w http.ResponseWriter, r *http.Request, id string, columns []string, rows [][]any) {
	s, _ := r.Context().Value(approvalKey{}).(*Identity)
	u := Current(r)
	if s == nil || !u.HasModule("PDQ") || !u.HasFeature("query") || u.Data == nil || !u.Data.Export {
		http.Error(w, "未获导出权限", 403)
		return
	}
	var in struct {
		Columns []int  `json:"columns"`
		Reason  string `json:"reason"`
		Format  string `json:"format"`
	}
	if !readAccountRequest(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Reason == "" || utf8.RuneCountInString(in.Reason) > 500 || in.Format != "CSV" && in.Format != "Excel" || len(in.Columns) == 0 || len(in.Columns) > len(columns) || len(rows) == 0 {
		http.Error(w, "请选择结果字段、输出格式并填写用途，最多 500 字", 422)
		return
	}
	selected := make([]string, len(in.Columns))
	seen := make(map[int]bool)
	for i, c := range in.Columns {
		if c < 0 || c >= len(columns) || seen[c] {
			http.Error(w, "列序号越界或重复", 422)
			return
		}
		seen[c] = true
		selected[i] = columns[c]
	}
	output := make([][]any, len(rows))
	for i, row := range rows {
		if len(row) != len(columns) {
			http.Error(w, "查询结果列不一致", 409)
			return
		}
		output[i] = make([]any, len(in.Columns))
		for j, c := range in.Columns {
			output[i][j] = row[c]
		}
	}
	file, err := json.Marshal(struct {
		Columns []string `json:"columns"`
		Rows    [][]any  `json:"rows"`
	}{selected, output})
	if err != nil || len(file) > 3<<20 {
		http.Error(w, "结果过大，请减少导出列或查询行数", 422)
		return
	}
	s.queue(w, r, u.Account, application{RequestInput: RequestInput{Kind: "export", Asset: id, Fields: selected, Reason: in.Reason, Days: 7}, Format: in.Format, Total: len(rows), SnapshotScope: u.Scope}, file)
}
