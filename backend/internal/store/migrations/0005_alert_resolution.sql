-- Alerts close themselves when the cause goes away (auto) or are dismissed by
-- a dispatcher (dismissed, which snoozes the sweep for 30 minutes).
ALTER TABLE alerts ADD COLUMN IF NOT EXISTS resolved_at timestamptz;
ALTER TABLE alerts ADD COLUMN IF NOT EXISTS resolution text CHECK (resolution IN ('auto','dismissed'));
