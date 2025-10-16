CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    email VARCHAR(100),
    balance NUMERIC(10,2)
    );

INSERT INTO users (name, email, balance)
VALUES
    ('azamat', 'aza@example.com', 700.00),
    ('nurik', 'nurik@example.com', 700.00),
    ('alibi', 'alesh@example.com', 700.00);
