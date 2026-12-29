/**
 * [INPUT]: 临时变量文件、进程变量与 YAML 字段引用。
 * [OUTPUT]: 验证来源优先级、格式、单次解析、旧变量和凭据脱敏。
 * [POS]: 通过测试映射覆盖公共配置层。测试不读取本机 .env。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEnv(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestEnvironmentSources(t *testing.T) {
	dir := t.TempDir()
	yaml := filepath.Join(dir, "config.yaml")
	if _, err := Load(yaml, ""); err != nil {
		t.Fatal("未提供默认文件时应能启动", err)
	}
	pre := filepath.Join(dir, ".env.pre")
	if _, err := Load(yaml, pre); err == nil || !strings.Contains(err.Error(), ".env.pre") {
		t.Fatal("显式路径不存在时应报错")
	}
	writeEnv(t, filepath.Join(dir, ".env"), "\uFEFF# 本机\r\nexport PDA_TEST_ONLY_DOTENV = dev\r\nPDA_TEST_OTHER=private\r\n")
	writeEnv(t, pre, "PDA_TEST_ONLY_DOTENV=pre\nMYSQL_PASSWORD=file-only\n")
	local, err := Load(yaml, "")
	if err != nil || local.Get("PDA_TEST_ONLY_DOTENV") != "dev" {
		t.Fatal("未读取 YAML 同目录的 .env", err)
	}
	selected, err := Load(yaml, pre)
	if err != nil || selected.Get("PDA_TEST_ONLY_DOTENV") != "pre" || selected.Get("PDA_TEST_OTHER") != "" {
		t.Fatal("显式文件不得合并默认文件", err)
	}
	if _, ok := os.LookupEnv("PDA_TEST_ONLY_DOTENV"); ok {
		t.Fatal("变量泄漏到进程环境")
	}
	if strings.Contains(fmt.Sprintf("%+v", selected), "file-only") {
		t.Fatal("打印环境泄漏变量值")
	}
	t.Setenv("PDA_MYSQL_PASSWORD", "old-process")
	t.Setenv("MYSQL_PASSWORD", "")
	if err := os.Unsetenv("MYSQL_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	if selected.Get("MYSQL_PASSWORD") != "old-process" {
		t.Fatal("旧版进程密码应优先于文件")
	}
	for _, v := range []string{"new-process", ""} {
		t.Setenv("MYSQL_PASSWORD", v)
		if selected.Get("MYSQL_PASSWORD") != v {
			t.Fatal("进程显式设置的新变量优先，包括空值")
		}
	}
}

func TestEnvironmentValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	writeEnv(t, path, "PDA_TEST_RAW=abc#123=a$b # 备注\n"+
		"PDA_TEST_QUOTED='  #$x=\\path  ' # 保留空格\n"+
		"PDA_TEST_DOUBLE=\"a\\\"b\\\\c\"\nPDA_TEST_BLANK= # 可空\n"+
		"PDA_TEST_LITERAL='${PDA_TEST_RAW}'\nPDA_TEST_HASH=#abc\n")
	env, err := Load("", path)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"PDA_TEST_RAW": "abc#123=a$b", "PDA_TEST_QUOTED": "  #$x=\\path  ",
		"PDA_TEST_DOUBLE": "a\"b\\c", "PDA_TEST_BLANK": "", "PDA_TEST_HASH": "#abc",
	} {
		if env.Get(key) != want {
			t.Errorf("%s 解析错误", key)
		}
	}
	v, fallback, plain := "${PDA_TEST_LITERAL}", "${PDA_TEST_BLANK:-localhost:3306}", "test"
	if err := env.Expand(&v, &fallback, &plain); err != nil || v != "${PDA_TEST_RAW}" || fallback != "localhost:3306" || plain != "test" {
		t.Fatal("展开应限于整字段且仅执行一次", err)
	}
}

func TestInvalidEnvironmentRedactsValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	for _, line := range []string{"private-value", "KEY='private-value", "KEY=\"private-value\" trailing", "KEY=private-value\x00", "KEY=private-value\nKEY=private-value"} {
		writeEnv(t, path, "# 测试\n"+line)
		_, err := Load("", path)
		if err == nil || !strings.Contains(err.Error(), "行") || strings.Contains(err.Error(), "private-value") {
			t.Fatal("错误应包含行号且不能带原文")
		}
	}
}

func TestPasswordReference(t *testing.T) {
	var env Environment
	t.Setenv("PDA_TEST_USR_PW", "")
	if _, err := env.Password("${PDA_TEST_USR_PW}", "", false); err == nil || !strings.Contains(err.Error(), "PDA_TEST_USR_PW") {
		t.Fatal("缺少必填密码时应提示变量名")
	}
	for _, ref := range []string{"private-value", "${PDA_TEST_USR_PW:-private-value}", "${invalid-private-value}", "${PDA_TEST_USR_PW"} {
		if _, err := env.Password(ref, "", false); err == nil || strings.Contains(err.Error(), "private-value") {
			t.Fatal("不接受明文、非空默认值或无效引用，错误不得回显原文")
		}
	}
	if _, err := env.Password("${PDA_TEST_USR_PW}", "LEGACY", false); err == nil {
		t.Fatal("不能同时指定新旧字段")
	}
	if v, err := env.Password("${PDA_TEST_USR_PW:-}", "", false); v != "" || err != nil {
		t.Fatal("可选密码允许留空", err)
	}
	t.Setenv("PDA_TEST_USR_PW", "custom-secret")
	if v, err := env.Password("", "PDA_TEST_USR_PW", false); err != nil || v != "custom-secret" {
		t.Fatal("旧 password_env 应保留", err)
	}
}
