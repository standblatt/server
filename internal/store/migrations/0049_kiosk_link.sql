-- Kiosk links can be copied again: the secret is kept next to its hash (read-only display links, like
-- events.booking_code), with the display options chosen at creation. Older links keep only the hash.
ALTER TABLE kiosk_tokens ADD COLUMN secret text, ADD COLUMN params text NOT NULL DEFAULT '';
