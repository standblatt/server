-- Lanes given free before the reservation ends. They leave `lanes`, so nothing that asks for reserved lanes sees them.
ALTER TABLE reservations
    ADD COLUMN released_lanes integer[] NOT NULL DEFAULT '{}',
    ADD COLUMN released_at timestamptz,
    DROP CONSTRAINT reservations_lanes_check,
    ADD CONSTRAINT reservations_lanes_check CHECK (cardinality(lanes) + cardinality(released_lanes) > 0);
