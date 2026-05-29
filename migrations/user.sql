CREATE TABLE IF NOT EXISTS users(
    id UUID PRIMARY KEY,
	username VARCHAR(255) UNIQUE NOT NULL,
    first_name VARCHAR(255) NOT NULL,
    second_name VARCHAR(255) NOT NULL,
    is_deleted BOOLEAN DEFAULT FALSE,
    is_admin BOOLEAN DEFAULT FALSE,
    phone VARCHAR(255) NOT NULL,
    status VARCHAR(255) NOT NULL
);



CREATE TABLE IF NOT EXISTS users_auth (
                                          id UUID PRIMARY KEY,
                                          user_id UUID NOT NULL,
                                          source_id BIGINT NOT NULL,
                                          social_id VARCHAR(255) NOT NULL
);


CREATE TABLE IF NOT EXISTS auth_sources (id SERIAL PRIMARY KEY, name VARCHAR(255) NOT NULL);


INSERT INTO auth_sources (id, name) VALUES (0, 'telegram');



CREATE TABLE IF NOT EXISTS user_subscriptions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    exparation_date DATE NOT NULL
);