-- Copying an event appended the modules in use to the chosen ones without dropping duplicates.
UPDATE events SET modules = ARRAY(SELECT m FROM unnest(modules) WITH ORDINALITY AS u(m, i) GROUP BY m ORDER BY min(i))
WHERE archived_at IS NULL AND cardinality(modules) <> (SELECT count(DISTINCT m) FROM unnest(modules) AS m);
