/**
 * [INPUT]: config.yaml 提供监听地址和 API 前缀。
 * [OUTPUT]: Run 按服务标识启动 HTTP 服务。
 * [POS]: 统一入口与独立入口共享配置和路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package platform

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"

	"gopkg.in/yaml.v3"
)

type Service struct {
	ID       string               `json:"id"`
	Name     string               `json:"name"`
	Register func(*http.ServeMux) `json:"-"`
}

type endpoint struct{ Domain string }
type config struct {
	App      endpoint
	Web      struct{ Domain, Proxy string }
	API      string
	Services map[string]endpoint
}

func load(path, id string) (string, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	var c config
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
		return "", "", err
	}
	if !regexp.MustCompile(`^(/[a-zA-Z0-9_-]+)+$`).MatchString(c.API) {
		return "", "", fmt.Errorf("api 需要以 / 开头且不能以 / 结尾")
	}
	target := c.Services[id]
	if id == "app" {
		target = c.App
	}
	u, err := url.Parse(target.Domain)
	if err != nil || u.Scheme != "http" || u.Hostname() == "" || u.Port() == "" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", "", fmt.Errorf("%s.domain 需要 http://主机:端口", id)
	}
	return u.Host, c.API, nil
}

func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}

func router(api string, web fs.FS, services []Service) http.Handler {
	mux := http.NewServeMux()
	for _, s := range services {
		sub := http.NewServeMux()
		sub.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
			respond(w, map[string]string{"id": s.ID, "name": s.Name, "status": "ok"})
		})
		if s.Register != nil {
			s.Register(sub)
		}
		prefix := api + "/" + s.ID
		mux.Handle(prefix+"/", http.StripPrefix(prefix, sub))
	}
	if web != nil {
		mux.HandleFunc("GET /runtime-config.json", func(w http.ResponseWriter, r *http.Request) {
			respond(w, map[string]any{"api": api, "services": services})
		})
		mux.Handle(api+"/", http.NotFoundHandler())
		mux.Handle("/", http.FileServerFS(web))
	}
	return mux
}

func Run(id string, web fs.FS, services ...Service) {
	path := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()
	addr, api, err := load(*path, id)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: addr, Handler: router(api, web, services), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("%s http://%s%s", id, addr, api)
	log.Fatal(server.ListenAndServe())
}
