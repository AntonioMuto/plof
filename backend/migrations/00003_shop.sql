-- Negozio e personalizzazione (spec §6.4, §7): catalogo iniziale degli oggetti.
-- Prezzi indicativi della spec: comune 500-1.500, rara 3.000-6.000, epica 10.000-20.000,
-- leggendaria non in vendita. Nomi e prezzi sono una proposta da tarare.
-- unlock_rule: {"free": true} = posseduto da tutti; altrimenti come si ottiene se non si compra.

-- +goose Up
INSERT INTO items (id, category, rarity, price_coins, unlock_rule, asset_url) VALUES
    -- avatar gratuiti (spec §7.4: 6-8 all'inizio)
    ('avatar-01', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-01.zip'),
    ('avatar-02', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-02.zip'),
    ('avatar-03', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-03.zip'),
    ('avatar-04', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-04.zip'),
    ('avatar-05', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-05.zip'),
    ('avatar-06', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-06.zip'),
    ('avatar-07', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-07.zip'),
    ('avatar-08', 'avatar', 'common', NULL, '{"free": true}', 'items/avatar-08.zip'),
    -- avatar in vendita
    ('avatar-fox',      'avatar', 'common', 800,  NULL, 'items/avatar-fox.zip'),
    ('avatar-owl',      'avatar', 'common', 800,  NULL, 'items/avatar-owl.zip'),
    ('avatar-letter-z', 'avatar', 'rare',   3000, NULL, 'items/avatar-letter-z.zip'),
    ('avatar-astronaut','avatar', 'epic',   12000, NULL, 'items/avatar-astronaut.zip'),
    -- tessere
    ('tile-paper',   'tile', 'common', 600,   NULL, 'items/tile-paper.zip'),
    ('tile-wood',    'tile', 'common', 900,   NULL, 'items/tile-wood.zip'),
    ('tile-pixel',   'tile', 'common', 1200,  NULL, 'items/tile-pixel.zip'),
    ('tile-biscuit', 'tile', 'rare',   3000,  NULL, 'items/tile-biscuit.zip'),
    ('tile-marble',  'tile', 'rare',   4500,  NULL, 'items/tile-marble.zip'),
    ('tile-neon',    'tile', 'rare',   6000,  NULL, 'items/tile-neon.zip'),
    ('tile-glass',   'tile', 'epic',   12000, NULL, 'items/tile-glass.zip'),
    ('tile-gold',    'tile', 'legendary', NULL, '{"achievement": "win-50"}', 'items/tile-gold.zip'),
    -- tavolo
    ('table-chalkboard', 'table', 'common', 700,   NULL, 'items/table-chalkboard.zip'),
    ('table-beach',      'table', 'rare',   3500,  NULL, 'items/table-beach.zip'),
    ('table-starry',     'table', 'epic',   10000, NULL, 'items/table-starry.zip'),
    -- scia del dito
    ('trail-ink',   'trail', 'common', 800,  NULL, 'items/trail-ink.zip'),
    ('trail-stars', 'trail', 'common', 1000, NULL, 'items/trail-stars.zip'),
    ('trail-fire',  'trail', 'rare',   3000, NULL, 'items/trail-fire.zip'),
    -- animazione di caduta
    ('drop-fade',    'drop', 'common', 500,  NULL, 'items/drop-fade.zip'),
    ('drop-feather', 'drop', 'common', 600,  NULL, 'items/drop-feather.zip'),
    -- effetto parola lunga
    ('fx-confetti',  'effect', 'common', 1000, NULL, 'items/fx-confetti.zip'),
    ('fx-fireworks', 'effect', 'rare',   4000, NULL, 'items/fx-fireworks.zip'),
    -- cornici
    ('frame-silver',         'frame', 'rare',      5000,  NULL, 'items/frame-silver.zip'),
    ('frame-gold',           'frame', 'epic',      15000, NULL, 'items/frame-gold.zip'),
    ('frame-daily-champion', 'frame', 'legendary', NULL, '{"daily": 1}', 'items/frame-daily-champion.zip'),
    -- titoli (da obiettivi)
    ('title-vowel-king', 'title', 'legendary', NULL, '{"achievement": "vowels"}', NULL),
    ('title-z-hunter',   'title', 'legendary', NULL, '{"achievement": "z-words"}', NULL);

-- +goose Down
DELETE FROM shop_rotation;
DELETE FROM inventory;
UPDATE equipped SET tile = NULL, table_bg = NULL, trail = NULL, drop_anim = NULL, word_fx = NULL,
    avatar = NULL, frame = NULL, title = NULL;
UPDATE achievements SET reward_item = NULL;
UPDATE users SET title_id = NULL;
DELETE FROM items;
