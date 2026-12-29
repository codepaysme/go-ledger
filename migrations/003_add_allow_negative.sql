ALTER TABLE accounts
    ADD COLUMN allow_negative BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE accounts
SET allow_negative = TRUE
WHERE id = 'bank';