/**
 * [INPUT]: _cases 下的 Go 用例、overlay.json、根配置、各测试实例、显式 StarRocks 联调开关与临时 Redis 地址、环境模板和仓库内的被测包。
 * [OUTPUT]: go test ./... 校验目录映射，再用 Go 原生测试工具执行包内用例。
 * [POS]: 仅测试进程使用。映射隐藏本入口，保证子进程只执行一次。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 同一次遍历登记测试输入，并检查用例没有落在业务目录。
func casePaths(t *testing.T, root fs.FS) map[string]string {
	t.Helper()
	const cases = "backend/test/_cases/"
	const entry = "backend/test/suite_test.go"
	want := map[string]string{entry: ""}
	for _, dir := range []string{"backend", "shared", "config.yaml", ".env.example", "go.mod", "go.sum"} {
		err := fs.WalkDir(root, dir, func(path string, item fs.DirEntry, err error) error {
			if err != nil || item.IsDir() {
				return err
			}
			if strings.HasSuffix(path, "_test.go") && path != entry {
				rel, ok := strings.CutPrefix(path, cases)
				if !ok {
					t.Errorf("测试文件应移入 %s：%s", cases, path)
				} else {
					want["backend/"+rel] = path
				}
			}
			// 外层 go test 缓存也要感知子进程使用的源码、配置和样例变化。
			switch filepath.Ext(path) {
			case ".go", ".sql", ".json", ".yaml", ".example", ".mod", ".sum":
				_, err = fs.Stat(root, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return want
}

func TestBackend(t *testing.T) {
	raw, err := os.ReadFile("overlay.json")
	if err != nil {
		t.Fatal(err)
	}
	var overlay struct{ Replace map[string]string }
	if err = json.Unmarshal(raw, &overlay); err != nil {
		t.Fatal(err)
	}

	root := filepath.Join("..", "..")
	want := casePaths(t, os.DirFS(root))
	if len(want) == 1 || !maps.Equal(overlay.Replace, want) {
		t.Fatal("请按 _cases 下的实际用例更新 backend/test/overlay.json")
	}

	for _, name := range []string{"PDA_TEST_STARROCKS_LOCAL", "PDA_TEST_REDIS_ADDR", "PDA_TEST_REDIS_PASSWORD", "PDA_TEST_MYSQL_ADDR", "PDA_TEST_MYSQL_DATABASE", "PDA_TEST_PDG_DATABASE", "PDA_TEST_PDS_DATABASE", "PDA_TEST_SCHEMA_PREFIX", "PDA_TEST_MYSQL_PASSWORD",
		"PDA_TEST_MYSQL_ADDR_DEV", "PDA_TEST_MYSQL_ADDR_PRE", "PDA_TEST_MYSQL_ADDR_PROD",
		"PDA_TEST_MYSQL_PASSWORD_DEV", "PDA_TEST_MYSQL_PASSWORD_PRE", "PDA_TEST_MYSQL_PASSWORD_PROD"} {
		os.LookupEnv(name)
	}

	args := []string{"test", "-overlay", "backend/test/overlay.json", "-count=1"}
	if testing.Verbose() {
		args = append(args, "-v")
	}
	if testing.Short() {
		args = append(args, "-short")
	}
	cmd := exec.Command("go", append(args, "./backend/...")...)
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
