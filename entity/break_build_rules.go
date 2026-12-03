package entity

// BuildShowRules is the planned show attached to a break's show, with its rules (mode, pool) and the number of
// the break inside it. Mode is empty when the planned show has none (the series path then applies).
type BuildShowRules struct {
	PlannedShowId int64  `db:"planned_show_id"`
	Title         string `db:"title"`
	Mode          string `db:"mode"`
	BreakNumber   int64  `db:"break_number"`
	HasPool       bool   `db:"has_pool"`
	BoxesPerBreak int64  `db:"boxes_per_break"`
	UsedBoxes     int64  `db:"used_boxes"`
}

// BuildShowLine is one copied template line of a planned show. Pointers are nil when the column is null.
type BuildShowLine struct {
	Id             int64    `db:"id"`
	Label          string   `db:"label"`
	Qty            int64    `db:"qty"`
	BreakFrom      *int64   `db:"break_from"`
	BreakTo        *int64   `db:"break_to"`
	PriceLow       *float64 `db:"price_low"`
	PriceHigh      *float64 `db:"price_high"`
	SignMultiplier float64  `db:"sign_multiplier"`
	SignLow        *float64 `db:"sign_low"`
	SignHigh       *float64 `db:"sign_high"`
}
