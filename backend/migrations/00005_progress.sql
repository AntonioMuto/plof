-- Livelli ed obiettivi (spec §6.2, §7.2, ACC-06, ACC-07).
-- Le regole degli obiettivi stanno nel codice (internal/progress); qui premi e oggetti.

-- +goose Up
-- esperienza già data, per causa (round, match, giornata): rende l'assegnazione idempotente
CREATE TABLE xp_events (
    key         text PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    xp          int NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX xp_events_user ON xp_events (user_id, created_at);

INSERT INTO items (id, category, rarity, price_coins, unlock_rule, asset_url) VALUES
    -- un oggetto ogni 5 livelli (spec §7.2)
    ('avatar-level-5',  'avatar', 'rare',      NULL, '{"level": 5}',  'items/avatar-level-5.zip'),
    ('tile-level-10',   'tile',   'rare',      NULL, '{"level": 10}', 'items/tile-level-10.zip'),
    ('trail-level-15',  'trail',  'rare',      NULL, '{"level": 15}', 'items/trail-level-15.zip'),
    ('table-level-20',  'table',  'epic',      NULL, '{"level": 20}', 'items/table-level-20.zip'),
    ('frame-level-25',  'frame',  'epic',      NULL, '{"level": 25}', 'items/frame-level-25.zip'),
    ('fx-level-30',     'effect', 'epic',      NULL, '{"level": 30}', 'items/fx-level-30.zip'),
    ('avatar-level-40', 'avatar', 'legendary', NULL, '{"level": 40}', 'items/avatar-level-40.zip'),
    ('tile-level-50',   'tile',   'legendary', NULL, '{"level": 50}', 'items/tile-level-50.zip'),
    -- premi degli obiettivi
    ('avatar-wordsmith', 'avatar', 'rare', NULL, '{"achievement": "word-8"}', 'items/avatar-wordsmith.zip'),
    ('title-professor',  'title',  'legendary', NULL, '{"achievement": "bot-6"}', NULL);

INSERT INTO achievements (id, rule, reward_item, reward_coins) VALUES
    ('first-win',    '{"wins": 1}',               NULL,               50),
    ('win-10',       '{"wins": 10}',              NULL,               100),
    ('win-50',       '{"wins": 50}',              'tile-gold',        300),
    ('word-8',       '{"word_letters": 8}',       'avatar-wordsmith', 150),
    ('round-100',    '{"round_points": 100}',     NULL,               100),
    ('vowels',       '{"word_vowels": 5}',        'title-vowel-king', 200),
    ('z-words',      '{"z_words": 25}',           'title-z-hunter',   200),
    ('daily-podium', '{"daily_rank": 3}',         NULL,               150),
    ('streak-7',     '{"streak": 7}',             NULL,               150),
    ('bot-6',        '{"bot_level": 6}',          'title-professor',  300),
    ('friends-5',    '{"friends": 5}',            NULL,               50);

-- +goose Down
DROP TABLE xp_events;
UPDATE users SET xp = 0, level = 1;
DELETE FROM user_achievements;
DELETE FROM achievements;
UPDATE users SET title_id = NULL WHERE title_id = 'title-professor';
UPDATE users SET avatar_id = 'avatar-01' WHERE avatar_id IN ('avatar-level-5', 'avatar-level-40', 'avatar-wordsmith');
UPDATE equipped SET tile = NULL WHERE tile IN ('tile-level-10', 'tile-level-50');
UPDATE equipped SET trail = NULL WHERE trail = 'trail-level-15';
UPDATE equipped SET table_bg = NULL WHERE table_bg = 'table-level-20';
UPDATE equipped SET frame = NULL WHERE frame = 'frame-level-25';
UPDATE equipped SET word_fx = NULL WHERE word_fx = 'fx-level-30';
DELETE FROM inventory WHERE item_id IN ('avatar-level-5', 'tile-level-10', 'trail-level-15', 'table-level-20',
    'frame-level-25', 'fx-level-30', 'avatar-level-40', 'tile-level-50', 'avatar-wordsmith', 'title-professor');
DELETE FROM items WHERE id IN ('avatar-level-5', 'tile-level-10', 'trail-level-15', 'table-level-20',
    'frame-level-25', 'fx-level-30', 'avatar-level-40', 'tile-level-50', 'avatar-wordsmith', 'title-professor');
