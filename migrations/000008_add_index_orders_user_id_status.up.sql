INSERT INTO orders (user_id, total, status, created_at)
SELECT
    (floor(random() * 3) + 1)::int,
    (random() * 10000)::int,
    'seed_data',
    NOW() - (random() * interval '365 days')
FROM generate_series(1, 1000000);
