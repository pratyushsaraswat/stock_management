package price

import (
	"context"
	"time"

	"stocky/pkg/common"
	"stocky/pkg/services/stock"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

const fetchTimeout = 5 * time.Second

type Service struct {
	db       *sqlx.DB
	provider Provider
	interval time.Duration
}

func NewService(db *sqlx.DB, provider Provider, interval time.Duration) *Service {
	return &Service{db: db, provider: provider, interval: interval}
}

func (s *Service) IsStale(fetchedAt time.Time) bool {
	return time.Since(fetchedAt) > 2*s.interval
}

func (s *Service) Current(ctx context.Context, symbol string) (decimal.Decimal, error) {
	exists, err := stock.Exists(ctx, s.db, symbol)
	if err != nil {
		return decimal.Zero, err
	}
	if !exists {
		return decimal.Zero, common.NotFound("stock not found: " + symbol)
	}

	latest, err := Latest(ctx, s.db, symbol)
	if err == nil && !s.IsStale(latest.FetchedAt) {
		return latest.Price, nil
	}

	fresh, err := s.refresh(ctx, symbol)
	if err != nil {
		logrus.WithError(err).WithField("symbol", symbol).Error("price refresh failed")
		return decimal.Zero, common.Unavailable("price not available for " + symbol)
	}
	return fresh, nil
}

func (s *Service) StartScheduler(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		s.refreshAll(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) refreshAll(ctx context.Context) {
	symbols, err := stock.ActiveSymbols(ctx, s.db)
	if err != nil {
		logrus.WithError(err).Error("loading stocks for price refresh failed")
		return
	}

	updated := 0
	for _, symbol := range symbols {
		if _, err := s.refresh(ctx, symbol); err != nil {
			logrus.WithError(err).WithField("symbol", symbol).Error("price refresh failed, keeping last price")
			continue
		}
		updated++
	}
	logrus.WithFields(logrus.Fields{"updated": updated, "total": len(symbols)}).Info("prices refreshed")
}

func (s *Service) refresh(ctx context.Context, symbol string) (decimal.Decimal, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	price, err := s.provider.FetchPrice(ctx, symbol)
	if err != nil {
		return decimal.Zero, err
	}
	return price, Save(ctx, s.db, symbol, price)
}
