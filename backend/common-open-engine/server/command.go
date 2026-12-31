/**
 * [INPUT]: -config、-env 启动参数、服务列表、配置文件和可选的前端文件系统。
 * [OUTPUT]: Run 单独执行 -init-admin。其余模式安装日志，再进入服务、各库连接检查或默认执行端的 DLC 探针。
 * [POS]: 所有进程使用相同的日志生命周期。仅在最外层退出进程。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/logging"
)

func Run(id string, web fs.FS, services ...common.Service) {
	path := flag.String("config", "config.yaml", "配置文件路径")
	envPath := flag.String("env", "", "环境变量文件路径，默认读取配置文件同目录的 .env")
	check := flag.Bool("check-data", false, "检查数据连接后退出")
	probe := flag.String("check-dlc", "", "验证 pdg 或 pdq 的 DLC 提交与取数，默认离线")
	live := flag.Bool("live", false, "仅和 -check-dlc 一起使用，向已配置的真实引擎提交一次只读探针")
	initAdmin := flag.Bool("init-admin", false, "在本机终端首次设置 admin 密码并退出")
	flag.Parse()
	if *initAdmin {
		if *check || *probe != "" || *live || flag.NArg() != 0 {
			fmt.Fprintln(os.Stderr, "-init-admin 只能搭配 -config 或 -env，请勿传入密码参数")
			os.Exit(1)
		}
		if err := initializeAdmin(*path, *envPath, terminalPassword); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "已为 admin 设置初始密码。请按原配置启动服务。")
		return
	}
	if err := start(*path, *envPath, id, web, services, *check, *probe, *live); err != nil {
		os.Exit(1)
	}
}

func start(path, envPath, id string, web fs.FS, services []common.Service, check bool, probe string, live bool) (result error) {
	addr, c, err := load(path, envPath, id)
	if err != nil {
		log.Error().Err(err).Str("service", id).Msg("读取配置失败")
		return err
	}
	closeLog, err := logging.Setup(path, id, c.Logging)
	if err != nil {
		log.Error().Err(err).Str("service", id).Msg("初始化日志失败")
		return err
	}
	defer closeLog()
	defer func() {
		if result != nil {
			log.Error().Err(result).Msg("服务退出")
		} else {
			log.Info().Msg("服务已停止")
		}
	}()
	if probe != "" || live {
		if check || (probe != "pdg" && probe != "pdq") {
			return errors.New("请单独指定 -check-dlc pdg 或 -check-dlc pdq")
		}
		return checkDLC(c.Execution.ForStage(c.Execution.PDG.Runtime), probe, live)
	}
	return run(path, addr, c, web, services, check)
}

func checkDLC(cfg execution.Config, module string, live bool) error {
	o := cfg.PDG.DLC
	if module == "pdq" {
		o = cfg.PDQ.DLC
	}
	mode := "离线"
	if live {
		mode = "真实引擎"
	}
	probe := log.With().Str("module", module).Str("mode", mode).Logger()
	probe.Info().Str("task_type", o.TaskType).Msg("DLC 联调")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	err := execution.ProbeDLC(ctx, o, live, func(e execution.Event) {
		probe.Info().Str("task_id", e.TaskID).Str("batch_id", e.BatchID).
			Str("cloud_request_id", e.RequestID).Msg(e.Message)
	})
	if err != nil {
		return err
	}
	probe.Info().Int("pda_probe", 1).Msg("DLC 验证通过")
	return nil
}
