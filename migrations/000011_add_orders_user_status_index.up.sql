BEGIN;

-- Speeds up the very common "this user's orders with status X" lookup
-- (e.g. "show me user 42's pending orders"). The existing single-column
-- idx_orders_user_id and idx_orders_status indexes each only help filter
-- on one predicate; Postgres would need to intersect two index scans (or
-- fall back to a sequential scan) to satisfy a query that filters on both
-- at once. A single compound index covers that query directly.
CREATE INDEX idx_orders_user_id_status ON orders (user_id, status);

COMMIT;
