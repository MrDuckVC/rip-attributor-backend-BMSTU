\set ON_ERROR_STOP on
BEGIN;
SELECT pg_advisory_xact_lock(hashtext('attributor.corpus-index-demo'));
INSERT INTO corpora (creator_id, name, word_count, prep_percent, description, status, date_create, date_finish)
SELECT 1, 'Корпус для показа индекса №' || n, n, 8, 'Синтетический корпус для проверки фильтра по количеству слов.', 'опубликован', now(), now()
FROM generate_series(1, 120000) AS demo(n)
WHERE NOT EXISTS (
 SELECT 1 FROM corpora WHERE creator_id = 1 AND name = 'Корпус для показа индекса №' || n
);
ANALYZE corpora;
COMMIT;
