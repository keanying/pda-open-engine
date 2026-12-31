/**
 * [INPUT]: 平台账号的 hash_env、进程或文件变量、用户输入的初始密码。
 * [OUTPUT]: CheckPasswords 在连接前校验预置哈希。InitialPassword 统一校验并生成 bcrypt 哈希。
 * [POS]: PDS 建号接口与本机首次设密命令共用密码规则。此层不写文件或账号表。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const AdminHashEnv = "PDA_ADMIN_HASH"

var bcryptFormat = regexp.MustCompile(`^\$2[aby]\$[0-9]{2}\$[./A-Za-z0-9]{53}$`)

func (c Config) CheckPasswords() error {
	if c.Mode != "platform" {
		return nil
	}
	for _, u := range c.Users {
		hash := []byte(c.Env.Get(u.HashEnv))
		cost, err := bcrypt.Cost(hash)
		if err != nil || cost < 10 || cost > 16 || !bcryptFormat.Match(hash) {
			if len(hash) == 0 && u.ID == "admin" && u.HashEnv == AdminHashEnv {
				return errors.New("未配置 PDA_ADMIN_HASH，请先在本机终端运行 -init-admin 设置管理员密码")
			}
			return fmt.Errorf("请为平台账号 %s 设置有效的 bcrypt 哈希环境变量 %s", u.ID, u.HashEnv)
		}
	}
	return nil
}

func InitialPassword(password []byte) ([]byte, error) {
	if !utf8.Valid(password) || utf8.RuneCount(bytes.TrimSpace(password)) < 8 || len(password) > 72 {
		return nil, errors.New("初始密码至少 8 个字符，最多 72 个字节")
	}
	return bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
}
