/**
 * [INPUT]: 服务配置提供存储目录。优先使用本地案例，默认嵌入零售演示与只读元数据。
 * [OUTPUT]: 注册工作区、运行、运维、查询、元数据和程序包接口。兼容旧版存储。
 * [POS]: PDA 主服务与独立 PDG 进程共用。显式启用 DLC 时才发送已提交的 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
	"github.com/keanying/pda-open-engine/pda-open-engine-app/server"
)

//go:embed sample/demo.json
var example []byte

type store struct {
	runner               *runner
	mu                   sync.Mutex
	dir                  string
	initial              project
	metadata, compressed []byte
}

func Service() server.Service {
	s := &store{}
	return server.Service{ID: "pdg", Name: "数据开发", OpenStorage: s.open, Register: s.register, Start: s.start, Wait: s.wait}
}

func (s *store) open(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	s.dir = dir
	data, err := os.ReadFile(filepath.Join(dir, "seed.json"))
	if errors.Is(err, os.ErrNotExist) {
		data = example
	} else if err != nil {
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
	_, err = s.read()
	return err
}

func (s *store) register(mux *http.ServeMux, _ *common.Clients) {
	if s.runner != nil {
		mux = s.runner.cloud.Routes(mux)
		s.runner.register(mux)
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
	// 保留旧链接的读写入口，不迁移已有记录或更改草稿标识。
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
}

func id() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// 只在没有持久化文件时载入样例。删除最后一个项目后仍保留空列表。
func (s *store) read() ([]project, error) {
	var rows []project
	f, err := os.Open(filepath.Join(s.dir, "projects.json"))
	if errors.Is(err, os.ErrNotExist) {
		return []project{s.initial}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	err = json.NewDecoder(f).Decode(&rows)
	for i := range rows {
		rows[i].HasMetadata = rows[i].ID == s.initial.ID
	}
	return rows, err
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

func (s *store) save(rows []project) error {
	f, err := os.CreateTemp(s.dir, "catalog-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	if err = enc.Encode(rows); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(s.dir, "projects.json"))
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
	s.mu.Lock()
	defer s.mu.Unlock()
	// 主入口与独立服务可能共享同一个目录。写入前独占，重新读取最新版本。
	if r.Method != "GET" {
		lock := filepath.Join(s.dir, ".writing")
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			http.Error(w, "工作区存储忙或不可写，请稍后重试", 503)
			return
		}
		f.Close()
		defer os.Remove(lock)
	}
	rows, err := s.read()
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
			p.TaskCount = counts[0]
			p.FlowCount = counts[1]
			p.Workspace = in.Data
		case "ops":
			if err := validateOperations(in.Data, p.Workspace); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if s.runner != nil {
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
	if err := s.save(rows); err != nil {
		http.Error(w, "保存失败，原版本已保留", 500)
		return
	}
	if r.Method == "DELETE" {
		common.WriteJSON(w, map[string]bool{"deleted": true})
		return
	}
	common.WriteJSON(w, p.summary)
}
