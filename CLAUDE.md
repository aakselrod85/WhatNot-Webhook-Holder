
## Tables shared with mobwebapp

`channels`, `shows`, `show_breaks` and `break_spots` live in **mobwebapp's database**, not in this service's own. They
are defined by mobwebapp's migrations (`mobwebapp/backend/db/migrations/`); this repo never creates or alters them.
The holder reaches them through a second connection pool (`MOBWEBAPP_DATABASE_URL`, sizes `MOBWEBAPP_DB_MAX_OPEN_CONNS`
default 5 and `DB_MAX_OPEN_CONNS` default 7 for the holder's own pool) and its channel, stream, break and event
repositories translate them into `entity.Channel/Stream/Break/Event` (stream = show, event = spot). The database user
has rights on these four tables and their sequences only, so no statement on that pool may touch any other table.
Since the series-to-build work (`series-to-build-plan.md` in the monorepo root, 2026-12-01) the board-hit repository
also uses that pool: it reads `planned_shows`, `planned_breaks`, `build_slots`, `inventory_items`, `cards` and
`show_photos`, `planned_show_lines`, reads/inserts/updates `planned_show_pools` and `break_hits` (and deletes `break_hits` rows: un-marking a card), and finds or creates rows in `customers` (lookup by current `username_key`, then `customer_usernames`; a new customer also gets its first `customer_usernames` row; `username_key` is not unique, `whatnot_user_id` is the identity). The holder must not write `whatnot_orders`, `whatnot_order_items`, `whatnot_webhook_events` or the reconciliation tables of mobwebapp. The database user needs
those grants (including insert/update on `planned_show_pools`, phase 2 of the series-to-build work, and the `break_hits`, `customers` and `customer_usernames` sequences (select+insert on `customer_usernames`)) before that code is deployed.
Shows and breaks are created only in mobwebapp. Any change to these four tables' columns or meaning is made in both
repos in the same piece of work. Plan and rules: `mobwebapp/docs/holder-data-move-plan.md`.
