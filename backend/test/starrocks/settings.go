/**
 * [INPUT]: 当前项目下的专用配置、平台设密规则与系统随机源。
 * [OUTPUT]: 仅在 bin/starrocks-local 写入本机密码、配置和环境变量。重复启动复用同一组凭据。保留本机 AI 模型变量。
 * [POS]: 联调命令的本机配置边界。服务与容器分别读取所需变量，不读取根目录的 .env。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
)

const local = "bin/starrocks-local/"
const kit = "backend/test/starrocks/"

type credentials struct {
	Admin    string `json:"admin"`
	Alice    string `json:"alice"`
	MySQL    string `json:"mysql"`
	Root     string `json:"mysqlRoot"`
	Redis    string `json:"redis"`
	Star     string `json:"starrocks"`
	StarRoot string `json:"starrocksRoot"`
}

func settings() (credentials, error) {
	var c credentials
	template, err := os.ReadFile(kit + "config.yaml")
	if err != nil {
		return c, fmt.Errorf("请从项目根目录执行: %w", err)
	}
	if err = os.MkdirAll(local, 0700); err != nil {
		return c, err
	}
	path := filepath.Join(local, "access.json")
	raw, err := os.ReadFile(path)
	values := []*string{&c.Admin, &c.Alice, &c.MySQL, &c.Root, &c.Redis, &c.Star, &c.StarRoot}
	if errors.Is(err, os.ErrNotExist) {
		for _, v := range values {
			var buf [18]byte
			rand.Read(buf[:])
			*v = hex.EncodeToString(buf[:])
		}
		raw, err = json.MarshalIndent(c, "", "  ")
		if err != nil {
			return c, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return c, err
		}
		_, err = f.Write(raw)
		closed := f.Close()
		if err != nil {
			return c, err
		}
		if closed != nil {
			return c, closed
		}
	} else if err != nil {
		return c, err
	}
	if json.Unmarshal(raw, &c) != nil {
		return c, errors.New("本地联调凭据不可读")
	}
	valid := regexp.MustCompile("^[0-9a-f]{36}$")
	for _, v := range values {
		if !valid.MatchString(*v) {
			return c, errors.New("本地联调凭据不完整，请核对 access.json 与联调卷")
		}
	}
	admin, err := auth.InitialPassword([]byte(c.Admin))
	if err != nil {
		return c, err
	}
	alice, err := auth.InitialPassword([]byte(c.Alice))
	if err != nil {
		return c, err
	}
	env := fmt.Sprintf("PDA_IT_ADMIN_HASH='%s'\nPDA_IT_ALICE_HASH='%s'\nPDA_IT_MYSQL=%s\nPDA_IT_REDIS=%s\nPDA_IT_SR=%s\n", admin, alice, c.MySQL, c.Redis, c.Star)
	// 只保留模型的三项可选配置。联调账号与数据库凭据由本工具重新生成。
	prior, err := os.ReadFile(local + ".env")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return c, err
	}
	for line := range strings.Lines(string(prior)) {
		line = strings.TrimSpace(line)
		key, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "PDA_AGENT_BASE_URL", "PDA_AGENT_MODEL", "PDA_AGENT_API_KEY":
			env += line + "\n"
		}
	}
	db := fmt.Sprintf("PDA_IT_MYSQL_ROOT=%s\nPDA_IT_MYSQL=%s\nPDA_IT_REDIS=%s\nPDA_IT_SR_ROOT=%s\n", c.Root, c.MySQL, c.Redis, c.StarRoot)
	for name, content := range map[string]string{"config.yaml": string(template), ".env": env, "docker.env": db} {
		if err = os.WriteFile(local+name, []byte(content), 0600); err != nil {
			return c, err
		}
	}
	return c, nil
}
