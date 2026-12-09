\set ON_ERROR_STOP on
BEGIN;
SELECT pg_advisory_xact_lock(hashtext('attributor.corpus-image-demo'));
WITH examples(name, word_count, description, description_en) AS (VALUES
 ('А. С. Пушкин — Сказка о рыбаке и рыбке', 200001, 'Сказка в стихах о рыбаке и золотой рыбке.', 'A fisherman casts his net into the sea and catches a magical golden fish.'),
 ('А. С. Пушкин — Зимнее утро', 200002, 'Стихотворение о зимнем утре.', 'Bright winter sunlight illuminates a snowy field and a dark forest.'),
 ('А. С. Пушкин — Анчар', 200003, 'Стихотворение о ядовитом дереве в пустыне.', 'A solitary poisonous tree stands in a dry and barren desert.'),
 ('А. С. Пушкин — Медный всадник', 200004, 'Поэма о наводнении и памятнике Петру I.', 'A bronze horse and rider overlook a flooded city and a raging river.'),
 ('А. С. Пушкин — Сказка о золотом петушке', 200005, 'Сказка о золотом петушке, предупреждающем царя об опасности.', 'A golden rooster watches from a tall spire above a royal palace.'),
 ('А. С. Пушкин — Руслан и Людмила', 200006, 'Поэма с прологом о лукоморье.', 'A black cat walks on a golden chain around a large green oak tree.')
)
INSERT INTO corpora (creator_id, name, word_count, prep_percent, description, description_en, status, date_create, date_finish)
SELECT 1, name, word_count, 8, description, description_en, 'опубликован', now(), now()
FROM examples
WHERE NOT EXISTS (SELECT 1 FROM corpora WHERE corpora.creator_id = 1 AND corpora.name = examples.name);
COMMIT;
