CREATE TABLE IF NOT EXISTS aircrafts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    icao_name VARCHAR(10) NOT NULL UNIQUE,
    manufacture VARCHAR(100) NOT NULL,
    type VARCHAR(150) NOT NULL,
    cruise_alt INTEGER NOT NULL,
    cruise_speed INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_aircrafts_manufacture ON aircrafts (manufacture);
CREATE INDEX IF NOT EXISTS idx_aircrafts_type ON aircrafts (type);
