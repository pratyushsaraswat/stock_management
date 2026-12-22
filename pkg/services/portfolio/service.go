package portfolio

import (
	"context"
	"time"

	"stocky/pkg/common"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type StaleChecker interface {
	IsStale(fetchedAt time.Time) bool
}

type Service struct {
	db     *sqlx.DB
	prices StaleChecker
}

func NewService(db *sqlx.DB, prices StaleChecker) *Service {
	return &Service{db: db, prices: prices}
}

func (s *Service) Portfolio(ctx context.Context, userID string) (Portfolio, error) {
	holdings, err := findHoldings(ctx, s.db, userID)
	if err != nil {
		return Portfolio{}, err
	}

	total := decimal.Zero
	for i := range holdings {
		holding := &holdings[i]
		value := holding.Quantity.Mul(holding.Price)
		total = total.Add(value)

		holding.Value = value.Round(common.MoneyScale)
		holding.PriceStale = s.prices.IsStale(holding.PriceUpdatedAt)
		holding.PriceUpdatedAt = holding.PriceUpdatedAt.In(common.IST)
	}
	return Portfolio{UserID: userID, Holdings: holdings, TotalValue: total.Round(common.MoneyScale)}, nil
}

func (s *Service) Stats(ctx context.Context, userID string) (Stats, error) {
	shares, err := findSharesRewardedSince(ctx, s.db, userID, common.StartOfToday())
	if err != nil {
		return Stats{}, err
	}
	portfolio, err := s.Portfolio(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	return Stats{UserID: userID, TodayShares: shares, CurrentValue: portfolio.TotalValue}, nil
}

func (s *Service) History(ctx context.Context, userID string) ([]DailyValue, error) {
	return findDailyValues(ctx, s.db, userID, common.StartOfToday().Format(time.DateOnly))
}
