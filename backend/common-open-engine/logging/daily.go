/**
 * [INPUT]: 配置目录、服务标识和本机日期。
 * [OUTPUT]: 按日追加 zerolog 事件，关闭后拒绝写入。
 * [POS]: 只负责文件生命周期。控制台与日志级别由 logger.go 配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package logging

import (
	"os"
	"path/filepath"
	"sync"
	"time"
)

type dailyFile struct {
	mu                sync.Mutex
	dir, service, day string
	file              *os.File
}

func (d *dailyFile) rotate(now time.Time) error {
	day := now.Format(time.DateOnly)
	if d.day == day && d.file != nil {
		return nil
	}
	path := filepath.Join(d.dir, d.service+"-"+day+".log")
	next, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	prev := d.file
	d.file, d.day = next, day
	if prev != nil {
		return prev.Close()
	}
	return nil
}

func (d *dailyFile) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.file == nil {
		return 0, os.ErrClosed
	}
	if err := d.rotate(time.Now()); err != nil {
		return 0, err
	}
	return d.file.Write(p)
}

func (d *dailyFile) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.file = nil
	return err
}
