/**
 * [INPUT]: 本目录的 Compose 拓扑、样本表、共享景区数据和正式结果表脚本。
 * [OUTPUT]: 启动隔离的联调容器，核验执行节点，首次装载对账样本并授权指标账号。
 * [POS]: 从项目根目录手动运行。只向本项目容器内的客户端发送初始化语句，服务启动不依赖此命令。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

func compose(ctx context.Context, args ...string) *exec.Cmd {
	base := []string{"compose", "--project-name", "pda-starrocks-local", "--env-file", local + "docker.env", "-f", kit + "compose.yaml"}
	return exec.CommandContext(ctx, "docker", append(base, args...)...)
}

func main() {
	log.SetFlags(0)
	prepare := flag.Bool("prepare", false, "仅准备本机配置")
	reload := flag.Bool("seed", false, "按主键重写联调样本。默认只装载空表组")
	flag.Parse()
	c, err := settings()
	if err != nil {
		log.Fatal(err)
	}
	if *prepare {
		return
	}
	ctx := context.Background()
	start := compose(ctx, "up", "-d", "--wait", "--wait-timeout", "150")
	start.Stdout, start.Stderr = os.Stdout, os.Stderr
	if err = start.Run(); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	if err = initMetadata(ctx, c); err != nil {
		log.Fatal(err)
	}
	if err = seed(ctx, c, *reload); err != nil {
		log.Fatal(err)
	}
	fmt.Println("StarRocks 样本与结果表已就绪。使用 bin/starrocks-local/config.yaml 启动主入口。")
}

// 通过标准输入传入初始化脚本，避免 Windows 目录挂载依赖。
func initMetadata(ctx context.Context, c credentials) error {
	script, err := os.ReadFile(kit + "mysql.sql")
	if err != nil {
		return err
	}
	cmd := compose(ctx, "exec", "-T", "-e", "MYSQL_PWD", "mysql", "mysql", "-uroot")
	cmd.Env = append(os.Environ(), "MYSQL_PWD="+c.Root)
	cmd.Stdin = bytes.NewReader(script)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// 只在指定容器内连接 127.0.0.1，禁止向宿主机同端口的其他数据库授予权限。
func rootSQL(ctx context.Context, password, sql string) (string, error) {
	cmd := compose(ctx, "exec", "-T", "-e", "MYSQL_PWD", "starrocks", "mysql", "-h127.0.0.1", "-P9030", "-uroot", "-B", "--default-character-set=utf8mb4")
	cmd.Env = append(os.Environ(), "MYSQL_PWD="+password)
	cmd.Stdin = strings.NewReader(sql)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// SHOW BACKENDS 的回收标记也是布尔值。只读取 Alive 列。
func backendVersion(info string) string {
	lines := strings.Split(strings.TrimSpace(info), "\n")
	if len(lines) < 4 {
		return ""
	}
	alive := slices.Index(strings.Split(lines[2], "\t"), "Alive")
	if alive < 0 {
		return ""
	}
	for _, line := range lines[3:] {
		cols := strings.Split(line, "\t")
		if alive < len(cols) && strings.EqualFold(cols[alive], "true") {
			return lines[1]
		}
	}
	return ""
}

func ready(ctx context.Context, c credentials) error {
	var last error
	for ctx.Err() == nil {
		const check = "SELECT current_version(); SHOW BACKENDS;"
		info, err := rootSQL(ctx, c.StarRoot, check)
		if err != nil && strings.Contains(err.Error(), "Access denied") {
			if _, err = rootSQL(ctx, "", "SELECT current_version();"); err == nil {
				if _, err = rootSQL(ctx, "", "SET PASSWORD = PASSWORD('"+c.StarRoot+"');"); err != nil {
					return errors.New("联调实例首次设置 StarRocks 管理密码失败")
				}
				info, err = rootSQL(ctx, c.StarRoot, check)
			}
		}
		last = err
		if version := backendVersion(info); err == nil && version != "" {
			fmt.Println("StarRocks", version, "执行节点在线")
			return nil
		}
		if err != nil && !strings.Contains(err.Error(), "2002") && !strings.Contains(err.Error(), "2003") {
			return err
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("StarRocks 执行节点未就绪，请核对容器日志 %v", last)
}

const useDB = "USE pda_sr_analytics;\n"

func seed(ctx context.Context, c credentials, reload bool) error {
	if err := ready(ctx, c); err != nil {
		return err
	}
	if _, err := rootSQL(ctx, c.StarRoot, "CREATE DATABASE IF NOT EXISTS pda_sr_analytics;"); err != nil {
		return err
	}
	for _, file := range []string{kit + "sources.sql", "docs/指标结果表.sql"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err = rootSQL(ctx, c.StarRoot, useDB+string(raw)); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	for file, tables := range map[string][]string{
		"shared/samples/geography.sql": {"ticket", "returned", "codes", "region", "target"},
		kit + "calendar.sql":           {"day_trade", "month_plan"},
	} {
		if err := loadSamples(ctx, c, reload, file, tables); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	const user = "'pda_metric'@'%'"
	if _, err := rootSQL(ctx, c.StarRoot, "CREATE USER IF NOT EXISTS "+user+" IDENTIFIED BY '"+c.Star+"';"); err != nil {
		return errors.New("创建 StarRocks 联调账号失败")
	}
	_, err := rootSQL(ctx, c.StarRoot,
		"GRANT SELECT ON ALL TABLES IN DATABASE pda_sr_analytics TO USER "+user+";"+
			"GRANT INSERT, DELETE ON TABLE pda_sr_analytics.src_opr_pdt_result_f TO USER "+user+";")
	return err
}

// 空表组才自动装载。按组保护用户追加的样本和故障复现场景。
func loadSamples(ctx context.Context, c credentials, reload bool, file string, tables []string) error {
	if !reload {
		var checks []string
		for _, table := range tables {
			checks = append(checks, "SELECT COUNT(*) AS n FROM "+table)
		}
		counts, err := rootSQL(ctx, c.StarRoot, useDB+strings.Join(checks, " UNION ALL ")+";")
		if err != nil {
			return err
		}
		if counts != "n\n"+strings.Repeat("0\n", len(tables)) {
			fmt.Println("保留已有样本", file)
			return nil
		}
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	// 景区数据复用 SQLite 样本行，表定义由 StarRocks 脚本提供。
	_, rows, ok := strings.Cut(string(raw), "INSERT INTO ")
	if !ok {
		return errors.New("缺少样本行")
	}
	_, err = rootSQL(ctx, c.StarRoot, useDB+"INSERT INTO "+rows)
	return err
}
