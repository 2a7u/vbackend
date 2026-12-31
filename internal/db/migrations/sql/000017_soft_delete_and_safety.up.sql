-- Migration 000017: Soft-delete protection and zero-data-loss safety indexes
-- Ensures financial records are never permanently destroyed by DELETE operations.

-- 1. debt_contracts (already has is_deleted in initial/runtime schema, ensure both exist)
ALTER TABLE debt_contracts
    ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

UPDATE debt_contracts
   SET deleted_at = COALESCE(updated_at, created_at, now())
 WHERE is_deleted = TRUE AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_debt_contracts_active_user_created
    ON debt_contracts (user_id, created_at DESC)
    WHERE deleted_at IS NULL AND is_deleted = FALSE;

-- 2. debt_payments
ALTER TABLE debt_payments
    ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_debt_payments_active_user_created
    ON debt_payments (user_id, created_at DESC)
    WHERE deleted_at IS NULL AND is_deleted = FALSE;

-- 3. sim_sales
ALTER TABLE sim_sales
    ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

UPDATE sim_sales
   SET deleted_at = COALESCE(updated_at, created_at, now())
 WHERE is_deleted = TRUE AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_sim_sales_active_user_created
    ON sim_sales (user_id, created_at DESC)
    WHERE deleted_at IS NULL AND is_deleted = FALSE;

-- 4. credit_sales
ALTER TABLE credit_sales
    ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

UPDATE credit_sales
   SET deleted_at = COALESCE(updated_at, created_at, now())
 WHERE is_deleted = TRUE AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_credit_sales_active_user_created
    ON credit_sales (user_id, created_at DESC)
    WHERE deleted_at IS NULL AND is_deleted = FALSE;

-- 5. store_expenses
ALTER TABLE store_expenses
    ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_store_expenses_active_user_created
    ON store_expenses (user_id, created_at DESC)
    WHERE deleted_at IS NULL AND is_deleted = FALSE;
