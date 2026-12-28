/**
 * [INPUT]: 工作区标识与 JAR 二进制流。
 * [OUTPUT]: 返回工作区内的文件标识，按标识下载，限制 50 MiB。
 * [POS]: 仅在配置的存储目录中读写。上传内容不进入程序执行路径。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"archive/zip"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	common "github.com/keanying/pda-open-engine/common-open-engine"
)

var jarID = regexp.MustCompile(`^[a-f0-9]{32}\.jar$`)

func (s *store) jarDir(key string) string {
	rows, err := s.read()
	if err != nil {
		return ""
	}
	for _, p := range workspaceRows(rows) {
		if p.ID == key {
			return filepath.Join(s.dir, "jars", key)
		}
	}
	return ""
}
func (s *store) upload(w http.ResponseWriter, r *http.Request) {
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
	key := id() + ".jar"
	if os.Rename(tmp.Name(), filepath.Join(dir, key)) != nil {
		http.Error(w, "程序包保存失败", 500)
		return
	}
	common.WriteJSON(w, map[string]any{"id": key, "name": name, "size": size})
}
func (s *store) download(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("file")
	dir := s.jarDir(r.PathValue("id"))
	if dir == "" || !jarID.MatchString(key) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename="+key)
	w.Header().Set("Content-Type", "application/java-archive")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, filepath.Join(dir, key))
}
