CREATE TABLE IF NOT EXISTS orders (
	id UUID PRIMARY KEY,
	user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    total_amount INT NOT NULL,
    amo_lead_id BIGINT
);

ALTER TABLE orders ADD COLUMN IF NOT EXISTS amo_lead_id BIGINT;


CREATE TABLE IF NOT EXISTS order_products (
	id UUID PRIMARY KEY,
	order_id UUID NOT NULL,
    product_id VARCHAR(255) NOT NULL,
    product_type INT NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    product_price INT NOT NULL,
    quantity INT NOT NULL
);

-- rename basket_id -> order_id for existing deployments
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name='order_products' AND column_name='basket_id'
    ) THEN
        ALTER TABLE order_products RENAME COLUMN basket_id TO order_id;
    END IF;
END $$;



CREATE TABLE IF NOT EXISTS subscriptions (
	id UUID PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	price INT NOT NULL,
    period INT NOT NULL -- Duration
);

INSERT INTO subscriptions (id, name, price, period) VALUES (
                                                            '4206f708-f52b-4042-af03-38a708b0a565', "Подписка на месяц", 300000,
                                                           );

CREATE TABLE IF NOT EXISTS product_photos(
    product_id VARCHAR(255) NOT NULL,
    photo_id UUID NOT NULL,
    PRIMARY KEY (product_id, photo_id)
);

CREATE TABLE products_types (
	id SERIAL PRIMARY KEY,
	name VARCHAR(255) NOT NULL
);


INSERT INTO products_types(id, name) VALUES (
	0, 'product'
), (
    1, 'subscription'
)