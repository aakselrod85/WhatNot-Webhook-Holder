package entity

// BoardHit is a break_hits row created from the board (source = 'board').
type BoardHit struct {
	Id          int64  `json:"id"          db:"id"`
	Description string `json:"description" db:"description"`
	Team        string `json:"team"        db:"team"`
	Url         string `json:"url"         db:"url"`
	Status      string `json:"status"      db:"status"`
	Locked      bool   `json:"locked"      db:"locked"` // buyer filled: can no longer be removed
}

// UnresolvedHit is a confirmed board hit whose buyer could not be filled.
type UnresolvedHit struct {
	HitId       int64  `json:"hit_id"`
	Description string `json:"description"`
	Reason      string `json:"reason"`
}

// BreakBuild is what a break gets from the planned show attached to its show in mobwebapp.
type BreakBuild struct {
	PlannedShowId int64  `json:"planned_show_id" db:"planned_show_id"`
	Title         string `json:"title"           db:"title"`
	BreakNumber   *int64 `json:"break_number"    db:"break_number"` // the matched planned break; nil when not matched
	Cards         int64  `json:"cards"           db:"cards"`        // scanned cards this break's board shows
	Taken         int64  `json:"taken"           db:"taken"`        // of those, already hit
}
