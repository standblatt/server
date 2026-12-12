-- A programme may give every shooter a whole-number factor (multiplier) in a range; the total is the points times it.
ALTER TABLE programmes
    ADD COLUMN multiplier_min integer,
    ADD COLUMN multiplier_max integer,
    ADD CONSTRAINT programmes_multiplier CHECK ((multiplier_min IS NULL) = (multiplier_max IS NULL)
        AND 1 <= multiplier_min AND multiplier_min <= multiplier_max);

-- The shooter's factor, the same on all their attempts at the programme.
ALTER TABLE entries ADD COLUMN multiplier integer CHECK (multiplier >= 1);
