BEGIN;

CREATE TABLE storm_discovery.consumed_dispatches (
    dispatch_digest bytea PRIMARY KEY CHECK (octet_length(dispatch_digest) = 32),
    assertion_digest bytea NOT NULL UNIQUE CHECK (octet_length(assertion_digest) = 32),
    retain_until timestamptz NOT NULL CHECK (isfinite(retain_until))
);

CREATE INDEX consumed_dispatches_retention
    ON storm_discovery.consumed_dispatches (retain_until);

COMMIT;
