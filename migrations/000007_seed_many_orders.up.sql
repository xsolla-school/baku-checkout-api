BEGIN;

DO $$
    DECLARE
        start_id INT;
    BEGIN
        SELECT COALESCE(MAX(id), 0) + 1 INTO start_id FROM orders;

        INSERT INTO orders (user_id, total, status, created_at)
        SELECT
            (floor(random() * 3) + 1)::int,
            (random() * 10000)::int,
            (ARRAY['seed1', 'seed2', 'seed3'])[floor(random() * 3 + 1)],
            NOW() - (random() * interval '365 days')
        FROM generate_series(1, 10000);

        RAISE NOTICE 'Inserted fake orders starting at id %', start_id;
    END $$;

COMMIT;
