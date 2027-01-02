-- Wreath cards printed before 0053, taken from the print jobs of the last seven days. A job names only the event and
-- the shooter, so every wreath card of that shooter at the event counts as printed: one question too many is better
-- than a second card. Jobs after 0053 are left out, they are recorded per entry; the five minutes cover the old pod
-- that still ran during the update.
INSERT INTO wreath_card_prints (entry_id, printed_at)
SELECT e.id, max(j.created_at)
FROM print_jobs j
JOIN entries e ON e.tenant_id = j.tenant_id AND e.event_id = j.event_id
JOIN award_tiers a ON a.id = e.award_tier_id AND a.kind = 'card'
JOIN shooters s ON s.id = e.shooter_id AND s.tenant_id = e.tenant_id
WHERE j.document = 'wreath_card' AND j.status <> 'failed'
    AND j.created_at < (SELECT applied_at + interval '5 minutes' FROM schema_migrations WHERE version = '0053_wreath_card_prints.sql')
    AND j.title IN (SELECT t || ' ' || s.lastname || ' ' || s.firstname FROM unnest(ARRAY['Wreath card', 'Kranzkarte', 'Carte-couronne', 'Carta corona']) AS t)
GROUP BY e.id
ON CONFLICT (entry_id) DO NOTHING;
