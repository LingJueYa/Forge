-- Forge v0 数据库初始化
--
-- 三张表，各管一件事：
--   specs              服务方注册的验收规范
--   tasks              用户发起的任务（含支付和结算状态）
--   provider_balances  服务方预充值余额（用于扣除验证费）


CREATE TABLE specs (
    id          TEXT PRIMARY KEY,
    hash        TEXT UNIQUE NOT NULL,
    body        JSONB       NOT NULL,
    provider_id TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE TABLE tasks (
    id              TEXT PRIMARY KEY,
    spec_id         TEXT        NOT NULL REFERENCES specs(id),
    spec_hash       TEXT        NOT NULL,
    payment_intent  TEXT        NOT NULL,
    amount          INTEGER     NOT NULL,
    verify_fee      INTEGER     NOT NULL,
    status          TEXT        NOT NULL DEFAULT 'authorized',
    verdict         TEXT,
    result          JSONB,
    evidence_hash   TEXT,
    anchor_tx       TEXT,
    provider_id     TEXT        NOT NULL,
    idempotency_key TEXT UNIQUE NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 恢复用：找到所有中断的结算
CREATE INDEX idx_tasks_status ON tasks(status) WHERE status = 'settling';


CREATE TABLE provider_balances (
    provider_id TEXT    PRIMARY KEY,
    balance     INTEGER NOT NULL DEFAULT 0
);
