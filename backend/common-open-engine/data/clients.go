/**
 * [INPUT]: Config、密码变量引用和 MySQL、Redis、Kafka 驱动。
 * [OUTPUT]: Open 按库建立 Redis、MySQL 与 StarRocks 连接。Warehouse 按环境选取分析库。Check 探测独立池，Close 统一释放。MySQLLoginError 解释 1045。
 * [POS]: 按显式连接创建独立的环境池，缺省复用公共池。业务模块负责查询和消息内容。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Clients struct {
	MySQL, StarRocks *sql.DB
	Stages           map[string]*sql.DB
	warehouses       map[string]*sql.DB
	Redis            *redis.Client
	RedisStages      map[string]*redis.Client
	Kafka            *kgo.Client
	timeout          time.Duration
}

func openSQL(c SQLConfig, timeout time.Duration, optional, starRocks bool) (*sql.DB, error) {
	password, err := c.env.Password(c.Password, c.PasswordEnv, optional)
	if err != nil {
		return nil, err
	}
	cfg := mysql.NewConfig()
	cfg.Net, cfg.Addr = "tcp", c.Address
	cfg.User, cfg.Passwd, cfg.DBName = c.Username, password, c.Database
	// 指标按原始分组值对齐。DATE 不应被通用驱动补成带 UTC 时区的零点时间。
	cfg.ParseTime = !starRocks
	// StarRocks 只允许 SELECT 预处理。结果写入和清理也由驱动绑定参数。
	cfg.InterpolateParams = starRocks
	cfg.Timeout = timeout
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(c.MaxOpen)
	db.SetMaxIdleConns(c.MaxIdle)
	db.SetConnMaxLifetime(c.Lifetime)
	return db, nil
}

// MySQLLoginError 只解释登录拒绝。有人会误把密码填到变量名，不能在日志里回显配置值。
func (c SQLConfig) MySQLLoginError(err error) error {
	var cause *mysql.MySQLError
	if !errors.As(err, &cause) || cause.Number != 1045 {
		return err
	}
	password, _ := c.env.Password(c.Password, c.PasswordEnv, true)
	switch {
	case password != "":
		return fmt.Errorf("%w。已读取 MySQL 密码，请核对连接地址、账号密码和来源主机授权", err)
	case c.Password != "":
		return fmt.Errorf("%w。未读到 MySQL 密码，请检查 data.mysql.password 对应的环境变量", err)
	case c.PasswordEnv == "":
		return fmt.Errorf("%w。data.mysql.password_env 未指定变量名，请核对是否允许无密码登录", err)
	case c.PasswordEnv == "PDA_MYSQL_PASSWORD":
		return fmt.Errorf("%w。启动进程未读到非空的 PDA_MYSQL_PASSWORD，请在运行配置的环境变量中设置后重启", err)
	default:
		return fmt.Errorf("%w。未读到 MySQL 密码，请检查 data.mysql.password_env 填写的是变量名，并在启动进程中设置该变量", err)
	}
}

func Open(c Config) (*Clients, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	redisPassword, err := c.Redis.env.Password(c.Redis.Password, c.Redis.PasswordEnv, false)
	if err != nil {
		return nil, fmt.Errorf("redis: %w", err)
	}
	source, err := openSQL(c.MySQL, c.Timeout, c.Business == "sqlite", false)
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	analytics, err := openSQL(c.StarRocks, c.Timeout, false, true)
	if err != nil {
		source.Close()
		return nil, fmt.Errorf("starrocks: %w", err)
	}
	queue, err := kgo.NewClient(kgo.SeedBrokers(c.Kafka.Brokers...), kgo.ClientID(c.Kafka.ClientID), kgo.DialTimeout(c.Timeout))
	if err != nil {
		source.Close()
		analytics.Close()
		return nil, fmt.Errorf("kafka: %w", err)
	}
	newCache := func(db int) *redis.Client {
		return redis.NewClient(&redis.Options{
			Addr: c.Redis.Address, Username: c.Redis.Username, Password: redisPassword,
			DB: db, PoolSize: c.Redis.PoolSize, DialTimeout: c.Timeout, ContextTimeoutEnabled: true,
		})
	}
	clients := &Clients{MySQL: source, StarRocks: analytics, Redis: newCache(c.Redis.DB), Kafka: queue, timeout: c.Timeout,
		Stages: map[string]*sql.DB{}, warehouses: map[string]*sql.DB{}, RedisStages: map[string]*redis.Client{}}
	for stage, opt := range c.Warehouses {
		pool, err := openSQL(opt, c.Timeout, false, true)
		if err != nil {
			clients.Close()
			return nil, fmt.Errorf("StarRocks %s: %w", stage, err)
		}
		clients.warehouses[stage] = pool
	}
	for stage, db := range c.Redis.Stages {
		clients.RedisStages[stage] = newCache(db)
	}
	if c.Business != "sqlite" {
		for stage, opt := range c.Stages {
			pool, err := openSQL(opt, c.Timeout, false, false)
			if err != nil {
				clients.Close()
				return nil, fmt.Errorf("MySQL %s: %w", stage, err)
			}
			clients.Stages[stage] = pool
		}
	}
	return clients, nil
}

func (c *Clients) Warehouse(stage string) *sql.DB {
	if db := c.warehouses[stage]; db != nil {
		return db
	}
	return c.StarRocks
}

func (c *Clients) Check(ctx context.Context) map[string]error {
	checks := map[string]func(context.Context) error{
		"mysql": c.MySQL.PingContext, "starrocks": c.StarRocks.PingContext,
		"redis": func(ctx context.Context) error { return c.Redis.Ping(ctx).Err() },
		"kafka": c.Kafka.Ping,
	}
	for stage, db := range c.warehouses {
		checks["starrocks."+stage] = db.PingContext
	}
	for stage, cache := range c.RedisStages {
		checks["redis."+stage] = func(ctx context.Context) error { return cache.Ping(ctx).Err() }
	}
	results := make(map[string]error)
	for name, ping := range checks {
		probe, cancel := context.WithTimeout(ctx, c.timeout)
		results[name] = ping(probe)
		cancel()
	}
	return results
}

func (c *Clients) Close() error {
	c.Kafka.Close()
	err := errors.Join(c.Redis.Close(), c.StarRocks.Close(), c.MySQL.Close())
	for _, cache := range c.RedisStages {
		err = errors.Join(err, cache.Close())
	}
	for _, pool := range c.Stages {
		err = errors.Join(err, pool.Close())
	}
	for _, pool := range c.warehouses {
		err = errors.Join(err, pool.Close())
	}
	return err
}
