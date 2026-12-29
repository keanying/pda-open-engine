/**
 * [INPUT]: 服务标识、配置相对目录、标准库日志与 HTTP 状态。
 * [OUTPUT]: 同时写控制台和每日文件，记录 API 耗时、请求标识和状态。
 * [POS]: 所有后端进程的日志出口。只记录路由模板，排除查询串、请求头和正文。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gleich/logoru"
	common "github.com/keanying/pda-open-engine/common-open-engine"
)

type logConfig struct {
	Directory string
	Health    bool
}

type dailyLog struct {
	mu                sync.Mutex
	dir, service, day string
	file              *os.File
	console           io.Writer
}

func (l *dailyLog) rotate(now time.Time) error {
	day := now.Format("2006-01-02")
	if l.day == day && l.file != nil {
		return nil
	}
	next, err := os.OpenFile(filepath.Join(l.dir, l.service+"-"+day+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if l.file != nil {
		l.file.Close()
	}
	l.file = next
	l.day = day
	return nil
}

// logoru 已带时间与级别。标准库调用补齐时间。文件中不写终端颜色控制序列。
var ansi = regexp.MustCompile("\\x1b\\[[0-9;]*m")
var stamped = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3} \| `)

func (l *dailyLog) Write(data []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	clean := ansi.ReplaceAll(data, nil)
	clean = stamped.ReplaceAll(clean, nil)
	line := append([]byte(now.Format("2006-01-02 15:04:05.000")+" ["+l.service+"] "), clean...)
	_, _ = l.console.Write(line)
	err := l.rotate(now)
	if err == nil {
		_, err = l.file.Write(line)
	}
	if err != nil {
		fmt.Fprintln(l.console, "日志文件写入失败", err)
		return 0, err
	}
	return len(data), nil
}

// 极小的纳秒数会让当前版本 logoru 的时间截取越界。降级到同一个双写出口。
func logAt(level func(...any), message string) {
	defer func() {
		if recover() != nil {
			log.Print(message)
		}
	}()
	level(message)
}

func setupLog(path, service string, c logConfig) (func(), error) {
	dir := c.Directory
	if dir == "" {
		dir = "logs"
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(filepath.Dir(path), dir)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	l := &dailyLog{dir: dir, service: service, console: os.Stderr}
	if err := l.rotate(time.Now()); err != nil {
		return nil, err
	}
	prior, flags := log.Writer(), log.Flags()
	log.SetFlags(0)
	log.SetOutput(l)
	logAt(logoru.Info, "启动服务 "+service+"，日志目录 "+dir)
	return func() {
		log.SetOutput(prior)
		log.SetFlags(flags)
		l.mu.Lock()
		defer l.mu.Unlock()
		l.file.Close()
	}, nil
}

type responseStatus struct {
	http.ResponseWriter
	code int
}

func (w *responseStatus) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *responseStatus) WriteHeader(code int) {
	if w.code != 0 {
		return
	}
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *responseStatus) Write(b []byte) (int, error) {
	if w.code == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}

func accessLog(c logConfig, api string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		_, tail, _ := strings.Cut(strings.TrimPrefix(path, api+"/"), "/")
		if !strings.HasPrefix(path, api+"/") || (!c.Health && tail == "health" && r.Method == "GET") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		var raw [8]byte
		rand.Read(raw[:])
		trace := hex.EncodeToString(raw[:])
		w.Header().Set("X-Request-ID", trace)
		status := &responseStatus{ResponseWriter: w}
		defer func() {
			failure := recover()
			if failure != nil && status.code == 0 {
				http.Error(status, "服务内部异常", 500)
			}
			if status.code == 0 {
				status.code = 200
			}
			// 路由由 Go 注册，表单、SQL 和用户传入的路径变量不进日志。
			msg := fmt.Sprintf("HTTP request=%s method=%q route=%q account=%q status=%d elapsed=%s", trace, r.Method, r.Pattern, common.Current(r).ID, status.code, time.Since(start).Round(time.Microsecond))
			if failure != nil {
				logAt(logoru.Error, msg+" panic")
				return
			}
			if status.code >= 400 {
				logAt(logoru.Warning, msg)
			} else {
				logAt(logoru.Info, msg)
			}
		}()
		next.ServeHTTP(status, r)
	})
}
