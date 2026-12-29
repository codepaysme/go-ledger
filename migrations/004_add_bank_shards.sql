INSERT INTO accounts (id, name, currency, allow_negative)
SELECT
    'bank-shard-' || g,
    'System Bank Shard ' || g,
    'INR',
    TRUE
FROM generate_series(0, 15) AS g
ON CONFLICT (id) DO NOTHING;