/**
 * [INPUT]: 当前项目下的专用配置、平台设密规则与系统随机源。
 * [OUTPUT]: 仅在 bin/starrocks-local 写入配置和变量。预发、生产的数据库密码单独生成并复用，保留开发凭据和 AI 模型变量。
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
	Admin    string           `json:"admin"`
	Alice    string           `json:"alice"`
	MySQL    string           `json:"mysql"`
	Root     string           `json:"mysqlRoot"`
	Redis    string           `json:"redis"`
	Star     string           `json:"starrocks"`
	StarRoot string           `json:"starrocksRoot"`
	Stages   stageCredentials `json:"-"`
}

type stageCredentials struct {
	MySQLPre  string `json:"mysqlPre"`
	MySQLProd string `json:"mysqlProd"`
	StarPre   string `json:"starrocksPre"`
	StarProd  string `json:"starrocksProd"`
}

// 已有凭据只读。禁止用新初始化的密码覆盖旧数据卷的登录信息。
func readCredentials(name string, target any, values ...*string) error {
	path := filepath.Join(local, name)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		for _, v := range values {
			var buf [18]byte
			rand.Read(buf[:])
			*v = hex.EncodeToString(buf[:])
		}
		raw, err = json.MarshalIndent(target, "", "  ")
		if err != nil {
			return err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(raw)
		closed := f.Close()
		if err != nil {
			return err
		}
		if closed != nil {
			return closed
		}
	} else if err != nil {
		return err
	}
	if json.Unmarshal(raw, target) != nil {
		return fmt.Errorf("本地联调凭据 %s 不可读", name)
	}
	valid := regexp.MustCompile("^[0-9a-f]{36}$")
	for _, v := range values {
		if !valid.MatchString(*v) {
			return fmt.Errorf("本地联调凭据不完整，请核对 %s 与联调卷", name)
		}
	}
	return nil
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
	if err = readCredentials("access.json", &c, &c.Admin, &c.Alice, &c.MySQL, &c.Root, &c.Redis, &c.Star, &c.StarRoot); err != nil {
		return c, err
	}
	s := &c.Stages
	if err = readCredentials("stage-access.json", s, &s.MySQLPre, &s.MySQLProd, &s.StarPre, &s.StarProd); err != nil {
		return c, err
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
	env += fmt.Sprintf("PDA_IT_MYSQL_PRE=%s\nPDA_IT_MYSQL_PROD=%s\nPDA_IT_SR_PRE=%s\nPDA_IT_SR_PROD=%s\n", s.MySQLPre, s.MySQLProd, s.StarPre, s.StarProd)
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
		case "PDA_AGENT_BASE_URL", "PDA_AGENT_MODEL", "PDA_AGENT_API_KEY", "PDA_AGENT_TOOL_CALLING":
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
