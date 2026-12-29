/**
 * [INPUT]: 服务配置提供存储目录。首次从本地案例或内嵌零售样例建库。
 * [OUTPUT]: 注册工作区、运行、运维、查询、元数据和程序包接口。事务内检查身份、版本、锁和环境。
 * [POS]: PDA 主服务与独立 PDG 进程共用。显式启用 DLC 时才发送已提交的 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
	"github.com/keanying/pda-open-engine/pda-open-engine-app/server"
)

//go:embed sample/demo.json
var example []byte

type store struct {
	runner               *runner
	db                   *sql.DB
	stages               []string
	runtime              string
	dir                  string
	initial              project
	metadata, compressed []byte
}

func Service() server.Service {
	s := &store{}
	return server.Service{ID: "pdg", Name: "数据开发", Configure: s.configure, OpenStorage: s.open, Register: s.register, Start: s.start, Wait: s.wait}
}

func (s *store) open(dir string) (failure error) {
	defer func() {
		if failure != nil && s.db != nil {
			s.db.Close()
		}
	}()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	s.dir = dir
	data, err := s.connectCatalog(dir)
	if err != nil {
		return err
	}
	var seed struct {
		Project  project
		Metadata json.RawMessage
	}
	if json.Unmarshal(data, &seed) != nil || len(seed.Metadata) == 0 || seed.Project.ID == "" || !filepath.IsLocal(seed.Project.ID) || strings.ContainsAny(seed.Project.ID, "/\\") {
		return errors.New("无法识别开发案例")
	}
	counts, err := validate(seed.Project.Workspace)
	if err != nil {
		return err
	}
	if err = validateOperations(seed.Project.Ops, seed.Project.Workspace); err != nil {
		return err
	}
	seed.Project.HasMetadata = true
	seed.Project.TaskCount = counts[0]
	seed.Project.FlowCount = counts[1]
	s.initial, s.metadata = seed.Project, seed.Metadata
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	if _, err = writer.Write(s.metadata); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	s.compressed = buffer.Bytes()
	return s.openCatalog(data)
}

func (s *store) register(mux *http.ServeMux, _ *common.Clients) {
	if s.runner != nil {
		mux = s.runner.cloud.Routes(mux)
		s.runner.register(mux)
		s.collaborationRoutes(mux)
		s.releaseRoutes(mux)
		s.streamRoutes(mux)
	}
	mux.HandleFunc("GET /metadata", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(s.compressed)
			return
		}
		w.Write(s.metadata)
	})
	mux.HandleFunc("GET /workspace", s.projects)
	mux.HandleFunc("PUT /workspace/{id}/{part}", s.projects)
	mux.HandleFunc("POST /workspace/{id}/jars", s.upload)
	mux.HandleFunc("GET /workspace/{id}/jars/{file}", s.download)
	// 在线服务仅暴露单工作区接口，旧链接不能绕过环境和锁校验。
	if s.runner != nil {
		return
	}
	for _, route := range []string{"GET /projects", "POST /projects", "GET /projects/{id}", "PATCH /projects/{id}", "DELETE /projects/{id}", "PUT /projects/{id}/{part}"} {
		mux.HandleFunc(route, s.projects)
	}
	mux.HandleFunc("POST /projects/{id}/jars", s.upload)
	mux.HandleFunc("GET /projects/{id}/jars/{file}", s.download)
}

type summary struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Owner         string `json:"owner"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	Revision      int    `json:"revision"`
	OpsRevision   int    `json:"opsRevision"`
	QueryRevision int    `json:"queryRevision"`
	TaskCount     int    `json:"taskCount"`
	FlowCount     int    `json:"flowCount"`
	HasMetadata   bool   `json:"hasMetadata"`
}
type project struct {
	summary
	Workspace json.RawMessage `json:"workspace"`
	Ops       json.RawMessage `json:"ops"`
	Queries   json.RawMessage `json:"queries"`
}
type request struct {
	Name, Description, Owner string
	Revision                 int
	Data                     json.RawMessage
	Locks                    map[string]string
}

func id() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// 旧版清空过列表时提供空目录。首次提交前不写盘，也不恢复已删案例。
func workspaceRows(rows []project) []project {
	if len(rows) != 0 {
		return rows
	}
	return []project{{
		summary:   summary{ID: "default", Name: "数据开发"},
		Workspace: emptyWorkspace("根目录"),
		Ops:       json.RawMessage(`{"schedules":[],"instances":[],"baselines":[]}`),
		Queries:   json.RawMessage(`{}`),
	}}
}

func activeWorkspace(rows []project) project {
	for _, row := range rows {
		if row.HasMetadata {
			return row
		}
	}
	return workspaceRows(rows)[0]
}

func (s *store) projects(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodHead {
		r = r.Clone(r.Context())
		r.Method = http.MethodGet
	}
	var in request
	if r.Method != "GET" {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "需要 JSON 请求", 415)
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24<<20))
		if decoder.Decode(&in) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "请求格式错误或超过 24 MB", 400)
			return
		}
	}
	stage := s.stage(r)
	if !slices.Contains(s.stages, stage) {
		http.Error(w, "环境未启用", 404)
		return
	}
	if r.Method != "GET" {
		if _, err := os.Stat(filepath.Join(s.dir, ".writing")); !errors.Is(err, os.ErrNotExist) {
			http.Error(w, "旧工作区正在写入，请先停止旧服务", 503)
			return
		}
		if s.runner != nil && !s.canWrite(r, stage) {
			http.Error(w, "当前身份或环境不允许直接修改", 403)
			return
		}
	}
	tx, err := s.transaction(r.Context(), r.Method != "GET")
	if err != nil {
		http.Error(w, "工作区存储忙", 503)
		return
	}
	defer tx.Rollback()
	rows, err := readCatalog(tx, stage)
	if err != nil {
		http.Error(w, "工作区读取失败", 500)
		return
	}
	key := r.PathValue("id")
	if strings.HasPrefix(r.Pattern, r.Method+" /workspace") {
		rows = workspaceRows(rows)
		// 优先使用导入的工作区。旧目录的其他条目原样保留。
		current := activeWorkspace(rows).ID
		if key != "" && key != current {
			http.Error(w, "工作区已更换，请刷新页面", 409)
			return
		}
		key = current
	}
	at := -1
	for i := range rows {
		if rows[i].ID == key {
			at = i
			break
		}
	}
	if key != "" && at < 0 {
		http.Error(w, "项目不存在", 404)
		return
	}
	if r.Method == "GET" {
		if at >= 0 {
			common.WriteJSON(w, rows[at])
			return
		}
		list := make([]summary, len(rows))
		for i := range rows {
			list[i] = rows[i].summary
		}
		common.WriteJSON(w, list)
		return
	}
	now := time.Now().Format(time.RFC3339)
	if r.Method == "POST" || r.Method == "PATCH" {
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" || len([]rune(in.Name)) > 64 || len([]rune(in.Description)) > 500 {
			http.Error(w, "项目名称限 1 至 64 字，描述限 500 字", 422)
			return
		}
		for i := range rows {
			if i != at && strings.EqualFold(rows[i].Name, in.Name) {
				http.Error(w, "项目名称已存在", 422)
				return
			}
		}
	}
	if r.Method == "POST" {
		at = len(rows)
		rows = append(rows, project{summary: summary{ID: id(), CreatedAt: now}, Workspace: emptyWorkspace(in.Name), Ops: json.RawMessage(`{"schedules":[],"instances":[],"baselines":[]}`), Queries: json.RawMessage(`{}`)})
	}
	p := &rows[at]
	rev := &p.Revision
	part := r.PathValue("part")
	if part == "ops" {
		rev = &p.OpsRevision
	}
	if part == "queries" {
		rev = &p.QueryRevision
	}
	if *rev != in.Revision {
		http.Error(w, "服务端版本已更新，请重新加载后再提交", 409)
		return
	}
	switch r.Method {
	case "POST", "PATCH":
		p.Name = in.Name
		p.Owner = strings.TrimSpace(in.Owner)
		p.Description = strings.TrimSpace(in.Description)
		if p.Owner == "" {
			p.Owner = "未指定"
		}
	case "DELETE":
		rows = append(rows[:at], rows[at+1:]...)
	case "PUT":
		if len(in.Data) == 0 || in.Data[0] != '{' {
			http.Error(w, "缺少提交内容", 422)
			return
		}
		switch part {
		case "workspace":
			counts, err := validate(in.Data)
			if err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if err := validateOperations(p.Ops, in.Data); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if err := guardChanges(tx, *p, in, actor(r), stage, s.runner != nil); err != nil {
				http.Error(w, err.Error(), 423)
				return
			}
			p.TaskCount = counts[0]
			p.FlowCount = counts[1]
			p.Workspace = in.Data
		case "ops":
			if err := validateOperations(in.Data, p.Workspace); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if s.runner != nil {
				if err := s.guardSchedules(tx, r, *p, in.Data); err != nil {
					http.Error(w, err.Error(), 423)
					return
				}
				if err := s.runner.checkMode(*p, in.Data); err != nil {
					http.Error(w, err.Error(), 422)
					return
				}
			}
			p.Ops = in.Data
		case "queries":
			if err := validateQueries(in.Data); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			p.Queries = in.Data
		default:
			http.NotFound(w, r)
			return
		}
	}
	if r.Method != "DELETE" {
		(*rev)++
		p.UpdatedAt = now
	}
	if r.Method == "DELETE" {
		_, err = tx.Exec("DELETE FROM catalog WHERE stage=? AND id=?", stage, key)
	} else {
		err = saveProject(tx, stage, *p, actor(r).ID, r.Method != "PUT" || part == "workspace")
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		log.Printf("PDG 写入元数据失败 %v", err)
		http.Error(w, "保存失败，原版本已保留", 500)
		return
	}
	if r.Method == "DELETE" {
		common.WriteJSON(w, map[string]bool{"deleted": true})
		return
	}
	common.WriteJSON(w, p.summary)
}
