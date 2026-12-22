-- +goose Up
-- Provisional list (D4). Admins can add or rename regions; ids must stay stable.
INSERT INTO catalog_regions (id, name_om, name_en, kind, sort) VALUES
    ('arsii',        'Arsii',            'Arsi',             'region',   10),
    ('baalee',       'Baalee',           'Bale',             'region',   20),
    ('booranaa',     'Booranaa',         'Borana',           'region',   30),
    ('gujii',        'Gujii',            'Guji',             'region',   40),
    ('harargee',     'Harargee',         'Hararghe',         'region',   50),
    ('iluu-abbaa-booraa', 'Iluu Abbaa Booraa', 'Illubabor',  'region',   60),
    ('jimmaa',       'Jimmaa',           'Jimma',            'region',   70),
    ('kamisee',      'Kamisee',          'Kemise',           'region',   80),
    ('karrayyuu',    'Karrayyuu',        'Karrayyu',         'region',   90),
    ('shawaa',       'Shawaa',           'Shewa',            'region',  100),
    ('wallaggaa',    'Wallaggaa',        'Wollega',          'region',  110),
    ('wallo',        'Wallo',            'Wollo',            'region',  120),
    ('raayyaa',      'Raayyaa',          'Raya',             'region',  130),
    ('keeniyaa',     'Keeniyaa',         'Kenya',            'region',  140),
    ('diaspora',     'Biyya Alaa',       'Diaspora',         'diaspora', 900),
    ('other',        'Kan biroo / hin ibsamne', 'Other / not stated', 'other', 999);

-- +goose Down
DELETE FROM catalog_regions;
