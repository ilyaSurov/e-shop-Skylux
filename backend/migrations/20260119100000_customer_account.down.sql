DROP TABLE IF EXISTS customer_cart_items;
DROP INDEX IF EXISTS idx_leads_customer_id;
ALTER TABLE leads DROP COLUMN IF EXISTS customer_id;
DROP INDEX IF EXISTS idx_orders_customer_id;
ALTER TABLE orders DROP COLUMN IF EXISTS customer_id;
