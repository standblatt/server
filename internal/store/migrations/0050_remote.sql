-- Shooters who shoot elsewhere and send their results in: the registration has no lane and carries a mark.
ALTER TABLE registrations ADD COLUMN remote boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT registrations_remote_without_lane CHECK (NOT remote OR lane IS NULL);
