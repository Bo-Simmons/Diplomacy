-- Add the historical display overlay without inferring moves from submissions.
-- Unvisited provinces retain their authored opening affiliation in the atlas.
WITH visits AS MATERIALIZED (
    SELECT s.game_id, s.phase_number,
           regexp_replace(u->>'location', '_(l|c[0-9]+)$', '') AS province, seats.power_id
    FROM phase_snapshots s CROSS JOIN LATERAL jsonb_array_elements(s.position->'units') u
    JOIN seats ON seats.id = (u->>'seatId')::bigint
    WHERE seats.game_id = s.game_id AND left(u->>'location', 2) = 'l_'
      AND coalesce(u->'retreats', 'null'::jsonb) = 'null'::jsonb
)
UPDATE phase_snapshots s SET position = position || jsonb_build_object('territory', (
    SELECT coalesce(jsonb_object_agg(v.province, v.power_id), '{}'::jsonb)
    FROM (
        SELECT DISTINCT ON (province) province, power_id FROM visits
        WHERE game_id = s.game_id AND phase_number <= s.phase_number
        ORDER BY province, phase_number DESC
    ) v
));
