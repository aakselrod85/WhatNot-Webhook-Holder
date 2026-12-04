package repository

import "github.com/SaloEater/WhatNot-Webhook-Holder/entity"

// BoardHitRepositorier works on mobwebapp's build tables and break_hits (the second connection pool).
type BoardHitRepositorier interface {
	BoardRulesRepositorier
	// BoardActiveBreakId returns the channel's active break; nil, nil when there is none.
	BoardActiveBreakId(channelId int64) (*int64, error)
	// BoardBuildCards returns the build cards of the break's planned show as Photos (all of them, sold or not).
	// Empty when the break has no planned break or no scanned cards with a show photo.
	BoardBuildCards(breakId int64) ([]*entity.Photo, error)
	// BoardAddHits inserts pending board hits in one transaction. Returns a user-facing error (BoardHitError).
	BoardAddHits(breakId int64, itemIds []int64) error
	// BoardAddSpotHit records a hit for a break spot alone (manual, confirmed, card not entered), like mobwebapp's
	// Hit button. Returns a user-facing error (BoardHitError) when the break or spot is not valid.
	BoardAddSpotHit(breakId, spotId int64) error
	BoardBreakHits(breakId int64) ([]*entity.BoardHit, error)
	// BoardRemoveHit deletes a board hit (pending or confirmed) that has no buyer filled yet, which puts its card
	// back on the board. Returns a user-facing error (BoardHitError) when it cannot.
	BoardRemoveHit(hitId int64) error
	// BoardBreakBuild describes the planned show attached to the break's show; nil, nil when there is none.
	BoardBreakBuild(breakId int64) (*entity.BreakBuild, error)
	// BoardTeamPrices sums the break's build cards per spot label (team): everything, and what is not hit yet.
	// Empty when the break has no build cards.
	BoardTeamPrices(breakId int64) ([]*entity.SeriesTeamTotal, error)
	// BoardConfirmHits confirms the break's pending board hits and returns how many, plus the show id and
	// whether that show is verified.
	BoardConfirmHits(breakId int64) (confirmed int64, showId int64, verified bool, err error)
	// BoardBreakNumber returns show_breaks.number of the break.
	BoardBreakNumber(breakId int64) (int64, error)
	BoardPendingCount(breakId int64) (int64, error)
	BoardConfirmHitsBeforeNextBreak(channelId int64) (bool, error)
	// BoardFillBuyers fills the buyer of confirmed board hits of the show. Idempotent.
	BoardFillBuyers(showId int64) (filled int, unresolved []entity.UnresolvedHit, err error)
}

// BoardHitError is a message meant for the user (not a failure of the system).
type BoardHitError struct{ Msg string }

func (e *BoardHitError) Error() string { return e.Msg }

// BoardBuildRepositorier methods (same pool): the planned show's rules for the break widgets.
type BoardRulesRepositorier interface {
	// BoardShowRules returns the planned show of the break's show; nil, nil when there is none.
	BoardShowRules(breakId int64) (*entity.BuildShowRules, error)
	// BoardShowLines returns the planned show's lines in (sort, id) order.
	BoardShowLines(plannedShowId int64) ([]*entity.BuildShowLine, error)
	// BoardCardCounts counts the break's scanned build cards without and with a board hit.
	BoardCardCounts(breakId int64) (unsold int64, sold int64, err error)
	// BoardSetUsedBoxes upserts the pool row's used_boxes.
	BoardSetUsedBoxes(plannedShowId int64, used int64) error
	// BoardSetBoxesPerBreak upserts the pool row's boxes_per_break.
	BoardSetBoxesPerBreak(plannedShowId int64, amount int64) error
}
