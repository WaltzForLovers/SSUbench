ALTER TYPE task_status ADD VALUE 'awaiting_confirmation';
ALTER TYPE task_status ADD VALUE 'paid';

ALTER TABLE users ADD CONSTRAINT users_balance_nonnegative CHECK (balance >= 0);
CREATE UNIQUE INDEX bids_one_accepted_per_task ON bids (task_id) WHERE status = 'accepted';
CREATE UNIQUE INDEX payments_one_per_task ON payments (task_id);
