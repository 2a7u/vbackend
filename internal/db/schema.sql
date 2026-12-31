-- VENUS POS v2-clean — Canonical PostgreSQL Schema (14 core tables)
-- All money amounts are strictly BIGINT (whole IQD integers).
-- No automatic truncation, reset, or hard deletion on financial records.

-- 1. users (Phase 1)
CREATE TABLE IF NOT EXISTS users (
    id                      BIGSERIAL PRIMARY KEY,
    full_name               TEXT NOT NULL,
    shop_name               TEXT NOT NULL,
    phone                   TEXT NOT NULL UNIQUE,
    email                   TEXT NOT NULL UNIQUE,
    password_hash           TEXT NOT NULL,
    role                    TEXT NOT NULL DEFAULT 'subscriber' CHECK (role IN ('subscriber', 'admin', 'superadmin', 'system')),
    wallet_balance          BIGINT NOT NULL DEFAULT 0,
    plan_key                TEXT NOT NULL DEFAULT 'free',
    subscription_expires_at TIMESTAMPTZ,
    device_id               TEXT,
    device_locked           BOOLEAN NOT NULL DEFAULT FALSE,
    is_active               BOOLEAN NOT NULL DEFAULT TRUE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_users_active ON users (id) WHERE deleted_at IS NULL AND is_active = TRUE;

-- Ensure superadmin role is allowed on pre-existing Phase 1-3 databases.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'users_role_check'
          AND conrelid = 'users'::regclass
    ) THEN
        ALTER TABLE users DROP CONSTRAINT users_role_check;
    END IF;
    ALTER TABLE users
        ADD CONSTRAINT users_role_check
        CHECK (role IN ('subscriber', 'admin', 'superadmin', 'system'));
END $$;

-- 2. debts (Phase 1)
CREATE TABLE IF NOT EXISTS debts (
    id                 BIGSERIAL PRIMARY KEY,
    client_id          UUID NOT NULL,
    user_id            BIGINT NOT NULL REFERENCES users(id),
    customer_name      TEXT NOT NULL,
    customer_phone     TEXT,
    item_title         TEXT NOT NULL,
    notes              TEXT,
    total_amount       BIGINT NOT NULL CHECK (total_amount > 0),
    paid_amount        BIGINT NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    installment_amount BIGINT NOT NULL DEFAULT 0 CHECK (installment_amount >= 0),
    due_date           DATE,
    status             TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paid')),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at         TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

CREATE INDEX IF NOT EXISTS idx_debts_user_updated_active
    ON debts (user_id, updated_at DESC)
    WHERE deleted_at IS NULL;

-- 3. debt_payments (Phase 1)
CREATE TABLE IF NOT EXISTS debt_payments (
    id         BIGSERIAL PRIMARY KEY,
    client_id  UUID NOT NULL,
    debt_id    BIGINT NOT NULL REFERENCES debts(id),
    user_id    BIGINT NOT NULL REFERENCES users(id),
    amount     BIGINT NOT NULL CHECK (amount > 0),
    note       TEXT,
    paid_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

CREATE INDEX IF NOT EXISTS idx_debt_payments_debt_paid_active
    ON debt_payments (debt_id, paid_at DESC)
    WHERE deleted_at IS NULL;

-- 4. subscriptions (Phase 2-4)
CREATE TABLE IF NOT EXISTS subscriptions (
    id           BIGSERIAL PRIMARY KEY,
    client_id    UUID NOT NULL,
    user_id      BIGINT NOT NULL REFERENCES users(id),
    plan_key     TEXT NOT NULL,
    amount       BIGINT NOT NULL CHECK (amount >= 0),
    provider     TEXT NOT NULL,
    provider_ref TEXT,
    status       TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('pending', 'active', 'expired', 'cancelled')),
    started_at   TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

-- 5. activation_codes (Phase 2-4)
CREATE TABLE IF NOT EXISTS activation_codes (
    id              BIGSERIAL PRIMARY KEY,
    client_id       UUID NOT NULL UNIQUE,
    code            TEXT NOT NULL UNIQUE,
    plan_key        TEXT NOT NULL,
    duration_days   INT NOT NULL CHECK (duration_days > 0),
    price_amount    BIGINT NOT NULL DEFAULT 0 CHECK (price_amount >= 0),
    redeemed_by_id  BIGINT REFERENCES users(id),
    redeemed_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ NULL
);

-- 6. wallet_transactions (Phase 3)
CREATE TABLE IF NOT EXISTS wallet_transactions (
    id             BIGSERIAL PRIMARY KEY,
    client_id      UUID NOT NULL,
    user_id        BIGINT NOT NULL REFERENCES users(id),
    tx_type        TEXT NOT NULL CHECK (tx_type IN ('credit', 'debit', 'topup', 'purchase', 'refund', 'adjustment', 'voucher_purchase', 'subscription_purchase', 'wallet_topup')),
    amount         BIGINT NOT NULL CHECK (amount > 0),
    balance_before BIGINT NOT NULL,
    balance_after  BIGINT NOT NULL,
    ref_type       TEXT,
    ref_id         TEXT,
    note           TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

-- Ensure Phase 3 tx_type values are allowed on pre-existing Phase 1/2 databases.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'wallet_transactions_tx_type_check'
          AND conrelid = 'wallet_transactions'::regclass
    ) THEN
        ALTER TABLE wallet_transactions DROP CONSTRAINT wallet_transactions_tx_type_check;
    END IF;
    ALTER TABLE wallet_transactions
        ADD CONSTRAINT wallet_transactions_tx_type_check
        CHECK (tx_type IN ('credit', 'debit', 'topup', 'purchase', 'refund', 'adjustment', 'voucher_purchase', 'subscription_purchase', 'wallet_topup'));
END $$;

CREATE INDEX IF NOT EXISTS idx_wallet_tx_user_created_active
    ON wallet_transactions (user_id, created_at DESC)
    WHERE deleted_at IS NULL;

-- 7. digital_cards (Phase 3)
CREATE TABLE IF NOT EXISTS digital_cards (
    id            BIGSERIAL PRIMARY KEY,
    client_id     UUID NOT NULL UNIQUE,
    provider_key  TEXT NOT NULL,
    category      TEXT NOT NULL,
    title         TEXT NOT NULL,
    cost_amount   BIGINT NOT NULL CHECK (cost_amount >= 0),
    sell_amount   BIGINT NOT NULL CHECK (sell_amount >= 0),
    image_url     TEXT,
    is_popular    BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order    INT NOT NULL DEFAULT 0,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ NULL
);

ALTER TABLE digital_cards ADD COLUMN IF NOT EXISTS is_popular BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE digital_cards ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;

-- 8. vouchers (Phase 3 — encrypted AES-256-GCM PIN vault)
CREATE TABLE IF NOT EXISTS vouchers (
    id             BIGSERIAL PRIMARY KEY,
    client_id      UUID NOT NULL UNIQUE,
    card_id        BIGINT NOT NULL REFERENCES digital_cards(id),
    serial_number  TEXT NOT NULL,
    pin_encrypted  TEXT NOT NULL,
    cost_amount    BIGINT NOT NULL CHECK (cost_amount >= 0),
    sell_amount    BIGINT NOT NULL CHECK (sell_amount >= 0),
    status         TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'sold', 'void')),
    sold_to_id     BIGINT REFERENCES users(id),
    sold_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_vouchers_card_available
    ON vouchers (card_id, id ASC)
    WHERE status = 'available' AND deleted_at IS NULL;

-- 9. sim_inventory (Phase 2)
CREATE TABLE IF NOT EXISTS sim_inventory (
    id              BIGSERIAL PRIMARY KEY,
    client_id       UUID NOT NULL,
    user_id         BIGINT NOT NULL REFERENCES users(id),
    carrier         TEXT NOT NULL CHECK (carrier IN ('zain', 'asiacell', 'korek')),
    iccid           TEXT NOT NULL,
    phone_number    TEXT,
    batch_name      TEXT,
    cost_price      BIGINT NOT NULL DEFAULT 0 CHECK (cost_price >= 0),
    expected_bonus  BIGINT NOT NULL DEFAULT 0 CHECK (expected_bonus >= 0),
    suggested_price BIGINT NOT NULL DEFAULT 0 CHECK (suggested_price >= 0),
    status          TEXT NOT NULL DEFAULT 'in_stock' CHECK (status IN ('in_stock', 'sold', 'void')),
    sold_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sim_inventory_user_iccid_active
    ON sim_inventory (user_id, iccid)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_sim_inventory_user_status_active
    ON sim_inventory (user_id, carrier, status)
    WHERE deleted_at IS NULL;

-- 10. sim_sales (Phase 2)
CREATE TABLE IF NOT EXISTS sim_sales (
    id                 BIGSERIAL PRIMARY KEY,
    client_id          UUID NOT NULL,
    user_id            BIGINT NOT NULL REFERENCES users(id),
    sim_inventory_id   BIGINT REFERENCES sim_inventory(id),
    carrier            TEXT NOT NULL CHECK (carrier IN ('zain', 'asiacell', 'korek')),
    bundle_name        TEXT NOT NULL DEFAULT '',
    iccid              TEXT NOT NULL DEFAULT '',
    sim_cost           BIGINT NOT NULL DEFAULT 0 CHECK (sim_cost >= 0),
    credit_loaded      BIGINT NOT NULL DEFAULT 0 CHECK (credit_loaded >= 0),
    carrier_bonus      BIGINT NOT NULL DEFAULT 0 CHECK (carrier_bonus >= 0),
    carrier_commission BIGINT NOT NULL DEFAULT 0 CHECK (carrier_commission >= 0),
    sale_price         BIGINT NOT NULL CHECK (sale_price >= 0),
    net_profit         BIGINT NOT NULL DEFAULT 0,
    cash_delta         BIGINT NOT NULL DEFAULT 0,
    customer_name      TEXT,
    customer_phone     TEXT,
    note               TEXT,
    sold_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at         TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

CREATE INDEX IF NOT EXISTS idx_sim_sales_user_sold_active
    ON sim_sales (user_id, sold_at DESC)
    WHERE deleted_at IS NULL;

-- 11. credit_sales (Phase 3)
CREATE TABLE IF NOT EXISTS credit_sales (
    id            BIGSERIAL PRIMARY KEY,
    client_id     UUID NOT NULL,
    user_id       BIGINT NOT NULL REFERENCES users(id),
    card_id       BIGINT REFERENCES digital_cards(id),
    voucher_id    BIGINT REFERENCES vouchers(id),
    card_title    TEXT,
    operator      TEXT NOT NULL,
    category      TEXT NOT NULL,
    cost_amount   BIGINT NOT NULL DEFAULT 0 CHECK (cost_amount >= 0),
    sell_amount   BIGINT NOT NULL CHECK (sell_amount >= 0),
    profit_amount BIGINT NOT NULL DEFAULT 0,
    note          TEXT,
    sold_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

ALTER TABLE credit_sales ADD COLUMN IF NOT EXISTS card_id BIGINT REFERENCES digital_cards(id);
ALTER TABLE credit_sales ADD COLUMN IF NOT EXISTS voucher_id BIGINT REFERENCES vouchers(id);
ALTER TABLE credit_sales ADD COLUMN IF NOT EXISTS card_title TEXT;

CREATE INDEX IF NOT EXISTS idx_credit_sales_user_sold_active
    ON credit_sales (user_id, sold_at DESC)
    WHERE deleted_at IS NULL;

-- 15. zaincash_orders (Phase 3 — strict purpose isolation & idempotent webhook processing)
CREATE TABLE IF NOT EXISTS zaincash_orders (
    id             BIGSERIAL PRIMARY KEY,
    client_id      UUID NOT NULL,
    user_id        BIGINT NOT NULL REFERENCES users(id),
    purpose        TEXT NOT NULL CHECK (purpose IN ('wallet_topup', 'subscription')),
    amount         BIGINT NOT NULL CHECK (amount > 0),
    plan_key       TEXT,
    duration_days  INT,
    provider_tx_id TEXT UNIQUE,
    status         TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'failed', 'cancelled')),
    processed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

-- 16. platform_config (Phase 4 — strictly plain string values, zero [object Object])
CREATE TABLE IF NOT EXISTS platform_config (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 17. plan_overrides (Phase 4 — live editable pricing for the 3 official tiers)
CREATE TABLE IF NOT EXISTS plan_overrides (
    plan_key      TEXT PRIMARY KEY,
    name_ar       TEXT NOT NULL,
    duration_days INT NOT NULL CHECK (duration_days > 0),
    price_iqd     BIGINT NOT NULL CHECK (price_iqd >= 0),
    badge_ar      TEXT NOT NULL DEFAULT '',
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 12. expenses (Phase 2)
CREATE TABLE IF NOT EXISTS expenses (
    id         BIGSERIAL PRIMARY KEY,
    client_id  UUID NOT NULL,
    user_id    BIGINT NOT NULL REFERENCES users(id),
    title      TEXT NOT NULL,
    category   TEXT,
    amount     BIGINT NOT NULL CHECK (amount >= 0),
    note       TEXT,
    spent_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

CREATE INDEX IF NOT EXISTS idx_expenses_user_spent_active
    ON expenses (user_id, spent_at DESC)
    WHERE deleted_at IS NULL;

-- 13. tickets (Phase 2-4)
CREATE TABLE IF NOT EXISTS tickets (
    id         BIGSERIAL PRIMARY KEY,
    client_id  UUID NOT NULL,
    user_id    BIGINT NOT NULL REFERENCES users(id),
    subject    TEXT NOT NULL,
    message    TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'answered', 'closed')),
    reply      TEXT,
    replied_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    UNIQUE (user_id, client_id)
);

-- 14. announcements (Phase 2-4)
CREATE TABLE IF NOT EXISTS announcements (
    id              BIGSERIAL PRIMARY KEY,
    client_id       UUID NOT NULL UNIQUE,
    user_id         BIGINT REFERENCES users(id),
    title           TEXT NOT NULL,
    body            TEXT NOT NULL,
    image_url       TEXT,
    target_audience TEXT NOT NULL DEFAULT 'all',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ NULL
);
