/**
 * [INPUT]: 已校验的配置、服务生命周期、公共连接池和可选前端资源。
 * [OUTPUT]: run 依次建立连接、监听和启动业务协程。
 * [POS]: 公共 HTTP 服务。退出时先等待任务再关闭会话和数据连接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	common "github.com/keanying/pda-open-engine/backend/common-open-engine"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/auth"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
	"github.com/rs/zerolog/log"
)

func run(path, addr string, c config, web fs.FS, services []common.Service, check bool) (result error) {
	clients, err := data.Open(c.Data)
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
				log.Info().Str("client", name).Msg("连接正常")
			}
		}
		return result
	}
	if web != nil {
		if _, err := fs.Stat(web, "index.html"); err != nil {
			return errors.New("缺少前端资源，请在 web-open-engine 执行 pnpm run build 后重新编译主服务")
		}
	}
	host, _, _ := net.SplitHostPort(addr)
	if c.Identity.Mode == "demo" && host != "localhost" && !net.ParseIP(host).IsLoopback() {
		return errors.New("演示账号只允许本机监听")
	}
	identity, err := auth.Open(filepath.Dir(path), c.Identity, c.Execution.PDG.Mode == "dlc" || c.Execution.PDQ.Mode == "dlc" || c.Execution.PDG.Oceanus.Enabled)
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
	srv := &http.Server{Addr: addr, Handler: accessLog(c.Logging.Health, c.API, handler), ReadHeaderTimeout: 5 * time.Second}
	log.Info().Str("url", "http://"+addr+c.API).Msg("HTTP 服务已监听")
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
