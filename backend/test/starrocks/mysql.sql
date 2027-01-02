-- [INPUT]: MySQL 官方镜像首次建库时创建的 pda_it 与 pda_sr 公共库。
-- [OUTPUT]: 开发沿用原账号。预发和生产使用各自的账号。每个独立账号只允许迁移和读写本环境。
-- [POS]: 由工具在 MySQL 就绪后重复执行，平台启动后自行迁移结构。
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
CREATE DATABASE IF NOT EXISTS pda_sr_dev DEFAULT CHARACTER SET utf8mb4;
GRANT ALL ON pda_sr_dev.* TO 'pda_it'@'%';
CREATE DATABASE IF NOT EXISTS pda_sr_pre DEFAULT CHARACTER SET utf8mb4;
CREATE DATABASE IF NOT EXISTS pda_sr_prod DEFAULT CHARACTER SET utf8mb4;
CREATE USER IF NOT EXISTS 'pda_it_pre'@'%' IDENTIFIED BY '${PDA_IT_MYSQL_PRE}';
CREATE USER IF NOT EXISTS 'pda_it_prod'@'%' IDENTIFIED BY '${PDA_IT_MYSQL_PROD}';
GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, ALTER, INDEX ON pda_sr_pre.* TO 'pda_it_pre'@'%';
GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, ALTER, INDEX ON pda_sr_prod.* TO 'pda_it_prod'@'%';
