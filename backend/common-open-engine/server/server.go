/**
 * [INPUT]: 分环境分析库连接池与指标来源。各启用环境的云执行开关、已校验的配置、服务生命周期、公共连接池和可选前端资源。
 * [OUTPUT]: 为独立服务和主入口绑定同一环境目录和按环境启用的 AI 小数。run 在打开连接前检查平台密码。按配置传递旧文件导入开关。监听前执行 MySQL 结构迁移，为统一身份与各环境业务库注入公共连接和各环境独立连接。-check-data 仅核对连接与已启用库的绑定。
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

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/metrics"
	"pda-open-engine/backend/common-open-engine/storage"
)

func run(path, addr string, c config, web fs.FS, services []common.Service, check bool) (result error) {
	if !check {
		if err := c.Identity.CheckPasswords(); err != nil {
			return err
		}
	}
	clients, err := data.Open(c.Data)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, clients.Close()) }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if check {
		for name, err := range clients.Check(ctx) {
			if name == "mysql" {
				if err == nil && c.Data.Business == "mysql" {
					probe, cancel := context.WithTimeout(ctx, 15*time.Second)
					err = storage.CheckInstances(probe, clients.MySQL, c.Data.MySQL.Database, c.Environments.Enabled, c.Environments.Databases, clients.Stages)
					cancel()
				}
				err = c.Data.MySQL.MySQLLoginError(err)
			}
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
	cloud := c.Execution.CloudEnabled()
	var business *storage.Database
	if c.Data.Business == "sqlite" {
		if cloud || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
			return errors.New("sqlite 仅限本机离线运行，云执行请使用 mysql")
		}
		log.Warn().Msg("本机离线模式，业务记录保存在 SQLite")
	} else {
		initCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		business, err = storage.OpenInstances(initCtx, clients.MySQL, c.Data.MySQL.Database, c.Environments.Enabled, c.Environments.Databases, clients.Stages)
		cancel()
		if err != nil {
			return c.Data.MySQL.MySQLLoginError(err)
		}
	}
	identity, err := auth.OpenWithStore(filepath.Dir(path), c.Identity, cloud, business)
	if err != nil {
		return err
	}
	defer identity.Close()
	assistants, err := agent.Open(ctx, c.Agent)
	if err != nil {
		return err
	}
	registry, err := metrics.Open(filepath.Dir(path), c.Metrics, c.Identity, identity, clients.Warehouse)
	if err != nil {
		return err
	}
	defer registry.Close()
	identity.ResolveKey = registry.Identify
	identity.ResolveCatalog = registry.Catalog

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
		if s.BindMetrics != nil {
			s.BindMetrics(registry.Tick)
		}
		if s.Configure != nil {
			if err := s.Configure(c.Execution); err != nil {
				return fmt.Errorf("%s 配置错误: %w", s.ID, err)
			}
		}
		if s.OpenStorage == nil {
			continue
		}
		endpoint := c.Services[s.ID]
		dir := endpoint.Storage
		if dir == "" {
			return fmt.Errorf("请在 services.%s.storage 配置存储目录", s.ID)
		}
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(filepath.Dir(path), dir)
		}
		if err := s.OpenStorage(dir, business, endpoint.ImportLegacy); err != nil {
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
	handler = identity.Wrap(c.API, registry.Wrap(assistants.Wrap(handler)))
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
