/**
 * [INPUT]: server.Service 提供子路由，registerSQL 接入编辑辅助接口。
 * [OUTPUT]: Service 声明即席分析模块并注册 SQL 词表和格式化。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import "github.com/keanying/pda-open-engine/pda-open-engine-app/server"

func Service() server.Service {
	return server.Service{ID: "pdq", Name: "即席分析", Register: registerSQL}
}
