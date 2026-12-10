-- Schema iniziale di Plof! (spec §11).
-- Regole: ogni movimento di rubini passa da wallet_tx nella stessa transazione che aggiorna
-- wallets; i premi usano chiavi di idempotenza; il seme non esce mai dalle API.

-- +goose Up

-- ------------------------------------------------------------------ utenti e accesso

CREATE TABLE users (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    google_sub      text UNIQUE,                       -- NULL dopo l'eliminazione dell'account
    nickname        text NOT NULL,
    avatar_id       text NOT NULL DEFAULT 'avatar-01',
    birth_year      int CHECK (birth_year BETWEEN 1900 AND 2100),
    ui_lang         text NOT NULL DEFAULT 'it' CHECK (ui_lang IN ('it', 'en')),
    game_lang       text NOT NULL DEFAULT 'it' CHECK (game_lang IN ('it', 'en')),
    is_bot          boolean NOT NULL DEFAULT false,
    bot_level       int,
    level           int NOT NULL DEFAULT 1,
    xp              int NOT NULL DEFAULT 0,
    title_id        text,
    profile_private boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now(),
    deleted_at      timestamptz
);
CREATE UNIQUE INDEX users_nickname_ci ON users (lower(nickname));

CREATE TABLE refresh_tokens (
    id          bigserial PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash  bytea NOT NULL UNIQUE,                 -- sha256 del token: il token in chiaro non si salva
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL,
    revoked_at  timestamptz
);
CREATE INDEX refresh_tokens_user ON refresh_tokens (user_id);

CREATE TABLE ratings (                                 -- Glicko-2, separato per lingua (spec §4.5)
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lang        text NOT NULL CHECK (lang IN ('it', 'en')),
    rating      double precision NOT NULL DEFAULT 1500,
    rating_dev  double precision NOT NULL DEFAULT 350,
    volatility  double precision NOT NULL DEFAULT 0.06,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lang)
);

-- ------------------------------------------------------------------ rubini

CREATE TABLE wallets (
    user_id     uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    coins       bigint NOT NULL DEFAULT 0 CHECK (coins >= 0),
    locked      bigint NOT NULL DEFAULT 0 CHECK (locked >= 0), -- poste in escrow della Sfida a rubini
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE wallet_tx (                               -- registro a sola aggiunta
    id               bigserial PRIMARY KEY,
    user_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    amount           bigint NOT NULL,
    balance_after    bigint NOT NULL,
    reason           text NOT NULL,                    -- welcome, match_win, daily_prize, shop_buy, stake_lock...
    ref_type         text,
    ref_id           uuid,
    idempotency_key  text NOT NULL UNIQUE,             -- es. daily:2027-01-15:it:<user>
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX wallet_tx_user ON wallet_tx (user_id, created_at DESC);

-- ------------------------------------------------------------------ partite

CREATE TABLE matches (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lang         text NOT NULL CHECK (lang IN ('it', 'en')),
    mode         text NOT NULL CHECK (mode IN ('friend', 'random', 'bot', 'rubies')),
    variant      text NOT NULL DEFAULT 'classic' CHECK (variant IN ('classic', 'crazy')),
    player_a     uuid NOT NULL REFERENCES users (id),
    player_b     uuid REFERENCES users (id),
    status       text NOT NULL CHECK (status IN ('pending', 'active', 'finished', 'expired', 'declined', 'void')),
    stake        int NOT NULL DEFAULT 0 CHECK (stake >= 0),
    winner       uuid REFERENCES users (id),
    rounds_a     smallint NOT NULL DEFAULT 0,
    rounds_b     smallint NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    finished_at  timestamptz,
    CHECK (mode = 'rubies' OR stake = 0)
);
CREATE INDEX matches_player_a ON matches (player_a, status);
CREATE INDEX matches_player_b ON matches (player_b, status);

CREATE TABLE game_config (                             -- parametri di gioco per lingua (spec §3, §4.5)
    version     int NOT NULL,
    lang        text NOT NULL CHECK (lang IN ('it', 'en')),
    json        jsonb NOT NULL,
    active      boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (version, lang)
);
CREATE UNIQUE INDEX game_config_one_active ON game_config (lang) WHERE active;

CREATE TABLE rounds (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id        uuid NOT NULL REFERENCES matches (id) ON DELETE CASCADE,
    round_no        smallint NOT NULL CHECK (round_no BETWEEN 1 AND 3),
    seed            bytea NOT NULL,                    -- mai restituito dalle API
    config_version  int NOT NULL,
    UNIQUE (match_id, round_no)
);

CREATE TABLE round_plays (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    round_id     uuid REFERENCES rounds (id) ON DELETE CASCADE, -- NULL per sfida giornaliera e allenamento
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status       text NOT NULL CHECK (status IN ('building', 'linking', 'done')),
    grid         text,                                 -- 25 tessere separate da spazi
    placements   jsonb NOT NULL DEFAULT '[]',
    words        jsonb NOT NULL DEFAULT '[]',
    score        int NOT NULL DEFAULT 0,
    started_at   timestamptz NOT NULL DEFAULT now(),
    finished_at  timestamptz,
    suspicion    real NOT NULL DEFAULT 0,
    UNIQUE (round_id, user_id)
);
CREATE INDEX round_plays_user ON round_plays (user_id, started_at DESC);

CREATE TABLE turns (
    match_id     uuid NOT NULL REFERENCES matches (id) ON DELETE CASCADE,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    due_at       timestamptz NOT NULL,
    notified_at  timestamptz,
    PRIMARY KEY (match_id, user_id)
);
CREATE INDEX turns_due ON turns (due_at);

CREATE TABLE crazy_events (                            -- derivabili dal seme, salvati per audit
    round_id  uuid NOT NULL REFERENCES rounds (id) ON DELETE CASCADE,
    cell      smallint NOT NULL CHECK (cell BETWEEN 0 AND 24),
    kind      text NOT NULL CHECK (kind IN ('gold', 'red')),
    start_ms  int NOT NULL,
    end_ms    int NOT NULL
);
CREATE INDEX crazy_events_round ON crazy_events (round_id);

CREATE TABLE bots (
    id          text PRIMARY KEY,                      -- pino, nonna-rina, dottor-quark...
    user_id     uuid NOT NULL UNIQUE REFERENCES users (id),
    lang        text NOT NULL CHECK (lang IN ('it', 'en')),
    name        text NOT NULL,
    level       int NOT NULL CHECK (level BETWEEN 1 AND 6),
    rive_asset  text,
    phrases     jsonb NOT NULL DEFAULT '{}',
    params      jsonb NOT NULL DEFAULT '{}'
);

-- ------------------------------------------------------------------ sfida giornaliera

CREATE TABLE daily_challenges (
    day             date NOT NULL,
    lang            text NOT NULL CHECK (lang IN ('it', 'en')),
    seed            bytea NOT NULL,
    config_version  int NOT NULL,
    closed_at       timestamptz,
    prizes_paid_at  timestamptz,
    PRIMARY KEY (day, lang)
);

CREATE TABLE daily_entries (
    day           date NOT NULL,
    lang          text NOT NULL,
    user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    play_id       uuid NOT NULL REFERENCES round_plays (id),
    score         int NOT NULL,
    longest_word  int NOT NULL DEFAULT 0,
    finished_at   timestamptz NOT NULL,
    rank          int,
    prize         int,
    flagged       boolean NOT NULL DEFAULT false,
    PRIMARY KEY (day, lang, user_id),
    FOREIGN KEY (day, lang) REFERENCES daily_challenges (day, lang)
);
CREATE INDEX daily_entries_rank ON daily_entries (day, lang, score DESC, longest_word DESC, finished_at);

CREATE TABLE streaks (
    user_id   uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    current   int NOT NULL DEFAULT 0,
    best      int NOT NULL DEFAULT 0,
    last_day  date
);

-- ------------------------------------------------------------------ profilo e statistiche

CREATE TABLE user_stats (                              -- per lingua; il totale si calcola sommando
    user_id            uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lang               text NOT NULL CHECK (lang IN ('it', 'en')),
    matches            int NOT NULL DEFAULT 0,
    wins               int NOT NULL DEFAULT 0,
    losses             int NOT NULL DEFAULT 0,
    draws              int NOT NULL DEFAULT 0,
    best_round_score   int NOT NULL DEFAULT 0,
    best_round_play    uuid REFERENCES round_plays (id) ON DELETE SET NULL,
    best_match_score   int NOT NULL DEFAULT 0,
    longest_word       text,
    best_word          text,
    best_word_points   int NOT NULL DEFAULT 0,
    words_total        bigint NOT NULL DEFAULT 0,
    rounds_total       int NOT NULL DEFAULT 0,
    points_total       bigint NOT NULL DEFAULT 0,
    daily_played       int NOT NULL DEFAULT 0,
    daily_best_rank    int,
    daily_podiums      int NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, lang)
);

CREATE TABLE head_to_head (                            -- user_a < user_b, una riga per coppia
    user_a      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_b      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    wins_a      int NOT NULL DEFAULT 0,
    wins_b      int NOT NULL DEFAULT 0,
    draws       int NOT NULL DEFAULT 0,
    last_match  uuid REFERENCES matches (id) ON DELETE SET NULL,
    PRIMARY KEY (user_a, user_b),
    CHECK (user_a < user_b)
);

-- ------------------------------------------------------------------ negozio e collezione

CREATE TABLE items (
    id           text PRIMARY KEY,
    category     text NOT NULL CHECK (category IN ('tile', 'table', 'trail', 'drop', 'effect', 'avatar', 'frame', 'title')),
    rarity       text NOT NULL CHECK (rarity IN ('common', 'rare', 'epic', 'legendary')),
    price_coins  int CHECK (price_coins > 0),          -- NULL: non in vendita
    unlock_rule  jsonb,
    asset_url    text,
    version      int NOT NULL DEFAULT 1
);

CREATE TABLE achievements (
    id            text PRIMARY KEY,
    rule          jsonb NOT NULL,
    reward_item   text REFERENCES items (id),
    reward_coins  int NOT NULL DEFAULT 0
);

CREATE TABLE user_achievements (
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    achievement_id  text NOT NULL REFERENCES achievements (id),
    unlocked_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, achievement_id)
);

CREATE TABLE inventory (
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_id      text NOT NULL REFERENCES items (id),
    source       text NOT NULL,                        -- shop, achievement, level, daily, event, premium
    acquired_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, item_id)
);

CREATE TABLE equipped (
    user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    tile       text REFERENCES items (id),
    table_bg   text REFERENCES items (id),
    trail      text REFERENCES items (id),
    drop_anim  text REFERENCES items (id),
    word_fx    text REFERENCES items (id),
    avatar     text REFERENCES items (id),
    frame      text REFERENCES items (id),
    title      text REFERENCES items (id)
);

CREATE TABLE shop_rotation (
    week          date NOT NULL,                       -- lunedì della settimana
    item_id       text NOT NULL REFERENCES items (id),
    discount_pct  int NOT NULL DEFAULT 0 CHECK (discount_pct BETWEEN 0 AND 90),
    PRIMARY KEY (week, item_id)
);

-- ------------------------------------------------------------------ social

CREATE TABLE friends (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    friend_id   uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status      text NOT NULL CHECK (status IN ('pending', 'accepted')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, friend_id),
    CHECK (user_id <> friend_id)
);

CREATE TABLE blocks (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, blocked_id)
);

CREATE TABLE reports (
    id           bigserial PRIMARY KEY,
    reporter_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reported_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    match_id     uuid REFERENCES matches (id) ON DELETE SET NULL,
    reason       text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    resolved_at  timestamptz
);

-- ------------------------------------------------------------------ pubblicità e Premium

CREATE TABLE ads_config (
    id               serial PRIMARY KEY,
    country          text,                             -- NULL: valida ovunque
    min_app_version  int,
    json             jsonb NOT NULL,
    active           boolean NOT NULL DEFAULT false
);

CREATE TABLE subscriptions (
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id      text NOT NULL,
    purchase_token  text NOT NULL UNIQUE,
    state           text NOT NULL,                     -- active, grace, on_hold, canceled, expired
    expires_at      timestamptz,
    auto_renew      boolean NOT NULL DEFAULT false,
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX subscriptions_user ON subscriptions (user_id);

-- +goose Down
DROP TABLE IF EXISTS subscriptions, ads_config, reports, blocks, friends, shop_rotation, equipped,
    inventory, user_achievements, achievements, items, head_to_head, user_stats, streaks,
    daily_entries, daily_challenges, bots, crazy_events, turns, round_plays, rounds, game_config,
    matches, wallet_tx, wallets, ratings, refresh_tokens, users CASCADE;
