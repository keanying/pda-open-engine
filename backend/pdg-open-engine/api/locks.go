/**
 * [INPUT]: storage.Tx 提供业务库事务。repository 的事务和租约读写。平台编辑权限、环境运维授权、编辑器窗口标识、对象令牌和工作区快照。
 * [OUTPUT]: 按环境返回执行模式与时区。上线锁拒绝领锁、续期、释放和抢占。普通租约只保护任务。工作流按版本共享。提交时复核任务令牌，阻止任务与工作流互换标识。检查运行与调度与基线所涉及的子工作流、任务和上游。
 * [POS]: 开发端写入的统一入口。查看不领取锁。抢占保留旧窗口草稿但废止旧令牌。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

const leaseTime = 90 * time.Second

func actor(r *http.Request) auth.Principal { return auth.Current(r) }
func (s *Workspace) operator(r *http.Request, stage string) bool {
	if stage == s.Stages[0] {
		return actor(r).Can("developer")
	}
	return actor(r).CanOperate(stage)
}
func (s *Workspace) canWrite(r *http.Request, stage string) bool {
	switch r.PathValue("part") {
	case "ops":
		return s.operator(r, stage)
	case "workspace", "queries":
		return stage == s.Stages[0] && actor(r).Can("developer")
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

func (s *Workspace) collaborationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /environments", func(w http.ResponseWriter, r *http.Request) {
		runner, err := s.runner.ForStage(s.stage(r))
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		common.WriteJSON(w, map[string]any{"environment": s.stage(r), "stages": s.Stages, "runtime": s.Runtime, "editor": s.Stages[0], "mode": runner.Mode, "timezone": runner.Zone.String(), "scheduler": runner.Scheduled, "user": actor(r)})
	})
	mux.HandleFunc("GET /workspace/{id}/locks", s.locks)
	mux.HandleFunc("POST /workspace/{id}/locks", s.locks)
}

type leaseRequest struct {
	Action, Client string
	IDs            []string
	Tokens         map[string]string
	Expected       *domain.Lease
}

func releaseLocked(v domain.Lease) error {
	return fmt.Errorf("上线锁定中（单号 %.10s），上线成功、审批驳回或提交人撤回后才能编辑", v.ReleaseID)
}

func (s *Workspace) locks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	stage := s.stage(r)
	if stage != s.Stages[0] {
		http.Error(w, "上线环境只读", 403)
		return
	}
	runner, err := s.runner.ForStage(stage)
	if err != nil {
		http.Error(w, err.Error(), 404)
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
	tx, err := s.Transaction(r.Context(), write)
	if err != nil {
		http.Error(w, "锁存储忙", 503)
		return
	}
	defer tx.Rollback()
	p, err := s.ActiveSummary(tx, stage)
	if err != nil || p.ID != r.PathValue("id") {
		http.Error(w, "工作区已更换", 409)
		return
	}
	now := time.Now().UnixMilli()
	locks, err := repository.ReadLeases(tx, p.ID, stage, now)
	if err != nil {
		http.Error(w, "无法读取编辑锁", 500)
		return
	}
	if write {
		if err = repository.ExpireLeases(tx, stage, now); err != nil {
			http.Error(w, "锁存储不可写", 503)
			return
		}
		var workflows map[string]bool
		if in.Action == "acquire" || in.Action == "take" {
			workflows, err = repository.WorkflowIDs(tx, p.ID, stage, in.IDs)
			if err != nil {
				http.Error(w, "无法核对工作流", 503)
				return
			}
		}
		for _, k := range in.IDs {
			if strings.TrimSpace(k) == "" || len(k) > 256 {
				http.Error(w, "对象标识无效", 422)
				return
			}
			prior, exists := locks[k]
			if prior.ReleaseID != "" {
				http.Error(w, releaseLocked(prior).Error(), http.StatusLocked)
				return
			}
			// 兼容旧窗口传入的混合批次。上线锁优先，工作流不发编辑令牌。
			if workflows[k] {
				continue
			}
			held := prior.HeldBy(user.ID, user.Session, in.Tokens[k]) && prior.Client == in.Client
			if in.Action == "take" && (!exists || in.Expected == nil || in.Expected.Owner != prior.Owner || in.Expected.Since != prior.Since) {
				http.Error(w, "占锁人已变化，请重新确认", 409)
				return
			}
			switch in.Action {
			case "release":
				if !held {
					continue
				}
				err = repository.ReleaseLease(tx, p.ID, stage, k)
				delete(locks, k)
			case "renew":
				if !held {
					continue
				}
				prior.Expires = now + leaseTime.Milliseconds()
				err = repository.RenewLease(tx, p.ID, stage, prior)
				locks[k] = prior
			default:
				if exists && !held && in.Action != "take" {
					http.Error(w, fmt.Sprintf("%s 已于 %s 占锁，当前只读", prior.Name, time.UnixMilli(prior.Since).In(runner.Zone).Format("01-02 15:04:05")), 423)
					return
				}
				if held {
					continue
				}
				v := domain.Lease{ID: k, Owner: user.ID, Name: user.Name, Since: now, Expires: now + leaseTime.Milliseconds(), Token: domain.NewID(), Session: user.Session, Client: in.Client}
				err = repository.SaveLease(tx, p.ID, stage, v)
				if err == nil {
					err = repository.Audit(tx, user.ID, stage, k, in.Action, prior.Owner)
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
		if !write || v.Session != user.Session || v.Owner != user.ID || v.Client != in.Client || !slices.Contains(in.IDs, k) || in.Action == "release" || in.Action == "renew" && !v.HeldBy(user.ID, user.Session, in.Tokens[k]) {
			v.Token = ""
			locks[k] = v
		}
	}
	common.WriteJSON(w, map[string]any{"locks": locks, "revision": p.Revision, "now": now})
}

func guardChanges(tx *storage.Tx, p domain.Project, in request, u auth.Principal, stage string, require bool) error {
	var original, nextDoc domain.Document
	if json.Unmarshal(p.Workspace, &original) != nil || json.Unmarshal(in.Data, &nextDoc) != nil {
		return errors.New("无法核对工作区文件")
	}
	before, after := domain.Index(original.Tasks), domain.Index(nextDoc.Tasks)
	oldFlows, newFlows := domain.Index(original.Flows), domain.Index(nextDoc.Flows)
	maps.Copy(before, oldFlows)
	maps.Copy(after, newFlows)
	var locks map[string]domain.Lease
	if require {
		var err error
		locks, err = repository.ReadLeases(tx, p.ID, stage, time.Now().UnixMilli())
		if err != nil {
			return errors.New("无法核对编辑锁")
		}
	}
	for k, old := range before {
		if next, ok := after[k]; ok {
			a, b := domain.Describe(old), domain.Describe(next)
			if a.Type != b.Type || (oldFlows[k] != nil) != (newFlows[k] != nil) {
				return fmt.Errorf("「%s」不能在任务与工作流之间转换", a.Name)
			}
		} else {
			if require {
				v, err := repository.ReadStream(tx, stage, k)
				if err != nil {
					return errors.New("无法核对云作业状态")
				}
				if v.State != "" && !slices.Contains([]string{"stopped", "new", "draft", "failed"}, v.State) {
					return fmt.Errorf("请先停止「%s」的 Oceanus 作业并确认已停止", domain.Describe(old).Name)
				}
			}
			after[k] = nil
		}
	}
	for k, raw := range after {
		if !require || domain.SameJSON(before[k], raw) {
			continue
		}
		if v := locks[k]; v.ReleaseID != "" {
			return releaseLocked(v)
		}
		// 按所在集合判断工作流，不能靠任务自己声明的字段跳过令牌校验。
		if oldFlows[k] != nil || newFlows[k] != nil {
			continue
		}
		// 从其他环境上线的本地 JAR 可继续使用。新地址只能指向本工作区的上传目录。
		if next := localJar(raw); next != "" && next != localJar(before[k]) && !strings.HasPrefix(next, "project://"+p.ID+"/") {
			return errors.New("请上传本工作区的 JAR 程序包")
		}
		if !locks[k].HeldBy(u.ID, u.Session, in.Locks[k]) {
			name := domain.Describe(raw).Name
			if name == "" {
				name = domain.Describe(before[k]).Name
			}
			return fmt.Errorf("「%s」没有有效编辑锁，修改未写入，请检查占锁人", name)
		}
	}
	return nil
}

// 手工运行会读取提交版本或本机草稿。周期运行不使用浏览器草稿。
func (s *Workspace) allowRun(r *http.Request, p domain.Project, in scheduler.Request) error {
	data := p.Workspace
	if in.HasDraft() {
		data = in.Draft
	}
	return s.checkTargets(s.DB, r, p.ID, data, []string{in.Target})
}

// 开发环境还要检查普通任务锁。受控环境可能正向生产提单，不能修改在途规则。
func (s *Workspace) guardOperations(tx *storage.Tx, r *http.Request, p domain.Project, next []byte) error {
	targets, err := release.ChangedTargets(p.Ops, next)
	if err != nil || len(targets) == 0 {
		return err
	}
	stage := s.stage(r)
	if stage == s.Stages[0] {
		return s.checkTargets(tx, r, p.ID, p.Workspace, targets)
	}
	locks, err := repository.ReleaseLocks(tx, p.ID, stage)
	if err != nil {
		return errors.New("无法核对上线锁")
	}
	for _, id := range targets {
		if v := locks[id]; v.ReleaseID != "" {
			return releaseLocked(v)
		}
	}
	return nil
}

func (s *Workspace) checkTargets(db repository.Reader, r *http.Request, space string, data []byte, targets []string) error {
	if len(targets) == 0 || s.stage(r) != s.Stages[0] {
		return nil
	}
	locks, err := repository.ReadLeases(db, space, s.stage(r), time.Now().UnixMilli())
	if err != nil {
		return errors.New("无法核对目标的编辑锁")
	}
	if len(locks) == 0 {
		return nil
	}
	user := actor(r)
	items := domain.Assets(data)
	seen := map[string]bool{}
	var check func(string) error
	check = func(k string) error {
		if seen[k] {
			return nil
		}
		seen[k] = true
		if v := locks[k]; v.ReleaseID != "" {
			return releaseLocked(v)
		}
		if v, ok := locks[k]; ok && (v.Session != user.Session || v.Owner != user.ID) {
			return fmt.Errorf("%s 正在编辑，当前只读", v.Name)
		}
		var f domain.Graph
		if json.Unmarshal(items[k], &f) != nil {
			return nil
		}
		for _, n := range f.Nodes {
			if err := check(n.ID()); err != nil {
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
