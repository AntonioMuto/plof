-- Notifiche push (spec MUL-05, §13): dispositivi, preferenze e coda in uscita (outbox).
-- Le notifiche si scrivono nella stessa transazione dell'evento che le causa e il worker le
-- invia a Firebase: un evento non si perde e non si notifica due volte (dedupe_key).

-- +goose Up
CREATE TABLE devices (
    token         text PRIMARY KEY,                    -- token di registrazione FCM
    user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    platform      text NOT NULL DEFAULT 'android' CHECK (platform IN ('android', 'ios')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX devices_user ON devices (user_id);

CREATE TABLE notify_prefs (                            -- una riga solo se l'utente cambia qualcosa
    user_id     uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    turns       boolean NOT NULL DEFAULT true,         -- tocca a te, promemoria di scadenza
    invites     boolean NOT NULL DEFAULT true,         -- inviti degli amici
    results     boolean NOT NULL DEFAULT true,         -- fine match
    daily       boolean NOT NULL DEFAULT true,         -- premi della sfida giornaliera
    social      boolean NOT NULL DEFAULT true          -- richieste di amicizia
);

CREATE TABLE notifications (
    id          bigserial PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind        text NOT NULL,
    data        jsonb NOT NULL DEFAULT '{}',
    dedupe_key  text NOT NULL UNIQUE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    next_at     timestamptz NOT NULL DEFAULT now(),    -- prossimo tentativo
    attempts    int NOT NULL DEFAULT 0,
    sent_at     timestamptz,                           -- inviata, o scartata (vedi outcome)
    outcome     text                                   -- sent, no_device, muted, failed
);
CREATE INDEX notifications_pending ON notifications (next_at) WHERE sent_at IS NULL;

-- promemoria di scadenza del turno: notified_at = a 24 ore, last_call_at = a 2 ore (spec §4.1)
ALTER TABLE turns ADD COLUMN last_call_at timestamptz;

-- +goose Down
ALTER TABLE turns DROP COLUMN last_call_at;
DROP TABLE notifications, notify_prefs, devices;
