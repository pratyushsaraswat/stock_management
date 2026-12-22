package reward

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"stocky/pkg/common"
	"stocky/pkg/services/ledger"
	"stocky/pkg/services/stock"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type PriceSource interface {
	Current(ctx context.Context, symbol string) (decimal.Decimal, error)
}

type Service struct {
	db     *sqlx.DB
	prices PriceSource
}

func NewService(db *sqlx.DB, prices PriceSource) *Service {
	return &Service{db: db, prices: prices}
}

func (s *Service) Create(ctx context.Context, request CreateRequest) (reward Reward, created bool, err error) {
	if err := request.prepare(); err != nil {
		return Reward{}, false, err
	}

	existing, err := s.findExisting(ctx, request)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Reward{}, false, err
	}
	price, err := s.prices.Current(ctx, request.Symbol)
	if err != nil {
		return Reward{}, false, err
	}
	event, err := s.record(ctx, stock.Event{
		EventKey:   &request.EventID,
		UserID:     request.UserID,
		Type:       stock.EventReward,
		Symbol:     request.Symbol,
		Quantity:   request.Quantity,
		UnitPrice:  price,
		OccurredAt: request.RewardedAt,
	})
	if errors.Is(err, stock.ErrDuplicateEvent) {
		existing, err := s.findExisting(ctx, request)
		return existing, false, err
	}
	if err != nil {
		return Reward{}, false, err
	}
	return toReward(event), true, nil
}

func (s *Service) Reverse(ctx context.Context, id int64) error {
	original, err := findByID(ctx, s.db, id)
	if errors.Is(err, sql.ErrNoRows) {
		return common.NotFound("reward not found")
	}
	if err != nil {
		return err
	}

	price, err := s.prices.Current(ctx, original.Symbol)
	if err != nil {
		return err
	}

	_, err = s.record(ctx, stock.Event{
		UserID:     original.UserID,
		Type:       stock.EventReversal,
		Symbol:     original.Symbol,
		Quantity:   original.Quantity.Neg(),
		UnitPrice:  price,
		ReversesID: &original.ID,
		OccurredAt: time.Now(),
	}, func(tx *sqlx.Tx) error {
		return ensureNotSplit(ctx, tx, original)
	})
	if errors.Is(err, stock.ErrDuplicateEvent) {
		return common.Conflict("reward is already reversed")
	}
	return err
}

func (s *Service) Today(ctx context.Context, userID string) ([]Reward, error) {
	events, err := findSince(ctx, s.db, userID, common.StartOfToday())
	if err != nil {
		return nil, err
	}

	rewards := make([]Reward, 0, len(events))
	for _, event := range events {
		rewards = append(rewards, toReward(event))
	}
	return rewards, nil
}

func (s *Service) findExisting(ctx context.Context, request CreateRequest) (Reward, error) {
	event, err := findByKey(ctx, s.db, request.EventID)
	logrus.Infof("findExisting: event: %+v, err: %v", event, err)
	if err != nil {
		logrus.WithError(err).WithField("eventId", request.EventID).Error("failed to find existing reward by eventId")
		return Reward{}, err
	}
	if !request.matches(event) {
		return Reward{}, common.Conflict("eventId is already used for a different reward")
	}
	return toReward(event), nil
}

func (s *Service) record(ctx context.Context, event stock.Event, checks ...func(tx *sqlx.Tx) error) (stock.Event, error) {
	err := common.WithTransaction(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := stock.LockForTrade(ctx, tx, event.Symbol); err != nil {
			return err
		}
		for _, check := range checks {
			if err := check(tx); err != nil {
				return err
			}
		}

		var err error
		if event, err = stock.SaveEvent(ctx, tx, event); err != nil {
			return err
		}
		return ledger.Save(ctx, tx, event.ID, ledger.TradeEntries(event.Symbol, event.Quantity, event.UnitPrice))
	})
	if err != nil {
		return stock.Event{}, err
	}

	logrus.WithFields(logrus.Fields{
		"id": event.ID, "type": event.Type, "symbol": event.Symbol, "quantity": event.Quantity,
	}).Info("stock event recorded")
	return event, nil
}

func ensureNotSplit(ctx context.Context, tx *sqlx.Tx, original stock.Event) error {
	split, err := wasSplitAfter(ctx, tx, original)
	if err != nil {
		return err
	}
	if split {
		return common.Conflict("reward cannot be reversed after a stock split")
	}
	return nil
}
