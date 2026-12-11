-- Rider load is derived from orders (assigned..out_for_delivery), so the
-- stored counter is removed: it can never drift.
ALTER TABLE riders DROP COLUMN IF EXISTS current_load;
