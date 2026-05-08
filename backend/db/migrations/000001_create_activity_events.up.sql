CREATE TABLE activity_events (
    id          BIGSERIAL PRIMARY KEY,
    url         TEXT NOT NULL,
    title       TEXT NOT NULL,
    domain      TEXT NOT NULL,
    duration    INTEGER NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_activity_events_recorded_at ON activity_events(recorded_at);
CREATE INDEX idx_activity_events_domain ON activity_events(domain);
