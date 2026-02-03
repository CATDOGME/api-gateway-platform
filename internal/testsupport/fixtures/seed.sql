-- v0 占位：后续你在 scripts/migrate/ 里会放真实 DDL，这里仅给 integration test 一个“可执行脚本入口”。

-- 示例：创建一个最小表，避免空库导致某些测试初始化失败
CREATE TABLE IF NOT EXISTS gateway_meta (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    k VARCHAR(128) NOT NULL,
    v TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

INSERT INTO gateway_meta(k, v)
VALUES ('seed', 'ok')
ON DUPLICATE KEY UPDATE v = VALUES(v);
