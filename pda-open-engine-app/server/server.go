/**
 * [INPUT]: config.yaml 提供地址、API 前缀、模块存储目录、执行配置和 common 连接参数。
 * [OUTPUT]: Run 加载日志与统一身份，执行 DLC 探针、检查连接或启动服务。监听成功后调用 Start，退出时停止后台任务。
 * [POS]: 主入口与独立入口在进程退出时释放连接池。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
	"github.com/keanying/pda-open-engine/common-open-engine/execution"
	"gopkg.in/yaml.v3"
)

type Service struct {
	ID          string                                        `json:"id"`
	Name        string                                        `json:"name"`
	Configure   func(execution.Config) error                  `json:"-"`
	Start       func(context.Context, execution.Config) error `json:"-"`
	Wait        func()                                        `json:"-"`
	OpenStorage func(string) error                            `json:"-"`
	Register    func(*http.ServeMux, *common.Clients)         `json:"-"`
}

type endpoint struct{ Domain, Storage string }
type config struct {
	App       endpoint
	Web       struct{ Domain, Proxy string }
	API       string
	Services  map[string]endpoint
	Execution execution.Config
	Data      common.DataConfig
	Logging   logConfig
	Identity  common.IdentityConfig
}

func load(path, id string) (string, config, error) {
	var c config
	f, err := os.Open(path)
	if err != nil {
		return "", c, err
	}
	defer f.Close()
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
		return "", c, err
	}
	if !regexp.MustCompile(`^(/[a-zA-Z0-9_-]+)+$`).MatchString(c.API) {
		return "", c, fmt.Errorf("api 需要以 / 开头且不能以 / 结尾")
	}
	target := c.Services[id]
	if id == "app" {
		target = c.App
	}
	u, err := url.Parse(target.Domain)
	if err != nil || u.Scheme != "http" || u.Hostname() == "" || u.Port() == "" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", c, fmt.Errorf("%s.domain 需要 http://主机:端口", id)
	}
	return u.Host, c, nil
}

func router(api string, web fs.FS, services []Service, clients *common.Clients) http.Handler {
	mux := http.NewServeMux()
	for _, s := range services {
		sub := http.NewServeMux()
		sub.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
			common.WriteJSON(w, map[string]string{"id": s.ID, "name": s.Name, "status": "ok"})
		})
		if s.Register != nil {
			s.Register(sub, clients)
		}
		prefix := api + "/" + s.ID
		// 将精确路由模板返回给外层日志，避免记录含数据的实际路径。
		stripped := http.StripPrefix(prefix, sub)
		mux.Handle(prefix+"/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rr := r.Clone(r.Context())
			rr.URL.Path = rr.URL.Path[len(prefix):]
			_, pattern := sub.Handler(rr)
			r.Pattern = prefix + " " + pattern
			stripped.ServeHTTP(w, r)
		}))
	}
	if web != nil {
		mux.HandleFunc("GET /runtime-config.json", func(w http.ResponseWriter, r *http.Request) {
			common.WriteJSON(w, map[string]any{"api": api, "services": services})
		})
		mux.Handle(api+"/", http.NotFoundHandler())
		mux.Handle("/", http.FileServerFS(web))
	}
	return mux
}

func Run(id string, web fs.FS, services ...Service) {
	path := flag.String("config", "config.yaml", "配置文件路径")
	check := flag.Bool("check-data", false, "检查数据连接后退出")
	probe := flag.String("check-dlc", "", "验证 pdg 或 pdq 的 DLC 提交与取数，默认离线")
	live := flag.Bool("live", false, "仅和 -check-dlc 一起使用，向已配置的真实引擎提交一次只读探针")
	flag.Parse()
	if *probe != "" || *live {
		if *check || (*probe != "pdg" && *probe != "pdq") {
			log.Fatal("请单独指定 -check-dlc pdg 或 -check-dlc pdq")
		}
		if err := checkDLC(*path, id, *probe, *live); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(*path, id, web, services, *check); err != nil {
		log.Fatal(err)
	}
}

func checkDLC(path, id, module string, live bool) error {
	_, c, err := load(path, id)
	if err != nil {
		return err
	}
	closeLog, err := setupLog(path, id, c.Logging)
	if err != nil {
		return err
	}
	defer closeLog()
	o := c.Execution.PDG.DLC
	if module == "pdq" {
		o = c.Execution.PDQ.DLC
	}
	mode := "离线"
	if live {
		mode = "真实引擎"
	}
	log.Printf("DLC %s联调 模块=%s 类型=%s", mode, module, o.TaskType)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	err = execution.ProbeDLC(ctx, o, live, func(e execution.Event) {
		log.Printf("%s 任务=%q 批次=%q 请求=%q", e.Message, e.TaskID, e.BatchID, e.RequestID)
	})
	if err != nil {
		log.Printf("DLC 验证失败 %v", err)
		return err
	}
	log.Printf("DLC %s验证通过 模块=%s 列=pda_probe 结果=1", mode, module)
	return nil
}

func run(path, id string, web fs.FS, services []Service, check bool) (result error) {
	addr, c, err := load(path, id)
	if err != nil {
		return err
	}
	closeLog, err := setupLog(path, id, c.Logging)
	if err != nil {
		return fmt.Errorf("日志目录不可用: %w", err)
	}
	defer closeLog()
	defer func() {
		if result != nil {
			log.Printf("服务退出 %v", result)
		} else {
			log.Print("服务已停止")
		}
	}()
	clients, err := common.Open(c.Data)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, clients.Close()) }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if check {
		for name, err := range clients.Check(ctx) {
			if err != nil {
				result = errors.Join(result, fmt.Errorf("%s: %w", name, err))
			} else {
				log.Printf("%s ok", name)
			}
		}
		return result
	}
	host, _, _ := net.SplitHostPort(addr)
	if c.Identity.Mode == "demo" && host != "localhost" && !net.ParseIP(host).IsLoopback() {
		return errors.New("演示账号只允许本机监听")
	}
	identity, err := common.OpenIdentity(filepath.Dir(path), c.Identity, c.Execution.PDG.Mode == "dlc" || c.Execution.PDQ.Mode == "dlc" || c.Execution.PDG.Oceanus.Enabled)
	if err != nil {
		return err
	}
	defer identity.Close()

	runtime, cancelRuntime := context.WithCancel(ctx)
	defer func() {
		cancelRuntime()
		for _, s := range services {
			if s.Wait != nil {
				s.Wait()
			}
		}
	}()

	for _, s := range services {
		if s.Configure != nil {
			if err := s.Configure(c.Execution); err != nil {
				return fmt.Errorf("%s 配置错误: %w", s.ID, err)
			}
		}
		if s.OpenStorage == nil {
			continue
		}
		dir := c.Services[s.ID].Storage
		if dir == "" {
			return fmt.Errorf("请在 services.%s.storage 配置存储目录", s.ID)
		}
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(filepath.Dir(path), dir)
		}
		if err := s.OpenStorage(dir); err != nil {
			return fmt.Errorf("%s 初始化存储失败: %w", s.ID, err)
		}
	}
	// 占用端口后再启动定时器，避免监听失败的进程触发计划。
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	for _, s := range services {
		if s.Start != nil {
			if err := s.Start(runtime, c.Execution); err != nil {
				return fmt.Errorf("%s 执行配置错误: %w", s.ID, err)
			}
		}
	}
	handler := router(c.API, web, services, clients)
	handler = identity.Wrap(c.API, handler)
	srv := &http.Server{Addr: addr, Handler: accessLog(c.Logging, c.API, handler), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("%s http://%s%s", id, addr, c.API)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
