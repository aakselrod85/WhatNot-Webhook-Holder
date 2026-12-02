package repository

import "github.com/SaloEater/WhatNot-Webhook-Holder/entity"

// BoardHitRepositorier works on mobwebapp's build tables and break_hits (the second connection pool).
type BoardHitRepositorier interface {
	// BoardActiveBreakId returns the channel's active break; nil, nil when there is none.
	BoardActiveBreakId(channelId int64) (*int64, error)
	// BoardBuildCards returns the build cards of the break's planned show as Photos (all of them, sold or not).
	// Empty when the break has no planned break or no scanned cards with a show photo.
	BoardBuildCards(breakId int64) ([]*entity.Photo, error)
	// BoardAddHits inserts pending board hits in one transaction. Returns a user-facing error (BoardHitError).
	BoardAddHits(breakId int64, itemIds []int64) error
	BoardBreakHits(breakId int64) ([]*entity.BoardHit, error)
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
