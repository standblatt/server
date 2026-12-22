-- Announced shooters of an online booking need a birthday or a licence, not both.
ALTER TABLE booking_shooters ALTER COLUMN birthday DROP NOT NULL;
