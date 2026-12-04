package service

import (
	"fmt"
	"log"

	"github.com/SaloEater/WhatNot-Webhook-Holder/entity"
)

type BoardHitRequest struct {
	BreakId int64   `json:"break_id"`
	ItemIds []int64 `json:"item_ids"`
}

type BoardHitResponse struct {
	Success bool `json:"success"`
}

// BoardHit marks build cards as sold into a break (pending board hits), all or nothing.
func (s *Service) BoardHit(r *BoardHitRequest) (*BoardHitResponse, error) {
	if err := s.BoardHitRepositorier.BoardAddHits(r.BreakId, r.ItemIds); err != nil {
		return nil, err
	}
	return &BoardHitResponse{Success: true}, nil
}

type BreakHitsRequest struct {
	BreakId int64 `json:"break_id"`
}

type BreakHitsResponse struct {
	Hits    []*entity.BoardHit `json:"hits"`
	Pending int                `json:"pending"`
}

func (s *Service) BreakHits(r *BreakHitsRequest) (*BreakHitsResponse, error) {
	hits, err := s.BoardHitRepositorier.BoardBreakHits(r.BreakId)
	if err != nil {
		return nil, err
	}
	pending := 0
	for _, h := range hits {
		if h.Status == "pending" {
			pending++
		}
	}
	return &BreakHitsResponse{Hits: hits, Pending: pending}, nil
}

type BreakConfirmHitsResponse struct {
	Success    bool                   `json:"success"`
	Confirmed  int64                  `json:"confirmed"`
	Filled     int                    `json:"filled"`
	Unresolved []entity.UnresolvedHit `json:"unresolved"`
}

// BreakConfirmHits confirms the break's pending board hits; on an already verified show it also fills the buyers
// (a failure there is logged and does not undo the confirmation).
func (s *Service) BreakConfirmHits(r *BreakHitsRequest) (*BreakConfirmHitsResponse, error) {
	n, showId, verified, err := s.BoardHitRepositorier.BoardConfirmHits(r.BreakId)
	if err != nil {
		return nil, err
	}
	resp := &BreakConfirmHitsResponse{Success: true, Confirmed: n, Unresolved: []entity.UnresolvedHit{}}
	if verified {
		filled, unresolved, err := s.BoardHitRepositorier.BoardFillBuyers(showId)
		if err != nil {
			log.Printf("fill hit buyers for show %d after confirm: %v", showId, err)
		} else {
			resp.Filled, resp.Unresolved = filled, unresolved
		}
	}
	return resp, nil
}

type FillHitBuyersRequest struct {
	StreamId int64 `json:"stream_id"`
}

type FillHitBuyersResponse struct {
	Filled     int                    `json:"filled"`
	Unresolved []entity.UnresolvedHit `json:"unresolved"`
}

// FillHitBuyers fills the buyers of the confirmed board hits of a verified show. Idempotent.
func (s *Service) FillHitBuyers(r *FillHitBuyersRequest) (*FillHitBuyersResponse, error) {
	stream, err := s.StreamRepositorier.Get(r.StreamId)
	if err != nil {
		return nil, err
	}
	if stream.Status != entity.StreamStatusVerified {
		return nil, fmt.Errorf("the show is not verified yet")
	}
	filled, unresolved, err := s.BoardHitRepositorier.BoardFillBuyers(r.StreamId)
	if err != nil {
		return nil, err
	}
	return &FillHitBuyersResponse{Filled: filled, Unresolved: unresolved}, nil
}

// BreakBuild tells which planned show feeds the break's board; nil when the show has none attached.
func (s *Service) BreakBuild(r *BreakHitsRequest) (*entity.BreakBuild, error) {
	return s.BoardHitRepositorier.BoardBreakBuild(r.BreakId)
}

// BreakTeamPrices is what the price boards read per team: the break's build cards when it has any, otherwise the
// photos of the break's series (the old path).
func (s *Service) BreakTeamPrices(r *BreakHitsRequest) ([]*entity.SeriesTeamTotal, error) {
	totals, err := s.BoardHitRepositorier.BoardTeamPrices(r.BreakId)
	if err != nil {
		return nil, err
	}
	if len(totals) > 0 {
		return totals, nil
	}
	dayBreak, err := s.GetBreak(&GetBreakRequest{Id: r.BreakId})
	if err != nil {
		return nil, err
	}
	if dayBreak == nil || dayBreak.SeriesId == nil {
		return []*entity.SeriesTeamTotal{}, nil
	}
	return s.SeriesGetPrices(&SeriesGetPricesRequest{SeriesId: *dayBreak.SeriesId})
}

type BreakHitRemoveRequest struct {
	HitId int64 `json:"hit_id"`
}

// BreakHitRemove un-marks a card: it deletes its board hit, pending or confirmed, as long as no buyer is filled.
func (s *Service) BreakHitRemove(r *BreakHitRemoveRequest) (*BoardHitResponse, error) {
	if err := s.BoardHitRepositorier.BoardRemoveHit(r.HitId); err != nil {
		return nil, err
	}
	return &BoardHitResponse{Success: true}, nil
}

type BreakSpotHitRequest struct {
	BreakId int64 `json:"break_id"`
	SpotId  int64 `json:"spot_id"`
}

// BreakSpotHit records a hit for a break spot alone (no card entered), like mobwebapp's own Hit button.
func (s *Service) BreakSpotHit(r *BreakSpotHitRequest) (*BoardHitResponse, error) {
	if err := s.BoardHitRepositorier.BoardAddSpotHit(r.BreakId, r.SpotId); err != nil {
		return nil, err
	}
	return &BoardHitResponse{Success: true}, nil
}
