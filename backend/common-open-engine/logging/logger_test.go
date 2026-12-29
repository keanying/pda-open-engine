/**
 * [INPUT]: 临时目录、内存控制台、标准库和并发事件。
 * [OUTPUT]: 验证 JSON 行、任务终态级别、双写、轮换和资源回收。
 * [POS]: 约束进程日志配置。退出测试时归还全局日志。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package logging

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	stdlog "log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog/log"
)

func entries(t *testing.T, dir string) []map[string]any {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "pdg-*.log"))
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	var rows []map[string]any
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
			var m map[string]any
			if err := json.Unmarshal(line, &m); err != nil {
				t.Fatal(err, string(line))
			}
			if m["service"] != "pdg" || m["time"] == nil || m["level"] == nil {
				t.Fatal(m)
			}
			rows = append(rows, m)
		}
	}
	return rows
}

func TestConsoleAndJSON(t *testing.T) {
	dir := t.TempDir()
	out := new(bytes.Buffer)
	before, flags := stdlog.Writer(), stdlog.Flags()
	closeLog, err := setup(filepath.Join(dir, "config.yaml"), "pdg", Config{}, out)
	if err != nil {
		t.Fatal(err)
	}
	stdlog.Print("第三方日志")
	log.Debug().Msg("调试")
	log.Warn().Int("attempt", 2).Msg("重试\n节点")
	closeLog()
	if before != stdlog.Writer() || flags != stdlog.Flags() {
		t.Fatal("未恢复标准库日志")
	}
	data := out.String()
	if !strings.Contains(data, "第三方日志") || !strings.Contains(data, "重试") || strings.Contains(data, "\x1b") || strings.Contains(data, "调试") {
		t.Fatal(data)
	}
	rows := entries(t, filepath.Join(dir, "logs"))
	if len(rows) != 3 || rows[0]["message"] != "启动服务" || rows[1]["source"] != "stdlib" || rows[2]["message"] != "重试\n节点" || rows[2]["attempt"] != float64(2) || rows[2]["level"] != "warn" {
		t.Fatal(rows)
	}
}

func TestLevelAndConcurrentAppend(t *testing.T) {
	dir := t.TempDir()
	out := new(bytes.Buffer)
	if cleanup, err := setup("config.yaml", "pdg", Config{Directory: dir, Level: "unknown"}, out); err == nil {
		cleanup()
		t.Fatal("应拒绝未知级别")
	}
	for pass := 0; pass < 2; pass++ {
		closeLog, err := setup("config.yaml", "pdg", Config{Directory: dir, Level: "error"}, out)
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for i := 0; i < 32; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				log.Error().Str("id", fmt.Sprintf("%d-%d", pass, i)).Msg("记录异常")
			}()
		}
		wg.Wait()
		closeLog()
	}
	rows := entries(t, dir)
	ids := map[any]bool{}
	for _, row := range rows {
		ids[row["id"]] = true
	}
	if len(rows) != 64 || len(ids) != 64 || strings.Count(out.String(), "记录异常") != 64 || strings.Contains(out.String(), "启动服务") {
		t.Fatal(len(rows), len(ids), out.String())
	}
}

func TestDailyRotation(t *testing.T) {
	d := dailyFile{dir: t.TempDir(), service: "pdg"}
	if err := d.rotate(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	prev := d.file
	if _, err := d.Write([]byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	if d.day == "2000-01-01" || d.file == prev {
		t.Fatal("未切换到当日文件")
	}
	if _, err := prev.Write([]byte("x")); !errors.Is(err, os.ErrClosed) {
		t.Fatal("未关闭旧文件", err)
	}
	raw, err := os.ReadFile(d.file.Name())
	if err != nil || string(raw) != "{}\n" {
		t.Fatal(err, string(raw))
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write(nil); !errors.Is(err, os.ErrClosed) {
		t.Fatal("关闭后不应打开文件")
	}
}

func TestOutcome(t *testing.T) {
	dir := t.TempDir()
	cleanup, err := setup("config.yaml", "pdg", Config{Directory: dir, Level: "warn"}, new(bytes.Buffer))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	for _, state := range []string{"success", "canceled", "stopped", "failed", "unknown"} {
		Outcome(state).Msg("任务结束")
	}
	rows := entries(t, dir)
	levels := map[string]string{"failed": "error", "unknown": "warn"}
	if len(rows) != len(levels) {
		t.Fatal(rows)
	}
	for _, row := range rows {
		key := row["status"].(string)
		if row["level"] != levels[key] {
			t.Fatal(row)
		}
		delete(levels, key)
	}
}
