/**
 * [INPUT]: 进程标识、配置文件路径和 logging 配置。
 * [OUTPUT]: Setup 初始化 zerolog、可读控制台、按日 JSON 文件与标准库转接。Outcome 标记异步任务终态。
 * [POS]: 由进程入口在启动业务协程前安装。停止全部服务后再恢复全局日志。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package logging

import (
	"errors"
	"io"
	stdlog "log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Config struct {
	Directory string
	Level     string
	Health    bool
}

// 标准库依赖沿用自身的日志入口，去掉重复的时间前缀。
type standardWriter struct{}

func (standardWriter) Write(p []byte) (int, error) {
	log.Info().Str("source", "stdlib").Msg(strings.TrimRight(string(p), "\r\n"))
	return len(p), nil
}

func Setup(path, service string, cfg Config) (func(), error) {
	return setup(path, service, cfg, os.Stderr)
}

func setup(path, service string, cfg Config, console io.Writer) (func(), error) {
	if cfg.Level == "" {
		cfg.Level = "info"
	}
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil || level < zerolog.DebugLevel || level > zerolog.ErrorLevel {
		return nil, errors.New("logging.level 只支持 debug、info、warn、error")
	}
	dir := cfg.Directory
	if dir == "" {
		dir = "logs"
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(filepath.Dir(path), dir)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	file := &dailyFile{dir: dir, service: service}
	if err := file.rotate(time.Now()); err != nil {
		return nil, err
	}

	previous, format := log.Logger, zerolog.TimeFieldFormat
	prior, flags := stdlog.Writer(), stdlog.Flags()
	zerolog.TimeFieldFormat = time.RFC3339Nano
	human := zerolog.ConsoleWriter{Out: zerolog.SyncWriter(console), NoColor: true, TimeFormat: "2006-01-02 15:04:05.000"}
	log.Logger = zerolog.New(zerolog.MultiLevelWriter(human, file)).Level(level).
		With().Timestamp().Str("service", service).Logger()
	stdlog.SetFlags(0)
	stdlog.SetOutput(standardWriter{})
	log.Info().Str("directory", dir).Msg("启动服务")
	return func() {
		stdlog.SetOutput(prior)
		stdlog.SetFlags(flags)
		log.Logger, zerolog.TimeFieldFormat = previous, format
		if err := file.Close(); err != nil {
			log.Error().Err(err).Str("service", service).Msg("关闭日志文件失败")
		}
	}, nil
}

// Outcome 将查询与开发实例的终态映射到同一日志级别。取消是用户的正常操作。
func Outcome(status string) *zerolog.Event {
	level := zerolog.InfoLevel
	switch status {
	case "failed":
		level = zerolog.ErrorLevel
	case "unknown":
		level = zerolog.WarnLevel
	}
	return log.WithLevel(level).Str("status", status)
}
