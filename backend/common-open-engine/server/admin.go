/**
 * [INPUT]: 平台登录配置、指定的变量文件、终端两次不回显的密码输入。
 * [OUTPUT]: initializeAdmin 只为默认 admin 追加未定义的密码哈希。已有变量、非平台配置和输入异常均拒绝写入。
 * [POS]: 独立启动分支。复用配置解析和 PDS 密码规则，不连接数据库，不启动服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"golang.org/x/term"

	"pda-open-engine/backend/common-open-engine/auth"
	settings "pda-open-engine/backend/common-open-engine/config"
)

func terminalPassword(prompt string) ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, errors.New("请在交互式终端运行 -init-admin，不能从管道或文件读取密码")
	}
	fmt.Fprint(os.Stderr, prompt)
	p, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	return p, err
}

func initializeAdmin(path, envPath string, read func(string) ([]byte, error)) error {
	c, err := readConfig(path)
	if err != nil {
		return err
	}
	if c.Identity.Mode != "platform" || !slices.ContainsFunc(c.Identity.Users, func(u auth.Account) bool {
		return u.ID == "admin" && u.HashEnv == auth.AdminHashEnv && slices.Contains(u.Roles, "superadmin")
	}) {
		return errors.New("-init-admin 要求平台登录，且预置超级管理员 admin 使用 PDA_ADMIN_HASH")
	}
	if envPath == "" {
		envPath = filepath.Join(filepath.Dir(path), ".env")
	}
	if err := checkAdminFile(path, envPath); err != nil {
		return err
	}

	password, err := read("输入 admin 初始密码（至少 8 个字符） ")
	defer clear(password)
	if err != nil {
		return err
	}
	confirm, err := read("再次输入密码 ")
	defer clear(confirm)
	if err != nil {
		return err
	}
	if !bytes.Equal(password, confirm) {
		return errors.New("两次输入的密码不同")
	}
	hash, err := auth.InitialPassword(password)
	if err != nil {
		return err
	}
	// 同一变量文件只允许一次初始化。保留已有文件、权限、注释和连接配置。
	lock, err := os.OpenFile(envPath+".init-admin.lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("无法独占初始化文件: %w", err)
	}
	defer os.Remove(lock.Name())
	defer lock.Close()
	if err := checkAdminFile(path, envPath); err != nil {
		return err
	}
	file, err := os.OpenFile(envPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(file, "\n%s='%s'\n", auth.AdminHashEnv, hash)
	return errors.Join(err, file.Close())
}

func checkAdminFile(path, envPath string) error {
	if info, err := os.Lstat(envPath); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("请指定普通的环境变量文件")
		}
		env, err := settings.Load(path, envPath)
		if err != nil {
			return err
		}
		if env.Defined(auth.AdminHashEnv) {
			return errors.New("文件或进程已定义 PDA_ADMIN_HASH，保留原值。空行赋值请先注释")
		}
	} else if !os.IsNotExist(err) {
		return err
	} else if _, exists := os.LookupEnv(auth.AdminHashEnv); exists {
		return errors.New("进程已定义 PDA_ADMIN_HASH，保留原值")
	}
	return nil
}
