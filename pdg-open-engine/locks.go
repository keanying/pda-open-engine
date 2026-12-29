/**
 * [INPUT]: 平台身份、编辑器窗口标识、对象令牌和工作区快照。
 * [OUTPUT]: 领取、续期、释放与抢占编辑锁。提交时复核令牌和任务类型。按上游检查运行与调度。
 * [POS]: 开发端写入的统一入口。查看不领取锁。抢占保留旧窗口草稿但废止旧令牌。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
)

const leaseTime = 90 * time.Second

func actor(r *http.Request) common.Principal { return common.Current(r) }
func (s *store) operator(r *http.Request, stage string) bool {
	if stage == s.stages[0] {
		return actor(r).Can("developer")
	}
	return actor(r).Can("publisher")
}
func (s *store) canWrite(r *http.Request, stage string) bool {
	switch r.PathValue("part") {
	case "ops":
		return s.operator(r, stage)
	case "workspace", "queries":
		return stage == s.stages[0] && actor(r).Can("developer")
	}
	return false
}

func decode(w http.ResponseWriter, r *http.Request, out any) bool {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
	d.DisallowUnknownFields()
	if typ != "application/json" || d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "请求格式无效", 400)
		return false
	}
	return true
}

func (s *store) collaborationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /environments", func(w http.ResponseWriter, r *http.Request) {
		common.WriteJSON(w, map[string]any{"stages": s.stages, "runtime": s.runtime, "editor": s.stages[0], "mode": s.runner.mode, "user": actor(r)})
	})
	mux.HandleFunc("GET /workspace/{id}/locks", s.locks)
	mux.HandleFunc("POST /workspace/{id}/locks", s.locks)
}

type lease struct {
	ID              string `json:"id"`
	Owner           string `json:"owner"`
	Name            string `json:"name"`
	Since           int64  `json:"since"`
	Expires         int64  `json:"expires"`
	Token           string `json:"token,omitempty"`
	session, client string
}

type leaseRequest struct {
	Action, Client string
	IDs            []string
	Tokens         map[string]string
	Expected       *lease
}

func readLeases(db reader, space, stage string, now int64) (map[string]lease, error) {
	rows, err := db.Query("SELECT asset,owner,name,session,client,token,since,expires FROM leases WHERE space=? AND stage=? AND expires>?", space, stage, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]lease{}
	for rows.Next() {
		var v lease
		if err := rows.Scan(&v.ID, &v.Owner, &v.Name, &v.session, &v.client, &v.Token, &v.Since, &v.Expires); err != nil {
			return nil, err
		}
		out[v.ID] = v
	}
	return out, rows.Err()
}

func (v lease) heldBy(u common.Principal, token string) bool {
	return u.ID != "" && v.Owner == u.ID && v.session == u.Session && token != "" && v.Token == token
}

// 轮询只取当前工作区标识和版本，避免每个窗口反复加载代码、查询和运维内容。
func (s *store) lockSummary(tx *sql.Tx, stage string) (summary, error) {
	var info summary
	var raw []byte
	err := tx.QueryRow("SELECT summary FROM catalog WHERE stage=? ORDER BY (id=?) DESC,rowid LIMIT 1", stage, s.initial.ID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return workspaceRows(nil)[0].summary, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &info)
	}
	return info, err
}

func (s *store) locks(w http.ResponseWriter, r *http.Request) {
	stage := s.stage(r)
	if stage != s.stages[0] {
		http.Error(w, "上线环境只读", 403)
		return
	}
	user := actor(r)
	write := r.Method == "POST"
	var in leaseRequest
	if write {
		if !user.Can("developer") {
			http.Error(w, "当前账号只读", 403)
			return
		}
		if !decode(w, r, &in) {
			return
		}
		if !slices.Contains([]string{"acquire", "take", "renew", "release"}, in.Action) || len(in.Client) < 8 || len(in.Client) > 96 || len(in.IDs) == 0 || len(in.IDs) > 1000 || in.Action == "take" && len(in.IDs) != 1 {
			http.Error(w, "请选择锁操作及目标", 422)
			return
		}
	}
	tx, err := s.transaction(r.Context(), write)
	if err != nil {
		http.Error(w, "锁存储忙", 503)
		return
	}
	defer tx.Rollback()
	p, err := s.lockSummary(tx, stage)
	if err != nil || p.ID != r.PathValue("id") {
		http.Error(w, "工作区已更换", 409)
		return
	}
	now := time.Now().UnixMilli()
	locks, err := readLeases(tx, p.ID, stage, now)
	if err != nil {
		http.Error(w, "无法读取编辑锁", 500)
		return
	}
	if write {
		if _, err = tx.Exec("DELETE FROM leases WHERE expires<=?", now); err != nil {
			http.Error(w, "锁存储不可写", 503)
			return
		}
		for _, k := range in.IDs {
			if strings.TrimSpace(k) == "" || len(k) > 256 {
				http.Error(w, "对象标识无效", 422)
				return
			}
			prior, exists := locks[k]
			held := prior.heldBy(user, in.Tokens[k]) && prior.client == in.Client
			if in.Action == "take" && (!exists || in.Expected == nil || in.Expected.Owner != prior.Owner || in.Expected.Since != prior.Since) {
				http.Error(w, "占锁人已变化，请重新确认", 409)
				return
			}
			switch in.Action {
			case "release":
				if !held {
					continue
				}
				_, err = tx.Exec("DELETE FROM leases WHERE space=? AND stage=? AND asset=?", p.ID, stage, k)
				delete(locks, k)
			case "renew":
				if !held {
					continue
				}
				prior.Expires = now + leaseTime.Milliseconds()
				_, err = tx.Exec("UPDATE leases SET expires=? WHERE space=? AND stage=? AND asset=?", prior.Expires, p.ID, stage, k)
				locks[k] = prior
			default:
				if exists && !held && in.Action != "take" {
					http.Error(w, fmt.Sprintf("%s 已于 %s 占锁，当前只读", prior.Name, time.UnixMilli(prior.Since).In(s.runner.zone).Format("01-02 15:04:05")), 423)
					return
				}
				if held {
					continue
				}
				v := lease{k, user.ID, user.Name, now, now + leaseTime.Milliseconds(), id(), user.Session, in.Client}
				_, err = tx.Exec("INSERT OR REPLACE INTO leases(space,stage,asset,owner,name,session,client,token,since,expires) VALUES(?,?,?,?,?,?,?,?,?,?)", p.ID, stage, k, user.ID, user.Name, user.Session, in.Client, v.Token, v.Since, v.Expires)
				if err == nil {
					err = audit(tx, user.ID, stage, k, in.Action, prior.Owner)
				}
				locks[k] = v
			}
			if err != nil {
				http.Error(w, "编辑锁写入失败", 503)
				return
			}
		}
		if err = tx.Commit(); err != nil {
			http.Error(w, "锁事务未提交", 503)
			return
		}
	}
	for k, v := range locks {
		if !write || v.session != user.Session || v.Owner != user.ID || v.client != in.Client || !slices.Contains(in.IDs, k) || in.Action == "release" || in.Action == "renew" && !v.heldBy(user, in.Tokens[k]) {
			v.Token = ""
			locks[k] = v
		}
	}
	common.WriteJSON(w, map[string]any{"locks": locks, "revision": p.Revision, "now": now})
}

func sameJSON(a, b json.RawMessage) bool {
	if bytes.Equal(a, b) {
		return true
	}
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	unpack := func(p []byte) any {
		var v any
		d := json.NewDecoder(bytes.NewReader(p))
		d.UseNumber()
		_ = d.Decode(&v)
		return v
	}
	return reflect.DeepEqual(unpack(a), unpack(b))
}

func index(rows []json.RawMessage) map[string]json.RawMessage {
	m := map[string]json.RawMessage{}
	for _, raw := range rows {
		m[describe(raw).ID] = raw
	}
	return m
}
func assets(data []byte) map[string]json.RawMessage {
	var d document
	_ = json.Unmarshal(data, &d)
	return index(append(d.Tasks, d.Flows...))
}

func guardChanges(tx *sql.Tx, p project, in request, u common.Principal, stage string, require bool) error {
	before, after := assets(p.Workspace), assets(in.Data)
	var locks map[string]lease
	if require {
		var err error
		locks, err = readLeases(tx, p.ID, stage, time.Now().UnixMilli())
		if err != nil {
			return errors.New("无法核对编辑锁")
		}
	}
	for k, old := range before {
		if next, ok := after[k]; ok {
			a, b := describe(old), describe(next)
			if a.Type != b.Type || a.Mode != b.Mode || a.Engine != b.Engine {
				return fmt.Errorf("「%s」创建后不能修改任务类型或引擎，请重新创建", a.Name)
			}
		} else {
			if require {
				v, err := readStream(tx, stage, k)
				if err != nil {
					return errors.New("无法核对云作业状态")
				}
				if v.State != "" && !slices.Contains([]string{"stopped", "new", "draft", "failed"}, v.State) {
					return fmt.Errorf("请先停止「%s」的 Oceanus 作业并确认已停止", describe(old).Name)
				}
			}
			after[k] = nil
		}
	}
	for k, raw := range after {
		if !require || sameJSON(before[k], raw) {
			continue
		}
		// 从其他环境上线的本地 JAR 可继续使用。新地址只能指向本工作区的上传目录。
		if next := localJar(raw); next != "" && next != localJar(before[k]) && !strings.HasPrefix(next, "project://"+p.ID+"/") {
			return errors.New("请上传本工作区的 JAR 程序包")
		}
		if !locks[k].heldBy(u, in.Locks[k]) {
			name := describe(raw).Name
			if name == "" {
				name = describe(before[k]).Name
			}
			return fmt.Errorf("「%s」没有有效编辑锁，修改未写入，请检查占锁人", name)
		}
	}
	return nil
}

// 手工运行会读取提交版本或本机草稿。周期运行不使用浏览器草稿。
func (s *store) allowRun(r *http.Request, p project, in runRequest) error {
	data := p.Workspace
	if in.hasDraft() {
		data = in.Draft
	}
	return s.checkTargets(s.db, r, p.ID, data, []string{in.Target})
}

// 调度变更同时检查原目标和新目标。未改变的计划不阻塞其他人保存基线。
func (s *store) guardSchedules(tx *sql.Tx, r *http.Request, p project, next []byte) error {
	if s.stage(r) != s.stages[0] {
		return nil
	}
	var before, after struct{ Schedules []json.RawMessage }
	if json.Unmarshal(p.Ops, &before) != nil || json.Unmarshal(next, &after) != nil {
		return errors.New("无法核对调度目标")
	}
	var targets []string
	appendTarget := func(raw json.RawMessage) {
		var v struct{ Target string }
		if json.Unmarshal(raw, &v) == nil && v.Target != "" {
			targets = append(targets, v.Target)
		}
	}
	old := index(before.Schedules)
	for _, row := range after.Schedules {
		k := describe(row).ID
		if !sameJSON(old[k], row) {
			appendTarget(old[k])
			appendTarget(row)
		}
		delete(old, k)
	}
	for _, row := range old {
		appendTarget(row)
	}
	return s.checkTargets(tx, r, p.ID, p.Workspace, targets)
}

func (s *store) checkTargets(db reader, r *http.Request, space string, data []byte, targets []string) error {
	if len(targets) == 0 || s.stage(r) != s.stages[0] {
		return nil
	}
	locks, err := readLeases(db, space, s.stage(r), time.Now().UnixMilli())
	if err != nil {
		return errors.New("无法核对目标的编辑锁")
	}
	if len(locks) == 0 {
		return nil
	}
	user := actor(r)
	items := assets(data)
	seen := map[string]bool{}
	var check func(string) error
	check = func(k string) error {
		if seen[k] {
			return nil
		}
		seen[k] = true
		if v, ok := locks[k]; ok && (v.session != user.Session || v.Owner != user.ID) {
			return fmt.Errorf("%s 正在编辑，当前只读", v.Name)
		}
		var f graph
		if json.Unmarshal(items[k], &f) != nil {
			return nil
		}
		for _, n := range f.Nodes {
			if err := check(n.TaskID); err != nil {
				return err
			}
		}
		for _, dep := range f.DependsOn {
			if err := check(dep); err != nil {
				return err
			}
		}
		return nil
	}
	for _, k := range targets {
		if err := check(k); err != nil {
			return err
		}
	}
	return nil
}
