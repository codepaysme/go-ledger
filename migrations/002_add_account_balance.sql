ALTER TABLE accounts
    ADD COLUMN balance BIGINT NOT NULL DEFAULT 0;

UPDATE accounts a
SET balance = COALESCE((
    SELECT SUM(e.amount)
    FROM entries e
    WHERE e.account_id = a.id
), 0);