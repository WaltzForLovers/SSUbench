DROP INDEX IF EXISTS payments_one_per_task;
DROP INDEX IF EXISTS bids_one_accepted_per_task;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_balance_nonnegative;
-- PostgreSQL enum values cannot be removed directly. Restore the original type.
ALTER TABLE tasks ALTER COLUMN status DROP DEFAULT;
UPDATE tasks SET status = 'completed' WHERE status IN ('awaiting_confirmation', 'paid');
ALTER TABLE tasks ALTER COLUMN status TYPE text USING status::text;
DROP TYPE task_status;
CREATE TYPE task_status AS ENUM ('draft', 'published', 'in_progress', 'completed', 'cancelled');
ALTER TABLE tasks ALTER COLUMN status TYPE task_status USING status::task_status;
ALTER TABLE tasks ALTER COLUMN status SET DEFAULT 'draft';
