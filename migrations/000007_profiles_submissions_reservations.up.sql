ALTER TABLE users
    ADD COLUMN display_name VARCHAR(80) NOT NULL DEFAULT '',
    ADD COLUMN reserved_balance BIGINT NOT NULL DEFAULT 0;

UPDATE users SET display_name = LEFT(split_part(email, '@', 1), 80) WHERE display_name = '';
ALTER TABLE users ADD CONSTRAINT users_reserved_balance_valid
    CHECK (reserved_balance >= 0 AND reserved_balance <= balance);

ALTER TABLE tasks
    ADD COLUMN submission_note TEXT NOT NULL DEFAULT '',
    ADD COLUMN submission_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN reward_reserved BOOLEAN NOT NULL DEFAULT FALSE;
