/**
 * [INPUT]: config.yaml 的环境分析库和可选凭据、平台身份、data 按环境选择的 StarRocks 连接池。
 * [OUTPUT]: 按请求绑定环境目录。为即席查询、指标路由与调度绑定同一运行环境，按文件身份隔离离线来源，按环境隔离查询额度和元数据。层级批次和归属检查各占一次执行额度。
 * [POS]: 由 server 在监听前装配。未配置来源时保持空库，不使用样例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	"pda-open-engine/backend/common-open-engine/auth"
)

type Source struct {
	Database string `yaml:"database"`
	File     string `yaml:"file"`
	Username string `yaml:"username"`
	Password string `yaml:"password" json:"-"`
}
type Runtime map[string]*environment
type environment struct {
	store
	sourceID  string
	warehouse warehouse
	catalog   auth.Catalog
	labels    *labelIndex
	lookup    func(context.Context, string, string) (auth.Account, error)
	slots     chan struct{}
}
type envKey struct{}

func Open(base string, sources map[string]Source, config auth.Config, identity *auth.Identity, poolFor func(string) *sql.DB) (Runtime, error) {
	rt := Runtime{}
	ok := false
	defer func() {
		if !ok {
			rt.Close()
		}
	}()
	for stage := range sources {
		if !slices.Contains(config.Stages, stage) {
			return nil, fmt.Errorf("metrics.%s 未启用该环境", stage)
		}
	}
	occupied := map[string]bool{}
	var files []os.FileInfo
	for _, stage := range config.Stages {
		db := identity.BusinessStore(stage)
		if db == nil {
			return nil, errors.New("指标库未绑定环境")
		}
		e := &environment{store: store{db, stage, config.Mode}, catalog: config.Catalogs[stage], lookup: identity.Effective, slots: make(chan struct{}, 4)}
		rt[stage] = e
		if !db.IsMySQL() {
			if _, err := db.Exec(localSchema); err != nil {
				return nil, fmt.Errorf("初始化本地指标库失败: %w", err)
			}
		}
		src, enabled := sources[stage]
		if !enabled {
			continue
		}
		if db.IsMySQL() {
			if config.Mode == "demo" {
				return nil, errors.New("演示登录不能访问 StarRocks 指标来源")
			}
			if src.File != "" || poolFor == nil || !identifier.MatchString(src.Database) || len(src.Database) > 64 || occupied[strings.ToLower(src.Database)] {
				return nil, fmt.Errorf("metrics.%s.database 需指定独立的 StarRocks 库", stage)
			}
			star := poolFor(stage)
			if star == nil {
				return nil, fmt.Errorf("metrics.%s 缺少分析库连接", stage)
			}
			occupied[strings.ToLower(src.Database)] = true
			e.warehouse = warehouse{star, src.Database, false}
			e.catalog.StarRocks = true
			e.labels = &labelIndex{}
			continue
		}
		if src.Database != "" || src.File == "" {
			return nil, fmt.Errorf("metrics.%s.file 需指定独立离线文件", stage)
		}
		path := src.File
		if !filepath.IsAbs(path) {
			path = filepath.Join(base, path)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, fmt.Errorf("metrics.%s.file 无法读取", stage)
		}
		info, err := os.Stat(abs)
		// 不同绝对路径也可能通过硬链接访问同一数据文件。
		if err != nil || !info.Mode().IsRegular() || slices.ContainsFunc(files, func(other os.FileInfo) bool { return os.SameFile(info, other) }) {
			return nil, errors.New("各环境必须使用独立数据文件")
		}
		files = append(files, info)
		e.sourceID = abs
		file := filepath.ToSlash(abs)
		uri := url.URL{Path: file}
		dsn := "file:" + uri.EscapedPath() + "?mode=ro&_pragma=query_only(1)&_pragma=trusted_schema(0)"
		local, err := driver.Open(dsn)
		if err != nil {
			return nil, err
		}
		e.warehouse = warehouse{local, "main", true}
		if err := local.Ping(); err != nil {
			return nil, fmt.Errorf("打开指标来源失败: %w", err)
		}
	}
	ok = true
	return rt, nil
}

func (rt Runtime) Close() {
	for _, e := range rt {
		if e.warehouse.local {
			e.warehouse.db.Close()
		}
	}
}
func (rt Runtime) Identify(ctx context.Context, stage, key string) (string, error) {
	if rt[stage] == nil {
		return "", nil
	}
	return rt[stage].identify(ctx, key)
}

func (rt Runtime) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if env := rt[r.Header.Get("X-PDA-Environment")]; env != nil {
			snapshot := *env
			snapshot.catalog = auth.RequestCatalog(r.Context(), env.stage, env.catalog)
			*r = *r.WithContext(context.WithValue(r.Context(), envKey{}, &snapshot))
		}
		next.ServeHTTP(w, r)
	})
}

func (e *environment) run(ctx context.Context, p compiled) (result, error) {
	return withSlot(ctx, e, func(ctx context.Context) (result, error) { return e.warehouse.compute(ctx, p) })
}

func withSlot[T any](ctx context.Context, e *environment, fn func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return withCapacity(ctx, e, fn)
}

// 即席查询沿用 PDQ 环境时限，和指标、API 共享数仓并发额度。
func withCapacity[T any](ctx context.Context, e *environment, fn func(context.Context) (T, error)) (T, error) {
	select {
	case e.slots <- struct{}{}:
		defer func() { <-e.slots }()
	default:
		var zero T
		return zero, errors.New("当前环境指标计算繁忙，请稍后重试")
	}
	return fn(ctx)
}
