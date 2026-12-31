/**
 * [INPUT]: 测试传入的临时目录和 shared/samples 的工作流文件。
 * [OUTPUT]: WorkspaceFixture 为依赖完整任务图的用例显式准备 seed.json。
 * [POS]: 测试数据只写入临时目录。保留用例提供的自定义文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package testdb

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"pda-open-engine/shared/samples"
)

func WorkspaceFixture(t *testing.T, dir string) string {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(dir, "seed.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return dir
	}
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write(samples.PDG)
	if closeErr := f.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
