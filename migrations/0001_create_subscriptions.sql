CREATE TABLE subscriptions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    service_name TEXT NOT NULL,
    price INTEGER NOT NULL,
    start_date DATE NOT NULL
);
