-- [INPUT]: MySQL 官方镜像首次建库时创建的 pda_it 与 pda_sr 公共库。
-- [OUTPUT]: 新建开发环境元数据库。仅追加该库的迁移和业务权限。
-- [POS]: 由工具在 MySQL 就绪后重复执行，平台启动后自行迁移结构。
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
CREATE DATABASE IF NOT EXISTS pda_sr_dev DEFAULT CHARACTER SET utf8mb4;
GRANT ALL ON pda_sr_dev.* TO 'pda_it'@'%';
