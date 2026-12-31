-- Programmes choose separately whether they show on kiosk displays (show_on_rankings) and on the public ranking.
ALTER TABLE programmes ADD COLUMN hide_on_public_ranking boolean NOT NULL DEFAULT false;
