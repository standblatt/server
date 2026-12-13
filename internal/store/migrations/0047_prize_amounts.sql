-- Prize money per rank of the special prizes of a programme, first rank first.
ALTER TABLE programmes ADD COLUMN prize_amounts numeric(8,2)[] NOT NULL DEFAULT '{}';
