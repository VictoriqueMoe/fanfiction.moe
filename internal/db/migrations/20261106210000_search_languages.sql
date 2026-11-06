-- +goose Up
CREATE EXTENSION IF NOT EXISTS unaccent;

CREATE TEXT SEARCH CONFIGURATION simple_unaccent (COPY = simple);
ALTER TEXT SEARCH CONFIGURATION simple_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, simple;
CREATE TEXT SEARCH CONFIGURATION arabic_unaccent (COPY = arabic);
ALTER TEXT SEARCH CONFIGURATION arabic_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, arabic_stem;
CREATE TEXT SEARCH CONFIGURATION armenian_unaccent (COPY = armenian);
ALTER TEXT SEARCH CONFIGURATION armenian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, armenian_stem;
CREATE TEXT SEARCH CONFIGURATION basque_unaccent (COPY = basque);
ALTER TEXT SEARCH CONFIGURATION basque_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, basque_stem;
CREATE TEXT SEARCH CONFIGURATION catalan_unaccent (COPY = catalan);
ALTER TEXT SEARCH CONFIGURATION catalan_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, catalan_stem;
CREATE TEXT SEARCH CONFIGURATION danish_unaccent (COPY = danish);
ALTER TEXT SEARCH CONFIGURATION danish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, danish_stem;
CREATE TEXT SEARCH CONFIGURATION dutch_unaccent (COPY = dutch);
ALTER TEXT SEARCH CONFIGURATION dutch_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, dutch_stem;
CREATE TEXT SEARCH CONFIGURATION english_unaccent (COPY = english);
ALTER TEXT SEARCH CONFIGURATION english_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, english_stem;
CREATE TEXT SEARCH CONFIGURATION estonian_unaccent (COPY = estonian);
ALTER TEXT SEARCH CONFIGURATION estonian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, estonian_stem;
CREATE TEXT SEARCH CONFIGURATION finnish_unaccent (COPY = finnish);
ALTER TEXT SEARCH CONFIGURATION finnish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, finnish_stem;
CREATE TEXT SEARCH CONFIGURATION french_unaccent (COPY = french);
ALTER TEXT SEARCH CONFIGURATION french_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, french_stem;
CREATE TEXT SEARCH CONFIGURATION german_unaccent (COPY = german);
ALTER TEXT SEARCH CONFIGURATION german_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, german_stem;
CREATE TEXT SEARCH CONFIGURATION greek_unaccent (COPY = greek);
ALTER TEXT SEARCH CONFIGURATION greek_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, greek_stem;
CREATE TEXT SEARCH CONFIGURATION hindi_unaccent (COPY = hindi);
ALTER TEXT SEARCH CONFIGURATION hindi_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, hindi_stem;
CREATE TEXT SEARCH CONFIGURATION hungarian_unaccent (COPY = hungarian);
ALTER TEXT SEARCH CONFIGURATION hungarian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, hungarian_stem;
CREATE TEXT SEARCH CONFIGURATION indonesian_unaccent (COPY = indonesian);
ALTER TEXT SEARCH CONFIGURATION indonesian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, indonesian_stem;
CREATE TEXT SEARCH CONFIGURATION irish_unaccent (COPY = irish);
ALTER TEXT SEARCH CONFIGURATION irish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, irish_stem;
CREATE TEXT SEARCH CONFIGURATION italian_unaccent (COPY = italian);
ALTER TEXT SEARCH CONFIGURATION italian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, italian_stem;
CREATE TEXT SEARCH CONFIGURATION lithuanian_unaccent (COPY = lithuanian);
ALTER TEXT SEARCH CONFIGURATION lithuanian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, lithuanian_stem;
CREATE TEXT SEARCH CONFIGURATION nepali_unaccent (COPY = nepali);
ALTER TEXT SEARCH CONFIGURATION nepali_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, nepali_stem;
CREATE TEXT SEARCH CONFIGURATION norwegian_unaccent (COPY = norwegian);
ALTER TEXT SEARCH CONFIGURATION norwegian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, norwegian_stem;
CREATE TEXT SEARCH CONFIGURATION portuguese_unaccent (COPY = portuguese);
ALTER TEXT SEARCH CONFIGURATION portuguese_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, portuguese_stem;
CREATE TEXT SEARCH CONFIGURATION romanian_unaccent (COPY = romanian);
ALTER TEXT SEARCH CONFIGURATION romanian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, romanian_stem;
CREATE TEXT SEARCH CONFIGURATION russian_unaccent (COPY = russian);
ALTER TEXT SEARCH CONFIGURATION russian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, russian_stem;
CREATE TEXT SEARCH CONFIGURATION serbian_unaccent (COPY = serbian);
ALTER TEXT SEARCH CONFIGURATION serbian_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, serbian_stem;
CREATE TEXT SEARCH CONFIGURATION spanish_unaccent (COPY = spanish);
ALTER TEXT SEARCH CONFIGURATION spanish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, spanish_stem;
CREATE TEXT SEARCH CONFIGURATION swedish_unaccent (COPY = swedish);
ALTER TEXT SEARCH CONFIGURATION swedish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, swedish_stem;
CREATE TEXT SEARCH CONFIGURATION tamil_unaccent (COPY = tamil);
ALTER TEXT SEARCH CONFIGURATION tamil_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, tamil_stem;
CREATE TEXT SEARCH CONFIGURATION turkish_unaccent (COPY = turkish);
ALTER TEXT SEARCH CONFIGURATION turkish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, turkish_stem;
CREATE TEXT SEARCH CONFIGURATION yiddish_unaccent (COPY = yiddish);
ALTER TEXT SEARCH CONFIGURATION yiddish_unaccent ALTER MAPPING FOR word, hword, hword_part WITH unaccent, yiddish_stem;

UPDATE languages SET search_config = (search_config::text || '_unaccent')::regconfig;

INSERT INTO languages (code, name, search_config) VALUES
    ('af', 'Afrikaans', 'simple_unaccent'),
    ('sq', 'Albanian', 'simple_unaccent'),
    ('am', 'Amharic', 'simple_unaccent'),
    ('hy', 'Armenian', 'armenian_unaccent'),
    ('az', 'Azerbaijani', 'simple_unaccent'),
    ('eu', 'Basque', 'basque_unaccent'),
    ('be', 'Belarusian', 'simple_unaccent'),
    ('bn', 'Bengali', 'simple_unaccent'),
    ('bs', 'Bosnian', 'simple_unaccent'),
    ('bg', 'Bulgarian', 'simple_unaccent'),
    ('my', 'Burmese', 'simple_unaccent'),
    ('hr', 'Croatian', 'simple_unaccent'),
    ('et', 'Estonian', 'estonian_unaccent'),
    ('gl', 'Galician', 'simple_unaccent'),
    ('ka', 'Georgian', 'simple_unaccent'),
    ('gu', 'Gujarati', 'simple_unaccent'),
    ('ha', 'Hausa', 'simple_unaccent'),
    ('is', 'Icelandic', 'simple_unaccent'),
    ('jv', 'Javanese', 'simple_unaccent'),
    ('kn', 'Kannada', 'simple_unaccent'),
    ('kk', 'Kazakh', 'simple_unaccent'),
    ('km', 'Khmer', 'simple_unaccent'),
    ('ku', 'Kurdish', 'simple_unaccent'),
    ('lo', 'Lao', 'simple_unaccent'),
    ('lv', 'Latvian', 'simple_unaccent'),
    ('mk', 'Macedonian', 'simple_unaccent'),
    ('ms', 'Malay', 'simple_unaccent'),
    ('ml', 'Malayalam', 'simple_unaccent'),
    ('mr', 'Marathi', 'simple_unaccent'),
    ('mn', 'Mongolian', 'simple_unaccent'),
    ('ne', 'Nepali', 'nepali_unaccent'),
    ('fa', 'Persian', 'simple_unaccent'),
    ('pa', 'Punjabi', 'simple_unaccent'),
    ('si', 'Sinhala', 'simple_unaccent'),
    ('sk', 'Slovak', 'simple_unaccent'),
    ('sl', 'Slovenian', 'simple_unaccent'),
    ('sw', 'Swahili', 'simple_unaccent'),
    ('te', 'Telugu', 'simple_unaccent'),
    ('ur', 'Urdu', 'simple_unaccent'),
    ('uz', 'Uzbek', 'simple_unaccent'),
    ('cy', 'Welsh', 'simple_unaccent'),
    ('yi', 'Yiddish', 'yiddish_unaccent'),
    ('yo', 'Yoruba', 'simple_unaccent'),
    ('zu', 'Zulu', 'simple_unaccent');

ALTER TABLE fanfics ALTER COLUMN search_vector SET EXPRESSION AS (
    setweight(to_tsvector(CASE language
        WHEN 'ar' THEN 'arabic_unaccent'::regconfig
        WHEN 'hy' THEN 'armenian_unaccent'::regconfig
        WHEN 'eu' THEN 'basque_unaccent'::regconfig
        WHEN 'ca' THEN 'catalan_unaccent'::regconfig
        WHEN 'da' THEN 'danish_unaccent'::regconfig
        WHEN 'nl' THEN 'dutch_unaccent'::regconfig
        WHEN 'en' THEN 'english_unaccent'::regconfig
        WHEN 'et' THEN 'estonian_unaccent'::regconfig
        WHEN 'fi' THEN 'finnish_unaccent'::regconfig
        WHEN 'fr' THEN 'french_unaccent'::regconfig
        WHEN 'de' THEN 'german_unaccent'::regconfig
        WHEN 'el' THEN 'greek_unaccent'::regconfig
        WHEN 'hi' THEN 'hindi_unaccent'::regconfig
        WHEN 'hu' THEN 'hungarian_unaccent'::regconfig
        WHEN 'id' THEN 'indonesian_unaccent'::regconfig
        WHEN 'ga' THEN 'irish_unaccent'::regconfig
        WHEN 'it' THEN 'italian_unaccent'::regconfig
        WHEN 'lt' THEN 'lithuanian_unaccent'::regconfig
        WHEN 'ne' THEN 'nepali_unaccent'::regconfig
        WHEN 'no' THEN 'norwegian_unaccent'::regconfig
        WHEN 'pt' THEN 'portuguese_unaccent'::regconfig
        WHEN 'ro' THEN 'romanian_unaccent'::regconfig
        WHEN 'ru' THEN 'russian_unaccent'::regconfig
        WHEN 'sr' THEN 'serbian_unaccent'::regconfig
        WHEN 'es' THEN 'spanish_unaccent'::regconfig
        WHEN 'sv' THEN 'swedish_unaccent'::regconfig
        WHEN 'ta' THEN 'tamil_unaccent'::regconfig
        WHEN 'tr' THEN 'turkish_unaccent'::regconfig
        WHEN 'yi' THEN 'yiddish_unaccent'::regconfig
        ELSE 'simple_unaccent'::regconfig
    END, coalesce(title, '')), 'A') ||
    setweight(to_tsvector(CASE language
        WHEN 'ar' THEN 'arabic_unaccent'::regconfig
        WHEN 'hy' THEN 'armenian_unaccent'::regconfig
        WHEN 'eu' THEN 'basque_unaccent'::regconfig
        WHEN 'ca' THEN 'catalan_unaccent'::regconfig
        WHEN 'da' THEN 'danish_unaccent'::regconfig
        WHEN 'nl' THEN 'dutch_unaccent'::regconfig
        WHEN 'en' THEN 'english_unaccent'::regconfig
        WHEN 'et' THEN 'estonian_unaccent'::regconfig
        WHEN 'fi' THEN 'finnish_unaccent'::regconfig
        WHEN 'fr' THEN 'french_unaccent'::regconfig
        WHEN 'de' THEN 'german_unaccent'::regconfig
        WHEN 'el' THEN 'greek_unaccent'::regconfig
        WHEN 'hi' THEN 'hindi_unaccent'::regconfig
        WHEN 'hu' THEN 'hungarian_unaccent'::regconfig
        WHEN 'id' THEN 'indonesian_unaccent'::regconfig
        WHEN 'ga' THEN 'irish_unaccent'::regconfig
        WHEN 'it' THEN 'italian_unaccent'::regconfig
        WHEN 'lt' THEN 'lithuanian_unaccent'::regconfig
        WHEN 'ne' THEN 'nepali_unaccent'::regconfig
        WHEN 'no' THEN 'norwegian_unaccent'::regconfig
        WHEN 'pt' THEN 'portuguese_unaccent'::regconfig
        WHEN 'ro' THEN 'romanian_unaccent'::regconfig
        WHEN 'ru' THEN 'russian_unaccent'::regconfig
        WHEN 'sr' THEN 'serbian_unaccent'::regconfig
        WHEN 'es' THEN 'spanish_unaccent'::regconfig
        WHEN 'sv' THEN 'swedish_unaccent'::regconfig
        WHEN 'ta' THEN 'tamil_unaccent'::regconfig
        WHEN 'tr' THEN 'turkish_unaccent'::regconfig
        WHEN 'yi' THEN 'yiddish_unaccent'::regconfig
        ELSE 'simple_unaccent'::regconfig
    END, coalesce(summary, '')), 'B') ||
    setweight(to_tsvector('simple_unaccent', coalesce(title, '')), 'C') ||
    setweight(to_tsvector('simple_unaccent', coalesce(summary, '')), 'D')
);

ALTER TABLE fanfic_tags ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple_unaccent', coalesce(tag::text, '')));
ALTER TABLE categories ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple_unaccent', coalesce(name::text, '')));
ALTER TABLE category_aliases ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple_unaccent', coalesce(alias::text, '')));
ALTER TABLE characters ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple_unaccent', coalesce(name::text, '')));
ALTER TABLE character_aliases ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple_unaccent', coalesce(alias::text, '')));
ALTER TABLE users ALTER COLUMN search_vector SET EXPRESSION AS (
    setweight(to_tsvector('simple_unaccent', coalesce(display_name, '')), 'A') ||
    setweight(to_tsvector('simple_unaccent', coalesce(username, '')), 'A') ||
    setweight(to_tsvector('simple_unaccent', coalesce(bio, '')), 'B')
);

CREATE INDEX idx_fanfics_summary_trgm ON fanfics USING GIN (summary gin_trgm_ops) WITH (fastupdate = off);

-- +goose Down
DROP INDEX idx_fanfics_summary_trgm;

ALTER TABLE users ALTER COLUMN search_vector SET EXPRESSION AS (
    setweight(to_tsvector('simple', coalesce(display_name, '')), 'A') ||
    setweight(to_tsvector('simple', coalesce(username, '')), 'A') ||
    setweight(to_tsvector('simple', coalesce(bio, '')), 'B')
);
ALTER TABLE character_aliases ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple', coalesce(alias::text, '')));
ALTER TABLE characters ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple', coalesce(name::text, '')));
ALTER TABLE category_aliases ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple', coalesce(alias::text, '')));
ALTER TABLE categories ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple', coalesce(name::text, '')));
ALTER TABLE fanfic_tags ALTER COLUMN search_vector SET EXPRESSION AS (to_tsvector('simple', coalesce(tag::text, '')));

ALTER TABLE fanfics ALTER COLUMN search_vector SET EXPRESSION AS (
    setweight(to_tsvector(CASE language
        WHEN 'ar' THEN 'arabic'::regconfig
        WHEN 'ca' THEN 'catalan'::regconfig
        WHEN 'da' THEN 'danish'::regconfig
        WHEN 'nl' THEN 'dutch'::regconfig
        WHEN 'en' THEN 'english'::regconfig
        WHEN 'fi' THEN 'finnish'::regconfig
        WHEN 'fr' THEN 'french'::regconfig
        WHEN 'de' THEN 'german'::regconfig
        WHEN 'el' THEN 'greek'::regconfig
        WHEN 'hi' THEN 'hindi'::regconfig
        WHEN 'hu' THEN 'hungarian'::regconfig
        WHEN 'id' THEN 'indonesian'::regconfig
        WHEN 'ga' THEN 'irish'::regconfig
        WHEN 'it' THEN 'italian'::regconfig
        WHEN 'lt' THEN 'lithuanian'::regconfig
        WHEN 'no' THEN 'norwegian'::regconfig
        WHEN 'pt' THEN 'portuguese'::regconfig
        WHEN 'ro' THEN 'romanian'::regconfig
        WHEN 'ru' THEN 'russian'::regconfig
        WHEN 'sr' THEN 'serbian'::regconfig
        WHEN 'es' THEN 'spanish'::regconfig
        WHEN 'sv' THEN 'swedish'::regconfig
        WHEN 'ta' THEN 'tamil'::regconfig
        WHEN 'tr' THEN 'turkish'::regconfig
        ELSE 'simple'::regconfig
    END, coalesce(title, '')), 'A') ||
    setweight(to_tsvector(CASE language
        WHEN 'ar' THEN 'arabic'::regconfig
        WHEN 'ca' THEN 'catalan'::regconfig
        WHEN 'da' THEN 'danish'::regconfig
        WHEN 'nl' THEN 'dutch'::regconfig
        WHEN 'en' THEN 'english'::regconfig
        WHEN 'fi' THEN 'finnish'::regconfig
        WHEN 'fr' THEN 'french'::regconfig
        WHEN 'de' THEN 'german'::regconfig
        WHEN 'el' THEN 'greek'::regconfig
        WHEN 'hi' THEN 'hindi'::regconfig
        WHEN 'hu' THEN 'hungarian'::regconfig
        WHEN 'id' THEN 'indonesian'::regconfig
        WHEN 'ga' THEN 'irish'::regconfig
        WHEN 'it' THEN 'italian'::regconfig
        WHEN 'lt' THEN 'lithuanian'::regconfig
        WHEN 'no' THEN 'norwegian'::regconfig
        WHEN 'pt' THEN 'portuguese'::regconfig
        WHEN 'ro' THEN 'romanian'::regconfig
        WHEN 'ru' THEN 'russian'::regconfig
        WHEN 'sr' THEN 'serbian'::regconfig
        WHEN 'es' THEN 'spanish'::regconfig
        WHEN 'sv' THEN 'swedish'::regconfig
        WHEN 'ta' THEN 'tamil'::regconfig
        WHEN 'tr' THEN 'turkish'::regconfig
        ELSE 'simple'::regconfig
    END, coalesce(summary, '')), 'B') ||
    setweight(to_tsvector('simple', coalesce(title, '')), 'C') ||
    setweight(to_tsvector('simple', coalesce(summary, '')), 'D')
);

UPDATE fanfics SET language = 'en' WHERE language IN ('af', 'sq', 'am', 'hy', 'az', 'eu', 'be', 'bn', 'bs', 'bg', 'my', 'hr', 'et', 'gl', 'ka', 'gu', 'ha', 'is', 'jv', 'kn', 'kk', 'km', 'ku', 'lo', 'lv', 'mk', 'ms', 'ml', 'mr', 'mn', 'ne', 'fa', 'pa', 'si', 'sk', 'sl', 'sw', 'te', 'ur', 'uz', 'cy', 'yi', 'yo', 'zu');
DELETE FROM languages WHERE code IN ('af', 'sq', 'am', 'hy', 'az', 'eu', 'be', 'bn', 'bs', 'bg', 'my', 'hr', 'et', 'gl', 'ka', 'gu', 'ha', 'is', 'jv', 'kn', 'kk', 'km', 'ku', 'lo', 'lv', 'mk', 'ms', 'ml', 'mr', 'mn', 'ne', 'fa', 'pa', 'si', 'sk', 'sl', 'sw', 'te', 'ur', 'uz', 'cy', 'yi', 'yo', 'zu');
UPDATE languages SET search_config = replace(search_config::text, '_unaccent', '')::regconfig;

DROP TEXT SEARCH CONFIGURATION yiddish_unaccent;
DROP TEXT SEARCH CONFIGURATION turkish_unaccent;
DROP TEXT SEARCH CONFIGURATION tamil_unaccent;
DROP TEXT SEARCH CONFIGURATION swedish_unaccent;
DROP TEXT SEARCH CONFIGURATION spanish_unaccent;
DROP TEXT SEARCH CONFIGURATION serbian_unaccent;
DROP TEXT SEARCH CONFIGURATION russian_unaccent;
DROP TEXT SEARCH CONFIGURATION romanian_unaccent;
DROP TEXT SEARCH CONFIGURATION portuguese_unaccent;
DROP TEXT SEARCH CONFIGURATION norwegian_unaccent;
DROP TEXT SEARCH CONFIGURATION nepali_unaccent;
DROP TEXT SEARCH CONFIGURATION lithuanian_unaccent;
DROP TEXT SEARCH CONFIGURATION italian_unaccent;
DROP TEXT SEARCH CONFIGURATION irish_unaccent;
DROP TEXT SEARCH CONFIGURATION indonesian_unaccent;
DROP TEXT SEARCH CONFIGURATION hungarian_unaccent;
DROP TEXT SEARCH CONFIGURATION hindi_unaccent;
DROP TEXT SEARCH CONFIGURATION greek_unaccent;
DROP TEXT SEARCH CONFIGURATION german_unaccent;
DROP TEXT SEARCH CONFIGURATION french_unaccent;
DROP TEXT SEARCH CONFIGURATION finnish_unaccent;
DROP TEXT SEARCH CONFIGURATION estonian_unaccent;
DROP TEXT SEARCH CONFIGURATION english_unaccent;
DROP TEXT SEARCH CONFIGURATION dutch_unaccent;
DROP TEXT SEARCH CONFIGURATION danish_unaccent;
DROP TEXT SEARCH CONFIGURATION catalan_unaccent;
DROP TEXT SEARCH CONFIGURATION basque_unaccent;
DROP TEXT SEARCH CONFIGURATION armenian_unaccent;
DROP TEXT SEARCH CONFIGURATION arabic_unaccent;
DROP TEXT SEARCH CONFIGURATION simple_unaccent;

DROP EXTENSION IF EXISTS unaccent;
