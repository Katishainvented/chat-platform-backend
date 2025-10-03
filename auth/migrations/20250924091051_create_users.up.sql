CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    number_phone VARCHAR(15) NOT NULL UNIQUE,
    login VARCHAR(30) NOT NULL UNIQUE,
    encrypted_password VARCHAR NOT NULL,
    photo VARCHAR,
    description VARCHAR(140)
);
