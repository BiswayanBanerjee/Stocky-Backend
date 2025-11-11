package service

import (
	"context"
	"database/sql"
	"fmt"
	

	"stocky-backend/internal/model"
)

type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// CreateReward inserts a new reward
func (s *Service) CreateReward(ctx context.Context, r model.Reward) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO rewards (request_id, user_id, symbol, shares, timestamp, source, note)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		r.RequestID, r.UserID, r.Symbol, r.Shares, r.Timestamp, r.Source, r.Note)
	if err != nil {
		return fmt.Errorf("insert reward: %w", err)
	}
	return nil
}

// GetTodayRewards fetches today's rewards for a user
func (s *Service) GetTodayRewards(ctx context.Context, userID string) ([]model.Reward, error) {
	query := `
		SELECT id, request_id, user_id, symbol, shares, timestamp, source, note, created_at
		FROM rewards
		WHERE user_id = $1
		  AND DATE(timestamp) = CURRENT_DATE
	`
	rows, err := s.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []model.Reward
	for rows.Next() {
		var r model.Reward
		if err := rows.Scan(&r.ID, &r.RequestID, &r.UserID, &r.Symbol, &r.Shares, &r.Timestamp, &r.Source, &r.Note, &r.CreatedAt); err != nil {
			return nil, err
		}
		rewards = append(rewards, r)
	}
	return rewards, nil
}

// GetHistoricalINR returns total INR value of rewards per date for a user
func (s *Service) GetHistoricalINR(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	query := `
		SELECT DATE(timestamp) as date, 
		       SUM(shares * 2500.0) as total_inr
		FROM rewards
		WHERE user_id = $1
		GROUP BY DATE(timestamp)
		ORDER BY date DESC;
	`

	rows, err := s.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var date string
		var total float64
		if err := rows.Scan(&date, &total); err != nil {
			return nil, err
		}
		result = append(result, map[string]interface{}{
			"date":      date,
			"total_inr": total,
		})
	}
	return result, nil
}

// GetUserStats returns total shares and portfolio INR per stock for a user
func (s *Service) GetUserStats(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	query := `
		SELECT symbol, 
		       SUM(shares) AS total_shares,
		       SUM(shares * 2500.0) AS total_inr
		FROM rewards
		WHERE user_id = $1
		GROUP BY symbol;
	`
	rows, err := s.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []map[string]interface{}
	for rows.Next() {
		var symbol string
		var shares, inr float64
		if err := rows.Scan(&symbol, &shares, &inr); err != nil {
			return nil, err
		}
		stats = append(stats, map[string]interface{}{
			"symbol":       symbol,
			"total_shares": shares,
			"total_inr":    inr,
		})
	}
	return stats, nil
}

