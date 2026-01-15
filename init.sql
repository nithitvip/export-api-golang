CREATE TABLE orders (
                        id BIGSERIAL PRIMARY KEY,
                        name TEXT NOT NULL,
                        amount NUMERIC NOT NULL
);

INSERT INTO orders (name, amount)
SELECT
    'order-' || g,
    random() * 1000
FROM generate_series(1, 100000) g;
