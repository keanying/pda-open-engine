/**
 * [INPUT]: 根配置副本、临时变量文件、隔离的终端输入与进程变量。
 * [OUTPUT]: 验证空库默认不导入旧文件、平台账号、首次密钥写入、重复保护、密码校验与连接前拦截。
 * [POS]: 只在测试目录初始化。复用配置加载与登录密码校验。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"pda-open-engine/backend/common-open-engine/auth"
	settings "pda-open-engine/backend/common-open-engine/config"
)

func adminConfig(t *testing.T, data string) string {
	t.Helper()
	t.Setenv(auth.AdminHashEnv, "")
	if err := os.Unsetenv(auth.AdminHashEnv); err != nil {
		t.Fatal(err)
	}
	path := testConfigPath(t, data)
	cfg, err := readConfig(path)
	if err != nil || cfg.Identity.Mode != "platform" || len(cfg.Identity.Users) != 1 || cfg.Identity.Users[0].ID != "admin" || len(cfg.Identity.Catalogs) != 0 || cfg.Services["pdg"].ImportLegacy {
		t.Fatal("默认应只配置平台管理员，业务目录为空且不自动导入旧文件", err)
	}
	if err := run(path, "", cfg, nil, nil, false); err == nil || !strings.Contains(err.Error(), "-init-admin") {
		t.Fatal("管理员未设密码必须在连接前失败", err)
	}
	return path
}

func TestInitAdmin(t *testing.T) {
	const original = "MYSQL_DATABASE=kept\r\n# PDA_ADMIN_HASH="
	path := adminConfig(t, original)
	password := "本机初始化 test 123$"
	read := func(string) ([]byte, error) { return []byte(password), nil }
	for _, name := range []string{"", filepath.Join(filepath.Dir(path), "custom.env")} {
		if err := initializeAdmin(path, name, read); err != nil {
			t.Fatal(err)
		}
		env, err := settings.Load(path, name)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := readConfig(path)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Identity.Env = env
		if err := cfg.Identity.CheckPasswords(); err != nil {
			t.Fatal(err)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(env.Get(auth.AdminHashEnv)), []byte(password)); err != nil {
			t.Fatal(err)
		}
		if name == "" {
			name = filepath.Join(filepath.Dir(path), ".env")
		}
		before, err := os.ReadFile(name)
		if err != nil || bytes.Contains(before, []byte(password)) || (filepath.Base(name) == ".env" && !bytes.HasPrefix(before, []byte(original))) {
			t.Fatal("必须保留原文且只写入哈希")
		}
		if err := initializeAdmin(path, name, read); err == nil {
			t.Fatal("拒绝二次初始化")
		}
		after, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("二次初始化改变了变量文件")
		}
	}
}

func TestInitAdminAbort(t *testing.T) {
	const data = "MYSQL_DATABASE=keep"
	path := adminConfig(t, data)
	target := filepath.Join(filepath.Dir(path), ".env")
	for _, passwords := range [][]string{{"short", "short"}, {"password01", "password02"}, {strings.Repeat("中", 25), strings.Repeat("中", 25)}, {"read-error"}} {
		read := func(string) ([]byte, error) {
			if len(passwords) == 0 {
				return nil, errors.New("终端中断")
			}
			password := passwords[0]
			passwords = passwords[1:]
			return []byte(password), nil
		}
		if err := initializeAdmin(path, "", read); err == nil {
			t.Fatal("应拒绝无效输入")
		}
		if v, err := os.ReadFile(target); err != nil || string(v) != data {
			t.Fatal("失败后配置被修改")
		}
	}
	for _, value := range []string{"", "bad", "export PDA_ADMIN_HASH=", "PDA_ADMIN_HASH='existing'"} {
		tc := data + "\n" + value
		if err := os.WriteFile(target, []byte(tc), 0600); err != nil {
			t.Fatal(err)
		}
		if value == "" {
			t.Setenv(auth.AdminHashEnv, "")
		} else if err := os.Unsetenv(auth.AdminHashEnv); err != nil {
			t.Fatal(err)
		}
		if err := initializeAdmin(path, "", func(string) ([]byte, error) { t.Fatal("应在输入前拒绝"); return nil, nil }); err == nil {
			t.Fatal("不允许覆盖现有配置")
		}
		if v, err := os.ReadFile(target); err != nil || string(v) != tc {
			t.Fatal("配置被覆盖")
		}
	}
}
