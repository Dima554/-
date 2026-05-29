CREATE TABLE IF NOT EXISTS bot_states (
    telegram_id   BIGINT PRIMARY KEY,
    step          INT NOT NULL DEFAULT 0,
    lead_id       BIGINT,
    order_id      VARCHAR(255),
    payment_link  TEXT,
    link_sent_at  TIMESTAMPTZ,
    paid_at       TIMESTAMPTZ,
    reminders_sent INT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
