-- name: ListAlerts :many
SELECT * FROM alerts WHERE user_id = $1 ORDER BY created_at DESC, id;

-- name: GetAlert :one
SELECT * FROM alerts WHERE id = $1 AND user_id = $2;

-- name: CountAlerts :one
SELECT count(*) FROM alerts WHERE user_id = $1;

-- name: CreateAlert :one
INSERT INTO alerts (user_id, symbol, kind, threshold, email, locale)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- A changed threshold or a re-arm (active false -> true) starts a new watch: armed_at moves to now.
-- name: UpdateAlert :one
UPDATE alerts SET
    threshold = COALESCE(sqlc.narg(threshold)::float8, threshold),
    email     = COALESCE(sqlc.narg(email)::bool, email),
    active    = CASE WHEN sqlc.narg(threshold)::float8 IS NOT NULL AND sqlc.narg(threshold)::float8 <> threshold THEN true
                     ELSE COALESCE(sqlc.narg(active)::bool, active) END,
    armed_at  = CASE WHEN (sqlc.narg(threshold)::float8 IS NOT NULL AND sqlc.narg(threshold)::float8 <> threshold)
                          OR (sqlc.narg(active)::bool IS TRUE AND NOT active) THEN now() ELSE armed_at END
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: DeleteAlert :execrows
DELETE FROM alerts WHERE id = $1 AND user_id = $2;

-- name: ListActiveMarketAlerts :many
SELECT * FROM alerts WHERE active AND kind IN ('price_above', 'price_below', 'volume_spike');

-- name: ListActiveNewsAlerts :many
SELECT * FROM alerts WHERE active AND kind = 'news';

-- name: AlertedSymbols :many
SELECT symbol, count(DISTINCT user_id)::int AS users FROM alerts
WHERE active AND kind IN ('price_above', 'price_below', 'volume_spike')
GROUP BY symbol ORDER BY symbol;

-- Fires one alert in one statement: the UPDATE only matches the alert as it was evaluated (same
-- threshold and armed_at, still active, no notification with this ref), so a concurrent API instance
-- or an edit cannot make it fire twice; the unique (alert_id, ref) is the last guard. Price alerts turn
-- inactive, the others stay armed. Returns 1 when a notification was created.
-- name: FireAlert :execrows
WITH fired AS (
    UPDATE alerts SET
        active = alerts.kind NOT IN ('price_above', 'price_below'),
        last_triggered_at = now()
    WHERE alerts.id = sqlc.arg(id) AND alerts.active AND alerts.threshold = sqlc.arg(threshold) AND alerts.armed_at = sqlc.arg(armed_at)
      AND NOT EXISTS (SELECT 1 FROM notifications n WHERE n.alert_id = alerts.id AND n.ref = sqlc.arg(ref)::text)
    RETURNING alerts.id, user_id, kind, symbol, threshold, email, locale
)
INSERT INTO notifications (user_id, alert_id, kind, symbol, ref, threshold, value, title, url, locale, email_state)
SELECT user_id, id, kind, symbol, sqlc.arg(ref)::text, threshold, sqlc.arg(value)::float8,
       sqlc.arg(title)::text, sqlc.arg(url)::text, locale, CASE WHEN email THEN 'pending' ELSE 'none' END
FROM fired
ON CONFLICT (alert_id, ref) DO NOTHING;

-- name: ListNotifications :many
SELECT * FROM notifications WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT $2;

-- name: CountUnreadNotifications :one
SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL;

-- name: MarkNotificationsRead :exec
UPDATE notifications SET read_at = now() WHERE user_id = $1 AND read_at IS NULL AND created_at <= $2;

-- Claims pending emails (not older than @since) so two instances never send the same one.
-- name: ClaimEmails :many
UPDATE notifications SET email_state = 'sending', email_tries = email_tries + 1
WHERE id IN (
    SELECT n.id FROM notifications n
    WHERE n.email_state = 'pending' AND n.created_at > sqlc.arg(since)
    ORDER BY n.created_at LIMIT sqlc.arg(max_rows)
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: FinishEmail :exec
UPDATE notifications SET email_state = sqlc.arg(state) WHERE id = sqlc.arg(id) AND email_state = 'sending';
