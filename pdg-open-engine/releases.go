/**
 * [INPUT]: 平台身份、相邻环境、开发版本、元数据事务和打包清单。
 * [OUTPUT]: 提供预检、提交、审批、驳回、撤回与发布。记录每一步的账号、时间和操作环境。
 * [POS]: 只在目标环境发布已通过的快照。目标版本变化或本地程序包缺失时阻止上线。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
)

type event struct {
	Action  string `json:"action"`
	Stage   string `json:"stage"`
	User    string `json:"user"`
	Name    string `json:"name"`
	Time    int64  `json:"time"`
	Comment string `json:"comment"`
}

type ticket struct {
	selection
	ID        string  `json:"id"`
	Applicant string  `json:"applicant"`
	Name      string  `json:"name"`
	Created   int64   `json:"created"`
	Status    string  `json:"status"`
	Changed   int     `json:"changed"`
	Events    []event `json:"events"`
}

func (s *store) releaseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /releases", s.listTickets)
	mux.HandleFunc("GET /releases/{ticket}", s.getTicket)
	mux.HandleFunc("POST /releases/preview", s.submit)
	mux.HandleFunc("POST /releases", s.submit)
	mux.HandleFunc("POST /releases/{ticket}/{action}", s.review)
}

func (s *store) adjacent(source, target string) bool {
	at := slices.Index(s.stages, source)
	return at >= 0 && at+1 < len(s.stages) && s.stages[at+1] == target
}

func (s *store) listTickets(w http.ResponseWriter, r *http.Request) {
	stage := s.stage(r)
	if !slices.Contains(s.stages, stage) {
		http.Error(w, "环境未启用", 404)
		return
	}
	rows, err := s.db.QueryContext(r.Context(), "SELECT record FROM tickets WHERE source=? OR target=? ORDER BY created DESC", stage, stage)
	if err != nil {
		http.Error(w, "读取上线单失败", 503)
		return
	}
	defer rows.Close()
	list := []json.RawMessage{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			http.Error(w, "读取上线单失败", 500)
			return
		}
		list = append(list, raw)
	}
	if rows.Err() != nil {
		http.Error(w, "上线单列表不完整", 500)
		return
	}
	common.WriteJSON(w, list)
}

func record(tx *sql.Tx, key string) (ticket, bundle, error) {
	var t ticket
	var b bundle
	var raw, frozen []byte
	err := tx.QueryRow("SELECT record,bundle FROM tickets WHERE id=?", key).Scan(&raw, &frozen)
	if err == nil {
		err = json.Unmarshal(raw, &t)
	}
	if err == nil {
		err = json.Unmarshal(frozen, &b)
	}
	return t, b, err
}

func (s *store) ticket(w http.ResponseWriter, r *http.Request, tx *sql.Tx) (ticket, bundle, bool) {
	t, b, err := record(tx, r.PathValue("ticket"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "上线单不存在", 404)
		} else {
			http.Error(w, "上线单读取失败", 500)
		}
		return t, b, false
	}
	stage := s.stage(r)
	if !slices.Contains(s.stages, stage) || stage != t.Source && stage != t.Target {
		http.Error(w, "请在上线单的源或目标环境查看", 403)
		return t, b, false
	}
	return t, b, true
}

func (s *store) getTicket(w http.ResponseWriter, r *http.Request) {
	tx, err := s.transaction(r.Context(), false)
	if err != nil {
		http.Error(w, "上线单存储忙", 503)
		return
	}
	defer tx.Rollback()
	t, b, ok := s.ticket(w, r, tx)
	if ok {
		common.WriteJSON(w, map[string]any{"ticket": t, "manifest": b.Manifest})
	}
}

func (t *ticket) note(action, stage, comment string, u common.Principal) {
	t.Events = append(t.Events, event{action, stage, u.ID, u.Name, time.Now().UnixMilli(), comment})
}

func (s *store) submit(w http.ResponseWriter, r *http.Request) {
	var in selection
	if !decode(w, r, &in) {
		return
	}
	u := actor(r)
	if !u.Can("developer") || in.Source != s.stage(r) || !s.adjacent(in.Source, in.Target) {
		http.Error(w, "请在源环境向下一启用环境提交上线单", 403)
		return
	}
	preview := strings.HasSuffix(r.URL.Path, "/preview")
	in.Reason = strings.TrimSpace(in.Reason)
	if !preview && (in.Reason == "" || len([]rune(in.Reason)) > 500) {
		http.Error(w, "请填写 1 至 500 字的变更说明", 422)
		return
	}
	tx, err := s.transaction(r.Context(), !preview)
	if err != nil {
		http.Error(w, "上线单存储忙", 503)
		return
	}
	defer tx.Rollback()
	src, err := head(tx, in.Source)
	if err != nil {
		http.Error(w, "源环境读取失败", 503)
		return
	}
	dst, err := head(tx, in.Target)
	if err != nil {
		http.Error(w, "目标环境读取失败", 503)
		return
	}
	if in.Revision != src.Revision || !preview && (in.TargetRevision == nil || *in.TargetRevision != dst.Revision) {
		http.Error(w, "源或目标版本变化，请刷新并再次预检", 409)
		return
	}
	b, err := pack(src, dst, in)
	if err == nil {
		err = s.checkJars(b.Manifest, false)
	}
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	if preview {
		common.WriteJSON(w, b.Manifest)
		return
	}
	if b.Manifest.Changed == 0 {
		http.Error(w, "与目标环境无差异，无需上线", 422)
		return
	}
	locks, err := readLeases(tx, src.ID, in.Source, time.Now().UnixMilli())
	if err != nil {
		http.Error(w, "读取编辑锁失败", 503)
		return
	}
	for _, c := range b.Manifest.Items {
		v, locked := locks[c.ID]
		if locked && c.Status != "retained" && (v.Owner != u.ID || v.session != u.Session) {
			http.Error(w, v.Name+" 正在编辑「"+c.Name+"」，请确认提交版本后再上线", 423)
			return
		}
	}
	t := ticket{selection: in, ID: id(), Applicant: u.ID, Name: u.Name, Created: time.Now().UnixMilli(), Status: "pending", Changed: b.Manifest.Changed}
	t.note("submit", in.Source, in.Reason, u)
	raw, err := json.Marshal(t)
	if err != nil {
		http.Error(w, "生成上线单失败", 500)
		return
	}
	frozen, err := json.Marshal(b)
	if err == nil {
		_, err = tx.Exec("INSERT INTO tickets VALUES(?,?,?,?,?,?,?)", t.ID, t.Source, t.Target, t.Created, t.Status, raw, frozen)
	}
	finishTicket(w, tx, t, err)
}

func finishTicket(w http.ResponseWriter, tx *sql.Tx, t ticket, err error) {
	last := t.Events[len(t.Events)-1]
	if err == nil {
		err = audit(tx, last.User, last.Stage, t.ID, last.Action, t.Status)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		log.Printf("PDG 上线事务失败 单号=%s 操作=%s 原因=%v", t.ID, last.Action, err)
		http.Error(w, "上线事务失败，未变更目标版本", 503)
		return
	}
	log.Printf("PDG 上线单=%s 操作=%s 环境=%s 账号=%q 状态=%s", t.ID, last.Action, last.Stage, last.User, t.Status)
	common.WriteJSON(w, t)
}

func (s *store) review(w http.ResponseWriter, r *http.Request) {
	var in struct{ Comment string }
	if !decode(w, r, &in) {
		return
	}
	action, stage, u := r.PathValue("action"), s.stage(r), actor(r)
	in.Comment = strings.TrimSpace(in.Comment)
	if len([]rune(in.Comment)) > 500 || action == "reject" && in.Comment == "" {
		http.Error(w, "驳回请填写原因，意见最多 500 字", 422)
		return
	}
	tx, err := s.transaction(r.Context(), true)
	if err != nil {
		http.Error(w, "上线单存储忙", 503)
		return
	}
	defer tx.Rollback()
	t, b, ok := s.ticket(w, r, tx)
	if !ok {
		return
	}
	if !s.adjacent(t.Source, t.Target) && action != "withdraw" {
		http.Error(w, "已调整环境顺序，请撤回后重新提交", 409)
		return
	}
	switch action {
	case "withdraw":
		if stage != t.Source || u.ID != t.Applicant {
			http.Error(w, "仅提交人能在源环境撤回", 403)
			return
		}
		if t.Status != "pending" && t.Status != "approved" {
			http.Error(w, "该单已结束", 409)
			return
		}
		t.Status = "withdrawn"
	case "approve", "reject":
		if stage != t.Target || !u.Can("reviewer") || u.ID == t.Applicant {
			http.Error(w, "请由其他审批人在目标环境审核", 403)
			return
		}
		if t.Status != "pending" {
			http.Error(w, "该单已处理", 409)
			return
		}
		t.Status = "approved"
		if action == "reject" {
			t.Status = "rejected"
		}
	case "deploy":
		if stage != t.Target || !u.Can("publisher") || u.ID == t.Applicant {
			http.Error(w, "请由其他发布人在目标环境上线", 403)
			return
		}
		if t.Status != "approved" {
			http.Error(w, "仅审批通过的上线单可发布一次", 409)
			return
		}
		if u.ID == t.Events[len(t.Events)-1].User {
			http.Error(w, "审批和发布需由不同账号执行", 403)
			return
		}
		t.Status = "deployed"
	default:
		http.NotFound(w, r)
		return
	}
	if action == "deploy" || action == "approve" {
		dst, err := head(tx, t.Target)
		if err != nil {
			http.Error(w, "目标环境读取失败", 503)
			return
		}
		if t.TargetRevision == nil || dst.Revision != *t.TargetRevision || dst.Revision != b.Manifest.TargetRevision {
			http.Error(w, "目标版本已变更，请撤回后重新预检", 409)
			return
		}
		counts, err := validate(b.Workspace)
		if err == nil {
			err = s.checkJars(b.Manifest, true)
		}
		if err == nil {
			err = validateOperations(dst.Ops, b.Workspace)
		}
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		if action == "deploy" {
			dst.Workspace = b.Workspace
			dst.Revision++
			dst.TaskCount, dst.FlowCount = counts[0], counts[1]
			dst.UpdatedAt = time.Now().Format(time.RFC3339)
			if err := saveProject(tx, t.Target, dst, u.ID, true); err != nil {
				finishTicket(w, tx, t, err)
				return
			}
		}
	}
	t.note(action, stage, in.Comment, u)
	raw, err := json.Marshal(t)
	if err == nil {
		_, err = tx.Exec("UPDATE tickets SET record=?,status=? WHERE id=?", raw, t.Status, t.ID)
	}
	finishTicket(w, tx, t, err)
}
