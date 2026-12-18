ALTER TABLE tasks
    DROP COLUMN reward_reserved,
    DROP COLUMN submission_url,
    DROP COLUMN submission_note;
ALTER TABLE users DROP CONSTRAINT users_reserved_balance_valid;
ALTER TABLE users
    DROP COLUMN reserved_balance,
    DROP COLUMN display_name;
