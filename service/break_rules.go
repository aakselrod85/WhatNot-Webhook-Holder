package service

import (
	"fmt"
	"math"

	"github.com/SaloEater/WhatNot-Webhook-Holder/entity"
	"github.com/SaloEater/WhatNot-Webhook-Holder/repository"
)

const (
	buildModePerBreak = "per_break"
	buildModePool     = "series"
)

// breakBuildRules returns the break's planned show when the build path applies (it exists and has a mode).
func (s *Service) breakBuildRules(breakId int64) (*entity.BuildShowRules, error) {
	rules, err := s.BoardHitRepositorier.BoardShowRules(breakId)
	if err != nil {
		return nil, err
	}
	if rules == nil || rules.Mode == "" {
		return nil, nil
	}
	return rules, nil
}

// breakSeriesId returns the break's series id on the old path; nil when it has none.
func (s *Service) breakSeriesId(breakId int64) (*int64, error) {
	dayBreak, err := s.GetBreak(&GetBreakRequest{Id: breakId})
	if err != nil {
		return nil, err
	}
	if dayBreak == nil || dayBreak.SeriesId == nil {
		return nil, nil
	}
	return dayBreak.SeriesId, nil
}

type displayedRange struct{ low, high int64 }

// lineRange is the displayed range of a line: the custom values when both are set, otherwise the box kind's
// prices times the multiplier; whole dollars. nil when the line has neither.
func lineRange(l *entity.BuildShowLine) *displayedRange {
	if l.SignLow != nil && l.SignHigh != nil {
		return &displayedRange{int64(math.Round(*l.SignLow)), int64(math.Round(*l.SignHigh))}
	}
	if l.PriceLow != nil && l.PriceHigh != nil {
		m := l.SignMultiplier
		return &displayedRange{int64(math.Round(*l.PriceLow * m)), int64(math.Round(*l.PriceHigh * m))}
	}
	return nil
}

// sideCardsPrice is the displayed range of the line with the lowest displayed low, as "$low-$high" or "$low".
func sideCardsPrice(lines []*entity.BuildShowLine) string {
	var best *displayedRange
	for _, l := range lines {
		if rg := lineRange(l); rg != nil && (best == nil || rg.low < best.low) {
			best = rg
		}
	}
	if best == nil {
		return ""
	}
	if best.low == best.high {
		return fmt.Sprintf("$%d", best.low)
	}
	return fmt.Sprintf("$%d-$%d", best.low, best.high)
}

type BreakSeriesResponse struct {
	*entity.SeriesWithCount
	Source string `json:"source"`
}

// BreakSeries is the series widget data of a break: from its planned show when it has one, else its series.
func (s *Service) BreakSeries(r *BreakHitsRequest) (*BreakSeriesResponse, error) {
	rules, err := s.breakBuildRules(r.BreakId)
	if err != nil {
		return nil, err
	}
	if rules != nil {
		lines, err := s.BoardHitRepositorier.BoardShowLines(rules.PlannedShowId)
		if err != nil {
			return nil, err
		}
		unsold, sold, err := s.BoardHitRepositorier.BoardCardCounts(r.BreakId)
		if err != nil {
			return nil, err
		}
		var total int64
		for _, l := range lines {
			total += l.Qty
		}
		used := int64(0)
		if rules.Mode == buildModePool {
			used = rules.UsedBoxes
		}
		return &BreakSeriesResponse{
			SeriesWithCount: &entity.SeriesWithCount{
				Series: &entity.Series{
					Name:         rules.Title,
					Kind:         entity.SeriesKindCards,
					Status:       "open",
					DefaultPrice: sideCardsPrice(lines),
					TotalCards:   total,
					UsedCards:    used,
				},
				UnsoldCount: unsold,
				SoldCount:   sold,
			},
			Source: "build",
		}, nil
	}
	seriesId, err := s.breakSeriesId(r.BreakId)
	if err != nil || seriesId == nil {
		return nil, err
	}
	withCount, err := s.SeriesGetWithCount(&SeriesGetWithCountRequest{Id: *seriesId})
	if err != nil {
		return nil, err
	}
	return &BreakSeriesResponse{SeriesWithCount: withCount, Source: "series"}, nil
}

type BreakSeriesUpdateRequest struct {
	BreakId      int64  `json:"break_id"`
	Name         string `json:"name"`
	UsedCards    int64  `json:"used_cards"`
	DefaultPrice string `json:"default_price"`
	TotalCards   int64  `json:"total_cards"`
}

func (s *Service) BreakSeriesUpdate(r *BreakSeriesUpdateRequest) (*SeriesUpdateResponse, error) {
	rules, err := s.breakBuildRules(r.BreakId)
	if err != nil {
		return nil, err
	}
	if rules != nil {
		if rules.Mode != buildModePool {
			return nil, &repository.BoardHitError{Msg: "This show has no pool of boxes."}
		}
		if r.UsedCards < 0 {
			return nil, &repository.BoardHitError{Msg: "Used boxes cannot be negative."}
		}
		if err := s.BoardHitRepositorier.BoardSetUsedBoxes(rules.PlannedShowId, r.UsedCards); err != nil {
			return nil, err
		}
		return &SeriesUpdateResponse{Success: true}, nil
	}
	seriesId, err := s.breakSeriesId(r.BreakId)
	if err != nil {
		return nil, err
	}
	if seriesId == nil {
		return nil, &repository.BoardHitError{Msg: "This break has no series."}
	}
	return s.SeriesUpdate(&SeriesUpdateRequest{
		Id: *seriesId, Name: r.Name, UsedCards: r.UsedCards, DefaultPrice: r.DefaultPrice, TotalCards: r.TotalCards,
	})
}

type BreakBoxesPerBreakResponse struct {
	Amount int64 `json:"amount"`
}

func (s *Service) BreakBoxesPerBreak(r *BreakHitsRequest) (*BreakBoxesPerBreakResponse, error) {
	rules, err := s.breakBuildRules(r.BreakId)
	if err != nil {
		return nil, err
	}
	if rules != nil {
		return &BreakBoxesPerBreakResponse{Amount: rules.BoxesPerBreak}, nil
	}
	seriesId, err := s.breakSeriesId(r.BreakId)
	if err != nil {
		return nil, err
	}
	if seriesId == nil {
		return &BreakBoxesPerBreakResponse{}, nil
	}
	w, err := s.GetWidgetSeriesBoxesPerBreak(&GetWidgetSeriesBoxesPerBreakRequest{SeriesId: *seriesId})
	if err != nil {
		return nil, err
	}
	return &BreakBoxesPerBreakResponse{Amount: int64(w.Amount)}, nil
}

type BreakBoxesPerBreakUpdateRequest struct {
	BreakId int64 `json:"break_id"`
	Amount  int64 `json:"amount"`
}

func (s *Service) BreakBoxesPerBreakUpdate(r *BreakBoxesPerBreakUpdateRequest) (*UpdateWidgetSeriesBoxesPerBreakResponse, error) {
	rules, err := s.breakBuildRules(r.BreakId)
	if err != nil {
		return nil, err
	}
	if rules != nil {
		if rules.Mode != buildModePool {
			return nil, &repository.BoardHitError{Msg: "This show has no pool of boxes."}
		}
		if r.Amount < 0 {
			return nil, &repository.BoardHitError{Msg: "Boxes per break cannot be negative."}
		}
		if err := s.BoardHitRepositorier.BoardSetBoxesPerBreak(rules.PlannedShowId, r.Amount); err != nil {
			return nil, err
		}
		return &UpdateWidgetSeriesBoxesPerBreakResponse{Success: true}, nil
	}
	seriesId, err := s.breakSeriesId(r.BreakId)
	if err != nil {
		return nil, err
	}
	if seriesId == nil {
		return nil, &repository.BoardHitError{Msg: "This break has no series."}
	}
	return s.UpdateWidgetSeriesBoxesPerBreak(&UpdateWidgetSeriesBoxesPerBreakRequest{SeriesId: *seriesId, Amount: int(r.Amount)})
}

// BreakPriceRanges: the break's price_ranges series when it has one, else the planned show's lines (per_break
// shows), else empty. A plain array.
func (s *Service) BreakPriceRanges(r *BreakHitsRequest) ([]*entity.SeriesPriceRange, error) {
	seriesId, err := s.breakSeriesId(r.BreakId)
	if err != nil {
		return nil, err
	}
	if seriesId != nil {
		series, err := s.SeriesGet(&SeriesGetRequest{Id: *seriesId})
		if err != nil {
			return nil, err
		}
		if series != nil && series.Kind == entity.SeriesKindPriceRanges {
			return s.SeriesPriceRangeList(&SeriesPriceRangeListRequest{SeriesId: *seriesId})
		}
	}
	ranges := []*entity.SeriesPriceRange{}
	rules, err := s.breakBuildRules(r.BreakId)
	if err != nil || rules == nil || rules.Mode != buildModePerBreak {
		return ranges, err
	}
	lines, err := s.BoardHitRepositorier.BoardShowLines(rules.PlannedShowId)
	if err != nil {
		return nil, err
	}
	for i, l := range lines {
		rg := lineRange(l)
		if rg == nil {
			continue
		}
		if (l.BreakFrom != nil && rules.BreakNumber < *l.BreakFrom) || (l.BreakTo != nil && rules.BreakNumber > *l.BreakTo) {
			continue
		}
		to := int(rg.high)
		ranges = append(ranges, &entity.SeriesPriceRange{
			Id: l.Id, PriceFrom: int(rg.low), PriceTo: &to, Count: int(l.Qty), Label: l.Label, SortOrder: i,
		})
	}
	return ranges, nil
}
