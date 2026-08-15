CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE riders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    status VARCHAR(20) NOT NULL DEFAULT 'offline',
    current_lat DOUBLE PRECISION,
    current_lng DOUBLE PRECISION,
    max_capacity INTEGER NOT NULL DEFAULT 5,
    current_load INTEGER NOT NULL DEFAULT 0,
    delivery_zone VARCHAR(100),
    today_orders INTEGER NOT NULL DEFAULT 0,
    avg_delivery_time INTEGER,
    last_gps_update TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_no VARCHAR(50) UNIQUE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    pickup_lat DOUBLE PRECISION NOT NULL,
    pickup_lng DOUBLE PRECISION NOT NULL,
    pickup_address TEXT,
    delivery_lat DOUBLE PRECISION NOT NULL,
    delivery_lng DOUBLE PRECISION NOT NULL,
    delivery_address TEXT,
    order_time TIMESTAMP NOT NULL,
    promised_time TIMESTAMP NOT NULL,
    priority VARCHAR(20) NOT NULL DEFAULT 'normal',
    weight INTEGER NOT NULL DEFAULT 1,
    rider_id UUID REFERENCES riders(id),
    assigned_at TIMESTAMP,
    picked_at TIMESTAMP,
    delivered_at TIMESTAMP,
    failed_assign_count INTEGER NOT NULL DEFAULT 0,
    zone VARCHAR(100),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE route_points (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rider_id UUID NOT NULL REFERENCES riders(id),
    order_id UUID REFERENCES orders(id),
    point_type VARCHAR(20) NOT NULL,
    lat DOUBLE PRECISION NOT NULL,
    lng DOUBLE PRECISION NOT NULL,
    sequence INTEGER NOT NULL,
    eta TIMESTAMP,
    visited BOOLEAN NOT NULL DEFAULT FALSE,
    visited_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE kpi_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stat_date DATE NOT NULL,
    stat_hour INTEGER,
    total_orders INTEGER NOT NULL DEFAULT 0,
    on_time_orders INTEGER NOT NULL DEFAULT 0,
    avg_delivery_duration INTEGER,
    avg_wait_time INTEGER,
    avg_rider_load DOUBLE PRECISION,
    zone VARCHAR(100),
    rider_id UUID REFERENCES riders(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(stat_date, stat_hour, zone, rider_id)
);

CREATE TABLE alerts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    alert_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    order_id UUID REFERENCES orders(id),
    rider_id UUID REFERENCES riders(id),
    acknowledged BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_rider ON orders(rider_id);
CREATE INDEX idx_riders_status ON riders(status);
CREATE INDEX idx_route_points_rider ON route_points(rider_id);
CREATE INDEX idx_kpi_stats_date ON kpi_stats(stat_date);
