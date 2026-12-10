-- Sfida giornaliera (spec §4.3): un round giocato appartiene a un giorno e a una lingua,
-- e ogni giocatore ha un solo tentativo per giorno e lingua.

-- +goose Up
ALTER TABLE round_plays
    ADD COLUMN daily_day  date,
    ADD COLUMN daily_lang text CHECK (daily_lang IN ('it', 'en')),
    ADD CONSTRAINT round_plays_daily_fk FOREIGN KEY (daily_day, daily_lang) REFERENCES daily_challenges (day, lang),
    ADD CONSTRAINT round_plays_one_kind CHECK (round_id IS NULL OR daily_day IS NULL);
CREATE UNIQUE INDEX round_plays_daily_once ON round_plays (daily_day, daily_lang, user_id) WHERE daily_day IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS round_plays_daily_once;
ALTER TABLE round_plays
    DROP CONSTRAINT IF EXISTS round_plays_one_kind,
    DROP CONSTRAINT IF EXISTS round_plays_daily_fk,
    DROP COLUMN IF EXISTS daily_lang,
    DROP COLUMN IF EXISTS daily_day;
