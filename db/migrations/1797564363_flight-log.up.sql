CREATE TYPE flight_status_enum AS ENUM (
    'ON_PROGRESS',
    'COMPLETED',
    'EXPIRED',
    'CANCELLED'
);

CREATE TABLE IF NOT EXISTS flight_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    username VARCHAR(255) NOT NULL,
    origin VARCHAR(4) NOT NULL,
    destination VARCHAR(4) NOT NULL,

    aircraft_type VARCHAR(255) NOT NULL,
    flight_date TIMESTAMPTZ NOT NULL,
    flight_date_zulu_time TIMESTAMPTZ NOT NULL,
    flight_duration BIGINT NOT NULL,
    flight_status flight_status_enum NOT NULL DEFAULT 'ON_PROGRESS',
    expired_time BIGINT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    -- metadata
    deleted_at TIMESTAMPTZ NULL,
    deleted_by VARCHAR(255) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(255) NOT NULL,
    modified_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified_by VARCHAR(255) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_flight_logs_username ON flight_logs (username);
CREATE INDEX IF NOT EXISTS idx_flight_logs_flight_status ON flight_logs (flight_status);
CREATE INDEX IF NOT EXISTS idx_flight_logs_deleted_at ON flight_logs (deleted_at);

