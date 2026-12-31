-- Rollback Migration 000017: Remove soft-delete safety indexes and newly added columns.
-- Note: pre-existing is_deleted columns on debt_contracts/sim_sales/credit_sales are intentionally preserved.

DROP INDEX IF EXISTS idx_store_expenses_active_user_created;
DROP INDEX IF EXISTS idx_credit_sales_active_user_created;
DROP INDEX IF EXISTS idx_sim_sales_active_user_created;
DROP INDEX IF EXISTS idx_debt_payments_active_user_created;
DROP INDEX IF EXISTS idx_debt_contracts_active_user_created;

ALTER TABLE store_expenses
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE credit_sales
    DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE sim_sales
    DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE debt_payments
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE debt_contracts
    DROP COLUMN IF EXISTS deleted_at;
