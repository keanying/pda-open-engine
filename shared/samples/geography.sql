/**
 * [INPUT]: 门票明细、退款、售票点到景区的异码映射、行政归属和城市目标。
 * [OUTPUT]: 生成跨景区重复买家、缺退款和城市目标的五张 SQLite 表。
 * [POS]: 仅供指标执行、HTTP 和浏览器测试共用。应用启动不装载。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
CREATE TABLE ticket(poi TEXT,buyer TEXT,cents INTEGER);
CREATE TABLE returned(scenic TEXT,cents INTEGER);
CREATE TABLE codes(poi TEXT,scenic TEXT);
CREATE TABLE region(scenic TEXT,city TEXT,province TEXT);
CREATE TABLE target(city TEXT,amount INTEGER);
INSERT INTO region VALUES('A','贵阳','贵州'),('B','贵阳','贵州'),('C','安顺','贵州'),('D','昆明','云南');
INSERT INTO codes VALUES('001','A'),('002','A'),('003','B'),('004','C'),('005','D');
INSERT INTO ticket VALUES('001','U1',10000),('002','U2',5000),('003','U1',7000),('004','U1',3000),('004','U3',5000),('005','U1',4000);
INSERT INTO returned VALUES('A',2000),('C',500),('D',1000);
INSERT INTO target VALUES('贵阳',30000),('安顺',20000),('昆明',9000);
