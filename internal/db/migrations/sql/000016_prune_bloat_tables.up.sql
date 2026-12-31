-- 000016_prune_bloat_tables.up.sql
-- Drops all orphaned/unused tables from pruned modules and legacy duplicate idempotency table.

DROP TABLE IF EXISTS agent_commissions CASCADE;
DROP TABLE IF EXISTS coupons CASCADE;
DROP TABLE IF EXISTS coupon_redemptions CASCADE;
DROP TABLE IF EXISTS remote_commands CASCADE;
DROP TABLE IF EXISTS seal_tokens CASCADE;
DROP TABLE IF EXISTS notify_channels CASCADE;
DROP TABLE IF EXISTS notify_logs CASCADE;
DROP TABLE IF EXISTS daily_reports CASCADE;
DROP TABLE IF EXISTS rewards_rules CASCADE;
DROP TABLE IF EXISTS rewards_ledger CASCADE;
DROP TABLE IF EXISTS restock_providers CASCADE;
DROP TABLE IF EXISTS restock_orders CASCADE;
DROP TABLE IF EXISTS risk_profiles CASCADE;
DROP TABLE IF EXISTS api_keys_v2 CASCADE;
DROP TABLE IF EXISTS surge_config CASCADE;
DROP TABLE IF EXISTS automation_rules CASCADE;
DROP TABLE IF EXISTS automation_executions CASCADE;
DROP TABLE IF EXISTS materialized_daily_bi CASCADE;
DROP TABLE IF EXISTS webhooks CASCADE;
DROP TABLE IF EXISTS webhook_deliveries CASCADE;
DROP TABLE IF EXISTS printers CASCADE;
DROP TABLE IF EXISTS staff CASCADE;
DROP TABLE IF EXISTS tenant_files CASCADE;
DROP TABLE IF EXISTS idempotency_records CASCADE;
