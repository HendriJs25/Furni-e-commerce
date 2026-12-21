CREATE TABLE users(
    id uuid PRIMARY KEY,
    first_name varchar(125) NOT NULL,
    last_name varchar(125) NOT NULL,
    full_name varchar(255) NOT NULL,
    email varchar(255) NOT NULL,
    password_hash text NOT NULL,
    role_code text NOT NULL DEFAULT 'customer'
                  CHECK ( role_code IN ('customer', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by text,
    updated_at TIMESTAMPTZ,
    updated_by text,
    deleted_at TIMESTAMPTZ,
    deleted_by text,

    CONSTRAINT uq_users_id UNIQUE (id),
    CONSTRAINT uq_users_email UNIQUE (email)
);
CREATE INDEX idx_users_email ON users(email);