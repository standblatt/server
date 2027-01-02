-- When the wreath card of an entry last went to a printer, so that a second print asks first. No archive trigger on
-- purpose: cards are also printed after the event is closed.
CREATE TABLE wreath_card_prints (
    entry_id   bigint PRIMARY KEY REFERENCES entries(id) ON DELETE CASCADE,
    printed_at timestamptz NOT NULL DEFAULT now()
);
