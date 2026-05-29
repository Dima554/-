CREATE TABLE IF NOT EXISTS payments
(
    id                UUID PRIMARY KEY,
    amount            FLOAT        NOT NULL,
    created_at        TIMESTAMP    NOT NULL DEFAULT NOW(),
    user_id           UUID         NOT NULL,
    order_id          UUID         NOT NULL,
    payment_method_id INT          NOT NULL,
    confirmed         BOOLEAN      NOT NULL DEFAULT FALSE,
    status            VARCHAR(255) NOT NULL,
    updated_at        TIMESTAMP    NOT NULL DEFAULT NOW()
);



CREATE TABLE IF NOT EXISTS payments_logs (
    id UUID PRIMARY KEY,
    payment_id UUID NOT NULL,
    metadata JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);


ALTER TABLE payments ADD COLUMN IF NOT EXISTS tbank_payment_id VARCHAR(255) NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS payment_methods (
    id INT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE
)



