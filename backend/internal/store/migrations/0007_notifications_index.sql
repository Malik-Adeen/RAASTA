-- Notifications are listed per user, newest first, and the bell badge counts
-- the unread ones. The partial index keeps that count cheap as read rows pile up.
CREATE INDEX notifications_user_created_idx ON notifications (user_id, created_at DESC);
CREATE INDEX notifications_user_unread_idx ON notifications (user_id) WHERE NOT read;
