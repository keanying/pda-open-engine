/**
 * [INPUT]: 操作环境、账号、工作区标识和已提交的项目内 JAR 地址。
 * [OUTPUT]: 限制上传 50 MiB。冻结并复核本地程序包摘要，按环境引用下载。
 * [POS]: 仅在配置的存储目录中读写。上传内容不进入程序执行路径。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	common "github.com/keanying/pda-open-engine/backend/common-open-engine"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/release"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/repository"
)

var jarID = regexp.MustCompile(`^[a-f0-9]{32}\.jar$`)

func (s *Workspace) jarDir(key string) string {
	rows, err := s.Read()
	if err != nil {
		return ""
	}
	for _, p := range domain.WorkspaceRows(rows) {
		if p.ID == key {
			return filepath.Join(s.Dir, "jars", key)
		}
	}
	return ""
}
func (s *Workspace) upload(w http.ResponseWriter, r *http.Request) {
	if s.runner != nil && (s.stage(r) != s.Stages[0] || !actor(r).Can("developer")) {
		http.Error(w, "只允许开发环境上传", 403)
		return
	}
	dir := s.jarDir(r.PathValue("id"))
	if dir == "" {
		http.NotFound(w, r)
		return
	}
	name := r.URL.Query().Get("name")
	if !strings.HasSuffix(strings.ToLower(name), ".jar") || strings.ContainsAny(name, "/\\\r\n") || r.Header.Get("Content-Type") != "application/octet-stream" {
		http.Error(w, "请上传 JAR 程序包", 422)
		return
	}
	if os.MkdirAll(dir, 0700) != nil {
		http.Error(w, "程序包目录不可写", 500)
		return
	}
	tmp, err := os.CreateTemp(dir, "upload-*")
	if err != nil {
		http.Error(w, "无法保存程序包", 500)
		return
	}
	defer os.Remove(tmp.Name())
	size, err := io.Copy(tmp, http.MaxBytesReader(w, r.Body, 50<<20))
	closeErr := tmp.Close()
	if err != nil {
		http.Error(w, "上传失败，程序包上限 50 MB", 413)
		return
	}
	if closeErr != nil {
		http.Error(w, "写入程序包失败", 500)
		return
	}
	reader, err := zip.OpenReader(tmp.Name())
	if err != nil {
		http.Error(w, "无法识别 JAR 文件", 422)
		return
	}
	reader.Close()
	key := domain.NewID() + ".jar"
	if os.Rename(tmp.Name(), filepath.Join(dir, key)) != nil {
		http.Error(w, "程序包保存失败", 500)
		return
	}
	common.WriteJSON(w, map[string]any{"id": key, "name": name, "size": size})
}

// 已发布版本保留上传时的文件标识。停用源环境后仍可读取目标版本引用的文件。
func (s *Workspace) projectJar(uri string) string {
	ref, ok := strings.CutPrefix(uri, "project://")
	if !ok {
		return ""
	}
	space, file, ok := strings.Cut(ref, "/")
	if !ok || !filepath.IsLocal(space) || space == "." || strings.ContainsAny(space, "/\\:") || !jarID.MatchString(file) {
		return ""
	}
	return filepath.Join(s.Dir, "jars", space, file)
}

func localJar(row json.RawMessage) string {
	var t domain.Task
	if len(row) == 0 || json.Unmarshal(row, &t) != nil || (t.Type != "flink_jar" && t.Type != "spark_jar") || !strings.HasPrefix(t.Jar.URI, "project://") {
		return ""
	}
	return t.Jar.URI
}

func jarDigest(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 50<<20 {
		return "", fmt.Errorf("本地 JAR 不可用")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// 提交时把程序包摘要写入冻结清单。审批和发布不接受被替换的同名文件。
func (s *Workspace) checkJars(m release.Manifest, frozen bool) error {
	seen := map[string]string{}
	for i := range m.Items {
		entry := &m.Items[i]
		if entry.Kind != "task" {
			continue
		}
		uri := localJar(entry.After)
		if uri == "" {
			continue
		}
		if _, ok := seen[uri]; !ok {
			digest, err := jarDigest(s.projectJar(uri))
			if err != nil {
				return fmt.Errorf("任务「%s」的本地 JAR 不存在或无法读取，请重新上传并提交", entry.Name)
			}
			seen[uri] = digest
		}
		if frozen && seen[uri] != entry.JarDigest {
			return fmt.Errorf("任务「%s」的 JAR 内容与提交时不一致，请重新核对", entry.Name)
		}
		entry.JarDigest = seen[uri]
	}
	return nil
}

func (s *Workspace) downloadPath(r *http.Request, file string) string {
	space := r.PathValue("id")
	if s.runner == nil {
		if dir := s.jarDir(space); dir != "" {
			return filepath.Join(dir, file)
		}
		return ""
	}
	stage := s.stage(r)
	if !slices.Contains(s.Stages, stage) {
		return ""
	}
	p, err := repository.Head(s.DB, stage)
	if err != nil || p.ID != space {
		return ""
	}
	var d struct{ Tasks []domain.Task }
	if json.Unmarshal(p.Workspace, &d) != nil {
		return ""
	}
	for _, t := range d.Tasks {
		if t.Type != "flink_jar" && t.Type != "spark_jar" {
			continue
		}
		path := s.projectJar(t.Jar.URI)
		if path != "" && filepath.Base(path) == file {
			return path
		}
	}
	// 新上传的草稿还没有进入任务版本，仅开发端能直接读取。
	if stage == s.Stages[0] && actor(r).Can("developer") {
		return filepath.Join(s.Dir, "jars", space, file)
	}
	return ""
}

func (s *Workspace) download(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("file")
	if !jarID.MatchString(key) {
		http.NotFound(w, r)
		return
	}
	path := s.downloadPath(r, key)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename="+key)
	w.Header().Set("Content-Type", "application/java-archive")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeFile(w, r, path)
}
