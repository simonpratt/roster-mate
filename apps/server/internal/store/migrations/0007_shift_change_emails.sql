-- Shift changes are the queue for roster changes emails (ADR 0006). Server-only: neither column
-- syncs. recorded_at is the server's clock in unix ms, since edited_at is the phone's; emailed_at
-- is when an email covered the change or it was found to need none, NULL until then. Changes from
-- before this migration count as handled, so history is never emailed.
ALTER TABLE shift_changes ADD COLUMN recorded_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE shift_changes ADD COLUMN emailed_at INTEGER NULL;
UPDATE shift_changes SET emailed_at = 0;
