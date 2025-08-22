CREATE TABLE orders (
    order_uid         VARCHAR PRIMARY KEY,
    track_number      VARCHAR NOT NULL,
    entry             VARCHAR NOT NULL,
    locale            VARCHAR,
    internal_signature VARCHAR,
    customer_id       VARCHAR,
    delivery_service  VARCHAR,
    shardkey          VARCHAR,
    sm_id             INT,
    date_created      TIMESTAMP WITH TIME ZONE,
    oof_shard         VARCHAR
);

CREATE TABLE deliveries (
    id         SERIAL PRIMARY KEY,
    order_uid  VARCHAR NOT NULL REFERENCES orders(order_uid) ON DELETE CASCADE,
    name       VARCHAR,
    phone      VARCHAR,
    zip        VARCHAR,
    city       VARCHAR,
    address    VARCHAR,
    region     VARCHAR,
    email      VARCHAR
);
CREATE INDEX idx_deliveries_order_uid ON deliveries(order_uid);

CREATE TABLE payments (
    id            SERIAL PRIMARY KEY,
    order_uid     VARCHAR NOT NULL REFERENCES orders(order_uid) ON DELETE CASCADE,
    transaction   VARCHAR,
    request_id    VARCHAR,
    currency      VARCHAR,
    provider      VARCHAR,
    amount        INT,
    payment_dt    BIGINT,
    bank          VARCHAR,
    delivery_cost INT,
    goods_total   INT,
    custom_fee    INT
);
CREATE INDEX idx_payments_order_uid ON payments(order_uid);

CREATE TABLE items (
    id           SERIAL PRIMARY KEY,
    order_uid    VARCHAR NOT NULL REFERENCES orders(order_uid) ON DELETE CASCADE,
    chrt_id      BIGINT,
    track_number VARCHAR,
    price        INT,
    rid          VARCHAR,
    name         VARCHAR,
    sale         INT,
    size         VARCHAR,
    total_price  INT,
    nm_id        BIGINT,
    brand        VARCHAR,
    status       INT
);
CREATE INDEX idx_items_order_uid ON items(order_uid);