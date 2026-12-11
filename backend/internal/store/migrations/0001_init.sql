CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL,
    email         text NOT NULL UNIQUE,
    phone         text,
    password_hash text NOT NULL,
    role          text NOT NULL CHECK (role IN ('customer','dispatcher','rider','admin')),
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE riders (
    user_id      uuid PRIMARY KEY REFERENCES users(id),
    vehicle      text NOT NULL CHECK (vehicle IN ('bike','van')),
    zone         text,
    active       boolean NOT NULL DEFAULT true,
    last_lat     double precision,
    last_lng     double precision,
    last_seen_at timestamptz,
    current_load int NOT NULL DEFAULT 0
);

CREATE TABLE hubs (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    lat  double precision NOT NULL,
    lng  double precision NOT NULL
);

CREATE TABLE orders (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tracking_id    text NOT NULL UNIQUE,
    customer_id    uuid NOT NULL REFERENCES users(id),
    sender_name    text NOT NULL,
    sender_phone   text NOT NULL,
    recipient_name text NOT NULL,
    recipient_phone text NOT NULL,
    pickup_address text NOT NULL,
    pickup_lat     double precision,
    pickup_lng     double precision,
    drop_address   text NOT NULL,
    drop_lat       double precision,
    drop_lng       double precision,
    weight_kg      numeric NOT NULL,
    length_cm      numeric NOT NULL,
    width_cm       numeric NOT NULL,
    height_cm      numeric NOT NULL,
    service_type   text NOT NULL CHECK (service_type IN ('standard','same_day','fragile')),
    payment_type   text NOT NULL CHECK (payment_type IN ('cod','prepaid')),
    price_pkr      int NOT NULL,
    zone           text,
    hub_id         uuid REFERENCES hubs(id),
    status         text NOT NULL DEFAULT 'booked' CHECK (status IN (
        'booked','at_hub','assigned','picked_up','in_transit','out_for_delivery',
        'delivered','failed','rescheduled','returned_to_sender','cancelled')),
    rider_id       uuid REFERENCES riders(user_id),
    eta_at         timestamptz,
    delivery_otp   text,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX orders_status_idx ON orders(status);
CREATE INDEX orders_rider_id_idx ON orders(rider_id);

CREATE TABLE order_events (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id    uuid REFERENCES orders(id) ON DELETE CASCADE,
    type        text NOT NULL,
    from_status text,
    to_status   text,
    actor_id    uuid REFERENCES users(id),
    payload     jsonb NOT NULL DEFAULT '{}',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX order_events_order_created_idx ON order_events(order_id, created_at);

CREATE TABLE rider_locations (
    id          bigserial PRIMARY KEY,
    rider_id    uuid NOT NULL REFERENCES riders(user_id),
    order_id    uuid REFERENCES orders(id) ON DELETE CASCADE,
    lat         double precision NOT NULL,
    lng         double precision NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX rider_locations_rider_recorded_idx ON rider_locations(rider_id, recorded_at DESC);

CREATE TABLE route_points (
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    seq      int NOT NULL,
    lat      double precision NOT NULL,
    lng      double precision NOT NULL,
    PRIMARY KEY (order_id, seq)
);

CREATE TABLE alerts (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id   uuid REFERENCES orders(id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('failed','unassigned','delayed','returned')),
    message    text NOT NULL DEFAULT '',
    resolved   boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users(id),
    order_id   uuid REFERENCES orders(id) ON DELETE CASCADE,
    text       text NOT NULL,
    read       boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE proofs (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id    uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('otp','photo')),
    photo_url   text,
    verified_at timestamptz
);
