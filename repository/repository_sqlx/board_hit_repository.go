package repository_sqlx

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/SaloEater/WhatNot-Webhook-Holder/entity"
	"github.com/SaloEater/WhatNot-Webhook-Holder/repository"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// BoardHitRepository works on mobwebapp's database: planned_breaks, build_slots, inventory_items, cards,
// show_photos (read) and break_hits (read, insert, update), customers (find or create).
type BoardHitRepository struct {
	DB *sqlx.DB
}

func (r *BoardHitRepository) BoardActiveBreakId(channelId int64) (*int64, error) {
	var id sql.NullInt64
	err := r.DB.Get(&id, `
SELECT s.active_break_id
FROM channels c
JOIN shows s ON s.id = c.active_show_id
JOIN show_breaks b ON b.id = s.active_break_id AND b.show_id = s.id AND b.deleted_at IS NULL
WHERE c.id = $1`, channelId)
	if err == sql.ErrNoRows || (err == nil && !id.Valid) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id.Int64, nil
}

type boardCardRow struct {
	Id             int64           `db:"id"`
	Description    sql.NullString  `db:"description"`
	TeamSlot       sql.NullString  `db:"team_slot"`
	Value          sql.NullFloat64 `db:"value"`
	Url            string          `db:"url"`
	Rotation       int64           `db:"rotation"`
	ArtX           sql.NullInt64   `db:"art_x"`
	ArtY           sql.NullInt64   `db:"art_y"`
	ArtW           sql.NullInt64   `db:"art_w"`
	ArtH           sql.NullInt64   `db:"art_h"`
	LabelX         sql.NullInt64   `db:"label_x"`
	LabelY         sql.NullInt64   `db:"label_y"`
	LabelW         sql.NullInt64   `db:"label_w"`
	LabelH         sql.NullInt64   `db:"label_h"`
	LabelText      sql.NullString  `db:"label_text"`
	BreakNumber    sql.NullInt64   `db:"break_number"`
	PoolCode       sql.NullString  `db:"pool_code"`
	CreatedAt      sql.NullTime    `db:"created_at"`
	HitId          sql.NullInt64   `db:"hit_id"`
	HitBreakId     sql.NullInt64   `db:"hit_break_id"`
	HitBreakNumber sql.NullInt64   `db:"hit_break_number"`
	HitStatus      sql.NullString  `db:"hit_status"`
	HitLocked      sql.NullBool    `db:"hit_locked"`
}

func (r *BoardHitRepository) BoardBuildCards(breakId int64) ([]*entity.Photo, error) {
	rows := []boardCardRow{}
	err := r.DB.Select(&rows, `
SELECT i.id, c.description, COALESCE(bs.spot_label, c.team_slot) AS team_slot, i.value, p.url, p.rotation,
       p.art_x, p.art_y, p.art_w, p.art_h, p.label_x, p.label_y, p.label_w, p.label_h, p.label_text::text AS label_text,
       pb.number AS break_number, bs.pool_code, i.created_at,
       h.id AS hit_id, h.break_id AS hit_break_id, hb.number AS hit_break_number, h.status AS hit_status,
       (h.buyer_filled_at IS NOT NULL) AS hit_locked
FROM show_breaks b
JOIN planned_shows ps ON ps.show_id = b.show_id
LEFT JOIN planned_breaks cur ON cur.planned_show_id = ps.id AND cur.break_id = b.id
JOIN build_slots bs ON bs.planned_show_id = ps.id AND bs.scanned
                   AND (bs.planned_break_id = cur.id OR bs.planned_break_id IS NULL)
JOIN inventory_items i ON i.id = bs.inventory_item_id
JOIN cards c ON c.id = i.card_id
JOIN show_photos p ON p.inventory_item_id = i.id
LEFT JOIN planned_breaks pb ON pb.id = bs.planned_break_id
LEFT JOIN break_hits h ON h.inventory_item_id = i.id AND h.source = 'board'
LEFT JOIN show_breaks hb ON hb.id = h.break_id
WHERE b.id = $1 AND b.deleted_at IS NULL
ORDER BY i.created_at, i.id`, breakId)
	if err != nil {
		return nil, err
	}
	photos := make([]*entity.Photo, 0, len(rows))
	for _, row := range rows {
		p := &entity.Photo{
			Id:        row.Id,
			Name:      row.Description.String,
			Team:      row.TeamSlot.String,
			Url:       row.Url,
			IsSold:    row.HitId.Valid,
			CreatedAt: row.CreatedAt.Time,
			Price:     int64(math.Round(row.Value.Float64)),
			Rotation:  row.Rotation,
			Version:   -1,
			ArtX:      row.ArtX.Int64,
			ArtY:      row.ArtY.Int64,
			ArtW:      row.ArtW.Int64,
			ArtH:      row.ArtH.Int64,
			LabelX:    row.LabelX.Int64,
			LabelY:    row.LabelY.Int64,
			LabelW:    row.LabelW.Int64,
			LabelH:    row.LabelH.Int64,
			LabelText: row.LabelText.String,
			Source:    "build",
			BoxCode:   row.PoolCode.String,
		}
		if p.ArtW != 0 && p.ArtH != 0 {
			p.Version = 1
		}
		if row.HitId.Valid {
			p.HitStatus = row.HitStatus.String
			hitId := row.HitId.Int64
			p.HitId = &hitId
			p.HitLocked = row.HitLocked.Bool
			if row.HitBreakId.Valid {
				v := row.HitBreakId.Int64
				p.HitBreakId = &v
			}
			if row.HitBreakNumber.Valid {
				v := row.HitBreakNumber.Int64
				p.HitBreakNumber = &v
			}
		}
		photos = append(photos, p)
	}
	return photos, nil
}

func (r *BoardHitRepository) BoardAddHits(breakId int64, itemIds []int64) error {
	if len(itemIds) == 0 {
		return &repository.BoardHitError{Msg: "No cards to add."}
	}
	tx, err := r.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var showId int64
	err = tx.Get(&showId, `SELECT b.show_id FROM show_breaks b JOIN shows s ON s.id = b.show_id
WHERE b.id = $1 AND b.deleted_at IS NULL AND s.deleted_at IS NULL`, breakId)
	if err == sql.ErrNoRows {
		return &repository.BoardHitError{Msg: "That break does not exist."}
	}
	if err != nil {
		return err
	}

	type item struct {
		Id          int64         `db:"id"`
		Description string        `db:"description"`
		ShowId      sql.NullInt64 `db:"show_id"`
	}
	items := []item{}
	err = tx.Select(&items, `
SELECT i.id, COALESCE(c.description, '') AS description, ps.show_id
FROM inventory_items i
JOIN cards c ON c.id = i.card_id
JOIN build_slots bs ON bs.inventory_item_id = i.id AND bs.scanned
JOIN planned_shows ps ON ps.id = bs.planned_show_id
WHERE i.id = ANY($1)`, pq.Array(itemIds))
	if err != nil {
		return err
	}
	found := map[int64]item{}
	for _, it := range items {
		found[it.Id] = it
	}
	seen := map[int64]bool{}
	for _, id := range itemIds {
		if seen[id] {
			return &repository.BoardHitError{Msg: fmt.Sprintf("Card %d is listed twice.", id)}
		}
		seen[id] = true
		it, ok := found[id]
		if !ok {
			return &repository.BoardHitError{Msg: fmt.Sprintf("Card %d is not a scanned card of a planned show.", id)}
		}
		if !it.ShowId.Valid || it.ShowId.Int64 != showId {
			return &repository.BoardHitError{Msg: fmt.Sprintf("Card %q does not belong to this break's show.", it.Description)}
		}
	}

	for _, id := range itemIds {
		var hitId int64
		err := tx.Get(&hitId, `
INSERT INTO break_hits (break_id, inventory_item_id, description, source, status)
VALUES ($1, $2, $3, 'board', 'pending')
ON CONFLICT (inventory_item_id) WHERE source = 'board' DO NOTHING
RETURNING id`, breakId, id, found[id].Description)
		if err == sql.ErrNoRows {
			var number sql.NullInt64
			if e := tx.Get(&number, `SELECT b.number FROM break_hits h JOIN show_breaks b ON b.id = h.break_id
WHERE h.inventory_item_id = $1 AND h.source = 'board'`, id); e != nil && e != sql.ErrNoRows {
				return e
			}
			if number.Valid {
				return &repository.BoardHitError{Msg: fmt.Sprintf("Card %q already went to Break %d.", found[id].Description, number.Int64)}
			}
			return &repository.BoardHitError{Msg: fmt.Sprintf("Card %q already went to a break.", found[id].Description)}
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *BoardHitRepository) BoardBreakHits(breakId int64) ([]*entity.BoardHit, error) {
	hits := []*entity.BoardHit{}
	err := r.DB.Select(&hits, `
SELECT h.id, h.description, COALESCE(bs.spot_label, c.team_slot, '') AS team, COALESCE(p.url, '') AS url, h.status,
       (h.buyer_filled_at IS NOT NULL) AS locked, h.source, COALESCE(cu.username, '') AS username, h.spot_id
FROM break_hits h
LEFT JOIN inventory_items i ON i.id = h.inventory_item_id
LEFT JOIN cards c ON c.id = i.card_id
LEFT JOIN build_slots bs ON bs.inventory_item_id = i.id
LEFT JOIN show_photos p ON p.inventory_item_id = i.id
LEFT JOIN customers cu ON cu.id = h.customer_id
WHERE h.break_id = $1
ORDER BY h.id`, breakId)
	return hits, err
}

func (r *BoardHitRepository) BoardConfirmHits(breakId int64) (int64, int64, bool, error) {
	var show struct {
		Id     int64  `db:"id"`
		Status string `db:"status"`
	}
	err := r.DB.Get(&show, `SELECT s.id, s.status FROM show_breaks b JOIN shows s ON s.id = b.show_id
WHERE b.id = $1 AND b.deleted_at IS NULL`, breakId)
	if err == sql.ErrNoRows {
		return 0, 0, false, &repository.BoardHitError{Msg: "That break does not exist."}
	}
	if err != nil {
		return 0, 0, false, err
	}
	res, err := r.DB.Exec(`UPDATE break_hits SET status = 'confirmed', confirmed_at = now()
WHERE break_id = $1 AND source = 'board' AND status = 'pending'`, breakId)
	if err != nil {
		return 0, 0, false, err
	}
	n, _ := res.RowsAffected()
	return n, show.Id, show.Status == "verified", nil
}

func (r *BoardHitRepository) BoardPendingCount(breakId int64) (int64, error) {
	var n int64
	err := r.DB.Get(&n, `SELECT COUNT(*) FROM break_hits WHERE break_id = $1 AND source = 'board' AND status = 'pending'`, breakId)
	return n, err
}

func (r *BoardHitRepository) BoardConfirmHitsBeforeNextBreak(channelId int64) (bool, error) {
	var v bool
	err := r.DB.Get(&v, `SELECT confirm_hits_before_next_break FROM channels WHERE id = $1`, channelId)
	return v, err
}

// cleanBuyerName mirrors mobwebapp's service.CleanBuyerName.
func cleanBuyerName(raw string) (name, key string, ok bool) {
	name = strings.TrimLeft(strings.TrimSpace(raw), "@")
	if name == "" || len(name) > 60 || strings.ContainsAny(name, " \t\n") {
		return "", "", false
	}
	return name, strings.ToLower(name), true
}

func (r *BoardHitRepository) BoardFillBuyers(showId int64) (int, []entity.UnresolvedHit, error) {
	tx, err := r.DB.Beginx()
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()

	type hit struct {
		Id          int64  `db:"id"`
		BreakId     int64  `db:"break_id"`
		Description string `db:"description"`
		Team        string `db:"team"`
	}
	hits := []hit{}
	err = tx.Select(&hits, `
SELECT h.id, h.break_id, h.description, COALESCE(bs.spot_label, c.team_slot, '') AS team
FROM break_hits h
JOIN show_breaks b ON b.id = h.break_id AND b.deleted_at IS NULL
LEFT JOIN inventory_items i ON i.id = h.inventory_item_id
LEFT JOIN cards c ON c.id = i.card_id
LEFT JOIN build_slots bs ON bs.inventory_item_id = i.id
WHERE b.show_id = $1 AND h.source = 'board' AND h.status = 'confirmed' AND h.buyer_filled_at IS NULL
ORDER BY h.id`, showId)
	if err != nil {
		return 0, nil, err
	}
	unresolved := []entity.UnresolvedHit{}
	if len(hits) == 0 {
		return 0, unresolved, nil
	}

	type spot struct {
		Id           int64          `db:"id"`
		BreakId      int64          `db:"break_id"`
		Label        string         `db:"label"`
		IsGiveaway   bool           `db:"is_giveaway"`
		CustomerId   sql.NullInt64  `db:"customer_id"`
		UsernameKey  sql.NullString `db:"username_key"`
		CustomerName string         `db:"customer_name"`
	}
	spots := []spot{}
	err = tx.Select(&spots, `
SELECT sp.id, sp.break_id, sp.label, sp.is_giveaway, sp.customer_id, cu.username_key, sp.customer_name
FROM break_spots sp
JOIN show_breaks b ON b.id = sp.break_id AND b.deleted_at IS NULL
LEFT JOIN customers cu ON cu.id = sp.customer_id
WHERE b.show_id = $1 AND sp.deleted_at IS NULL
ORDER BY sp."position", sp.id`, showId)
	if err != nil {
		return 0, nil, err
	}

	filled := 0
	for _, h := range hits {
		type buyer struct {
			key        string
			name       string
			customerId sql.NullInt64
			spotId     int64
		}
		var regular, giveaway []buyer
		teamSpots := 0
		for _, sp := range spots {
			if sp.BreakId != h.BreakId || h.Team == "" || !strings.EqualFold(strings.TrimSpace(sp.Label), strings.TrimSpace(h.Team)) {
				continue
			}
			teamSpots++
			b := buyer{customerId: sp.CustomerId, spotId: sp.Id}
			if sp.CustomerId.Valid && sp.UsernameKey.Valid {
				b.key = sp.UsernameKey.String
			} else if name, key, ok := cleanBuyerName(sp.CustomerName); ok {
				b.key, b.name = key, name
			} else {
				continue
			}
			if sp.IsGiveaway {
				giveaway = append(giveaway, b)
			} else {
				regular = append(regular, b)
			}
		}
		candidates := regular
		if len(candidates) == 0 {
			candidates = giveaway
		}
		reason := ""
		switch {
		case teamSpots == 0:
			reason = fmt.Sprintf("no spot for team %q in the hit's break", h.Team)
		case len(candidates) == 0:
			reason = fmt.Sprintf("no buyer on the spot of team %q", h.Team)
		}
		var chosen *buyer
		if reason == "" {
			chosen = &candidates[0]
			for _, c := range candidates {
				if c.key != chosen.key {
					reason = fmt.Sprintf("more than one buyer on the spots of team %q", h.Team)
					break
				}
				if c.customerId.Valid && !chosen.customerId.Valid {
					chosen = &c
				}
			}
		}
		if reason != "" {
			unresolved = append(unresolved, entity.UnresolvedHit{HitId: h.Id, Description: h.Description, Reason: reason})
			continue
		}
		customerId := chosen.customerId.Int64
		if !chosen.customerId.Valid {
			customerId, err = findOrCreateCustomer(tx, chosen.name, chosen.key)
			if err != nil {
				return 0, nil, err
			}
		}
		_, err = tx.Exec(`UPDATE break_hits SET customer_id = $2, spot_id = $3, buyer_filled_at = now()
WHERE id = $1 AND buyer_filled_at IS NULL`, h.Id, customerId, chosen.spotId)
		if err != nil {
			return 0, nil, err
		}
		filled++
	}
	if err := tx.Commit(); err != nil {
		return 0, nil, err
	}
	return filled, unresolved, nil
}

func (r *BoardHitRepository) BoardBreakNumber(breakId int64) (int64, error) {
	var n int64
	err := r.DB.Get(&n, `SELECT number FROM show_breaks WHERE id = $1`, breakId)
	return n, err
}

func (r *BoardHitRepository) BoardBreakBuild(breakId int64) (*entity.BreakBuild, error) {
	build := entity.BreakBuild{}
	err := r.DB.Get(&build, `
SELECT ps.id AS planned_show_id, ps.title, cur.number AS break_number,
       COUNT(bs.id) AS cards, COUNT(h.id) AS taken
FROM show_breaks b
JOIN planned_shows ps ON ps.show_id = b.show_id
LEFT JOIN planned_breaks cur ON cur.planned_show_id = ps.id AND cur.break_id = b.id
LEFT JOIN build_slots bs ON bs.planned_show_id = ps.id AND bs.scanned
     AND (bs.planned_break_id = cur.id OR bs.planned_break_id IS NULL)
     AND EXISTS (SELECT 1 FROM show_photos p WHERE p.inventory_item_id = bs.inventory_item_id)
LEFT JOIN break_hits h ON h.inventory_item_id = bs.inventory_item_id AND h.source = 'board'
WHERE b.id = $1 AND b.deleted_at IS NULL
GROUP BY ps.id, ps.title, cur.number`, breakId)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &build, nil
}

func (r *BoardHitRepository) BoardTeamPrices(breakId int64) ([]*entity.SeriesTeamTotal, error) {
	totals := []*entity.SeriesTeamTotal{}
	err := r.DB.Select(&totals, `
SELECT COALESCE(bs.spot_label, c.team_slot, '') AS team,
       COALESCE(SUM(ROUND(i.value)) FILTER (WHERE h.id IS NULL), 0)::bigint AS price_left,
       COALESCE(SUM(ROUND(i.value)), 0)::bigint AS total_price
FROM show_breaks b
JOIN planned_shows ps ON ps.show_id = b.show_id
LEFT JOIN planned_breaks cur ON cur.planned_show_id = ps.id AND cur.break_id = b.id
JOIN build_slots bs ON bs.planned_show_id = ps.id AND bs.scanned
                   AND (bs.planned_break_id = cur.id OR bs.planned_break_id IS NULL)
JOIN inventory_items i ON i.id = bs.inventory_item_id
JOIN cards c ON c.id = i.card_id
JOIN show_photos p ON p.inventory_item_id = i.id
LEFT JOIN break_hits h ON h.inventory_item_id = i.id AND h.source = 'board'
WHERE b.id = $1 AND b.deleted_at IS NULL
GROUP BY 1
ORDER BY 1`, breakId)
	return totals, err
}

func (r *BoardHitRepository) BoardShowRules(breakId int64) (*entity.BuildShowRules, error) {
	rules := entity.BuildShowRules{}
	err := r.DB.Get(&rules, `
SELECT ps.id AS planned_show_id, ps.title, COALESCE(ps.mode, '') AS mode,
       COALESCE(cur.number, b.number) AS break_number,
       (pool.planned_show_id IS NOT NULL) AS has_pool,
       COALESCE(pool.boxes_per_break, 0) AS boxes_per_break, COALESCE(pool.used_boxes, 0) AS used_boxes
FROM show_breaks b
JOIN planned_shows ps ON ps.show_id = b.show_id
LEFT JOIN planned_breaks cur ON cur.planned_show_id = ps.id AND cur.break_id = b.id
LEFT JOIN planned_show_pools pool ON pool.planned_show_id = ps.id
WHERE b.id = $1 AND b.deleted_at IS NULL
ORDER BY ps.id
LIMIT 1`, breakId)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rules, nil
}

func (r *BoardHitRepository) BoardShowLines(plannedShowId int64) ([]*entity.BuildShowLine, error) {
	lines := []*entity.BuildShowLine{}
	err := r.DB.Select(&lines, `
SELECT id, label, qty, break_from, break_to, price_low::float8 AS price_low, price_high::float8 AS price_high,
       sign_multiplier::float8 AS sign_multiplier, sign_low::float8 AS sign_low, sign_high::float8 AS sign_high
FROM planned_show_lines
WHERE planned_show_id = $1
ORDER BY sort, id`, plannedShowId)
	return lines, err
}

func (r *BoardHitRepository) BoardCardCounts(breakId int64) (int64, int64, error) {
	var counts struct {
		Unsold int64 `db:"unsold"`
		Sold   int64 `db:"sold"`
	}
	err := r.DB.Get(&counts, `
SELECT COUNT(*) FILTER (WHERE h.id IS NULL) AS unsold, COUNT(*) FILTER (WHERE h.id IS NOT NULL) AS sold
FROM show_breaks b
JOIN planned_shows ps ON ps.show_id = b.show_id
LEFT JOIN planned_breaks cur ON cur.planned_show_id = ps.id AND cur.break_id = b.id
JOIN build_slots bs ON bs.planned_show_id = ps.id AND bs.scanned
                   AND (bs.planned_break_id = cur.id OR bs.planned_break_id IS NULL)
JOIN inventory_items i ON i.id = bs.inventory_item_id
JOIN cards c ON c.id = i.card_id
JOIN show_photos p ON p.inventory_item_id = i.id
LEFT JOIN break_hits h ON h.inventory_item_id = i.id AND h.source = 'board'
WHERE b.id = $1 AND b.deleted_at IS NULL`, breakId)
	return counts.Unsold, counts.Sold, err
}

func (r *BoardHitRepository) BoardSetUsedBoxes(plannedShowId int64, used int64) error {
	_, err := r.DB.Exec(`
INSERT INTO planned_show_pools (planned_show_id, used_boxes) VALUES ($1, $2)
ON CONFLICT (planned_show_id) DO UPDATE SET used_boxes = excluded.used_boxes`, plannedShowId, used)
	return err
}

func (r *BoardHitRepository) BoardSetBoxesPerBreak(plannedShowId int64, amount int64) error {
	_, err := r.DB.Exec(`
INSERT INTO planned_show_pools (planned_show_id, boxes_per_break) VALUES ($1, $2)
ON CONFLICT (planned_show_id) DO UPDATE SET boxes_per_break = excluded.boxes_per_break`, plannedShowId, amount)
	return err
}

func (r *BoardHitRepository) BoardRemoveHit(hitId int64) error {
	var removed int64
	// Removable: a board hit with no buyer filled yet, or a side-card hit (manual, no card, made for a spot from the
	// controls page). Other manual hits were typed in MOB AIO and are removed there.
	err := r.DB.Get(&removed, `DELETE FROM break_hits WHERE id = $1
AND ((source = 'board' AND buyer_filled_at IS NULL)
  OR (source = 'manual' AND inventory_item_id IS NULL AND spot_id IS NOT NULL))
RETURNING id`, hitId)
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23503" {
		return &repository.BoardHitError{Msg: "That hit already has buyback or shipping work on it. Remove it on the show's page in MOB AIO."}
	}
	if err != sql.ErrNoRows {
		return err
	}
	var source string
	err = r.DB.Get(&source, `SELECT source FROM break_hits WHERE id = $1`, hitId)
	if err == sql.ErrNoRows {
		return &repository.BoardHitError{Msg: "That hit is already removed."}
	}
	if err != nil {
		return err
	}
	if source != "board" {
		return &repository.BoardHitError{Msg: "That hit was typed in MOB AIO. Remove it on the show's page there."}
	}
	return &repository.BoardHitError{Msg: "That hit already has its buyer, so it can't be removed."}
}

// findOrCreateCustomer resolves a typed name: a customer whose current key matches (one with a whatnot_user_id
// first, then the newest), else the customer that held the name per customer_usernames (newest last_seen first),
// else a new customer with its first customer_usernames row.
func findOrCreateCustomer(tx *sqlx.Tx, name, key string) (int64, error) {
	var id int64
	err := tx.Get(&id, `SELECT id FROM customers WHERE username_key = $1
ORDER BY (whatnot_user_id IS NOT NULL) DESC, created_at DESC, id DESC LIMIT 1`, key)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	err = tx.Get(&id, `SELECT customer_id FROM customer_usernames WHERE username_key = $1
ORDER BY last_seen DESC, customer_id DESC LIMIT 1`, key)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	err = tx.Get(&id, `INSERT INTO customers (username, username_key) VALUES ($1, $2) RETURNING id`, name, key)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(`INSERT INTO customer_usernames (customer_id, username, username_key, first_seen, last_seen)
VALUES ($1, $2, $3, now(), now())`, id, name, key)
	return id, err
}

func (r *BoardHitRepository) BoardAddSpotHit(breakId, spotId int64) error {
	tx, err := r.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var showId int64
	err = tx.Get(&showId, `SELECT b.show_id FROM show_breaks b JOIN shows s ON s.id = b.show_id
WHERE b.id = $1 AND b.deleted_at IS NULL AND s.deleted_at IS NULL`, breakId)
	if err == sql.ErrNoRows {
		return &repository.BoardHitError{Msg: "That break does not exist."}
	}
	if err != nil {
		return err
	}

	var spot struct {
		Id           int64         `db:"id"`
		BreakId      int64         `db:"break_id"`
		Label        string        `db:"label"`
		CustomerId   sql.NullInt64 `db:"customer_id"`
		CustomerName string        `db:"customer_name"`
	}
	err = tx.Get(&spot, `SELECT id, break_id, label, customer_id, COALESCE(customer_name, '') AS customer_name
FROM break_spots WHERE id = $1 AND deleted_at IS NULL`, spotId)
	if err == sql.ErrNoRows || (err == nil && spot.BreakId != breakId) {
		return &repository.BoardHitError{Msg: "That spot isn't in this break."}
	}
	if err != nil {
		return err
	}

	var customerId sql.NullInt64
	if spot.CustomerId.Valid {
		customerId = spot.CustomerId
	} else if name, key, ok := cleanBuyerName(spot.CustomerName); ok {
		id, err := findOrCreateCustomer(tx, name, key)
		if err != nil {
			return err
		}
		customerId = sql.NullInt64{Int64: id, Valid: true}
	}

	_, err = tx.Exec(`INSERT INTO break_hits (break_id, inventory_item_id, description, customer_id, spot_id)
VALUES ($1, NULL, $2, $3, $4)`, breakId, spot.Label+" (card not entered)", customerId, spot.Id)
	if err != nil {
		return err
	}
	return tx.Commit()
}
