\set ON_ERROR_STOP on
-- Refresh planner statistics before comparing the same catalog queries.
ANALYZE corpora;
EXPLAIN (ANALYZE, BUFFERS)
 SELECT * FROM corpora WHERE status = 'опубликован' AND word_count >= 119980 ORDER BY id LIMIT 6;
EXPLAIN (ANALYZE, BUFFERS)
 SELECT count(*) FROM corpora WHERE status = 'опубликован' AND word_count >= 119980;
BEGIN;
DROP INDEX idx_published_corpus_word_count;
EXPLAIN (ANALYZE, BUFFERS)
 SELECT * FROM corpora WHERE status = 'опубликован' AND word_count >= 119980 ORDER BY id LIMIT 6;
EXPLAIN (ANALYZE, BUFFERS)
 SELECT count(*) FROM corpora WHERE status = 'опубликован' AND word_count >= 119980;
ROLLBACK;
