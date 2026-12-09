CREATE TABLE billing_passes
(
    transaction_id TEXT PRIMARY KEY,
    user_id        BIGINT                      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    customer_id    TEXT                        NOT NULL,
    price_id       TEXT                        NOT NULL,
    days           INTEGER                     NOT NULL,
    until          TIMESTAMP(0) WITH TIME ZONE NOT NULL,
    test_mode      BOOLEAN                     NOT NULL,
    created_at     TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT now()
);

CREATE INDEX billing_passes_user_idx ON billing_passes (user_id, test_mode, until);
