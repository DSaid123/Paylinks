CREATE TABLE IF NOT EXISTS accounts (
	id UUID PRIMARY KEY,
	name TEXT NOT NULL,
	currency CHAR(3) NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
----
CREATE TABLE IF NOT EXISTS transactions (
	id UUID PRIMARY KEY,
	description TEXT,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
----
CREATE TABLE IF NOT EXISTS entries (
	id BIGSERIAL PRIMARY KEY,
	tx_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
	account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE RESTRICT,
	amount BIGINT NOT NULL,
	currency CHAR(3) NOT NULL
);
----
CREATE UNIQUE INDEX IF NOT EXISTS idx_entries_tx_account ON entries(tx_id, account_id);
----
CREATE TABLE IF NOT EXISTS idempotency_keys (
	key TEXT PRIMARY KEY,
	tx_id UUID NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
----
CREATE INDEX IF NOT EXISTS idx_entries_account ON entries(account_id);
