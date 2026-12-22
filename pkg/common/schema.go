package common

const schema = `
CREATE TABLE IF NOT EXISTS stocks (
    symbol TEXT PRIMARY KEY,
    name   TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'DELISTED'))
);

CREATE TABLE IF NOT EXISTS stock_prices (
    id         BIGSERIAL PRIMARY KEY,
    symbol     TEXT NOT NULL REFERENCES stocks (symbol),
    price      NUMERIC(18, 4) NOT NULL CHECK (price > 0),
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_stock_prices_latest ON stock_prices (symbol, fetched_at DESC);

CREATE TABLE IF NOT EXISTS stock_events (
    id          BIGSERIAL PRIMARY KEY,
    event_key   TEXT UNIQUE,
    user_id     TEXT NOT NULL,
    type        TEXT NOT NULL CHECK (type IN ('REWARD', 'REVERSAL', 'SPLIT', 'MERGER')),
    symbol      TEXT NOT NULL REFERENCES stocks (symbol),
    quantity    NUMERIC(18, 6) NOT NULL CHECK (quantity <> 0),
    unit_price  NUMERIC(18, 4) NOT NULL,
    reverses_id BIGINT UNIQUE REFERENCES stock_events (id),
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_stock_events_user ON stock_events (user_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_stock_events_symbol ON stock_events (symbol);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id             BIGSERIAL PRIMARY KEY,
    stock_event_id BIGINT NOT NULL REFERENCES stock_events (id),
    account        TEXT NOT NULL,
    direction      TEXT NOT NULL CHECK (direction IN ('DEBIT', 'CREDIT')),
    symbol         TEXT REFERENCES stocks (symbol),
    quantity       NUMERIC(18, 6) NOT NULL DEFAULT 0,
    amount         NUMERIC(18, 4) NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (symbol IS NOT NULL AND quantity > 0 AND amount = 0) OR
        (symbol IS NULL AND quantity = 0 AND amount > 0)
    )
);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_event ON ledger_entries (stock_event_id);

CREATE TABLE IF NOT EXISTS corporate_actions (
    id         BIGSERIAL PRIMARY KEY,
    event_key  TEXT NOT NULL UNIQUE,
    type       TEXT NOT NULL,
    symbol     TEXT NOT NULL REFERENCES stocks (symbol),
    new_symbol TEXT REFERENCES stocks (symbol),
    ratio      NUMERIC(18, 6),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO stocks (symbol, name) VALUES
    ('RELIANCE', 'Reliance Industries'),
    ('TCS', 'Tata Consultancy Services'),
    ('INFY', 'Infosys'),
    ('HDFCBANK', 'HDFC Bank'),
    ('ICICIBANK', 'ICICI Bank')
ON CONFLICT (symbol) DO NOTHING;
`
