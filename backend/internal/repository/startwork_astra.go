package repository

import (
	"context"
	"errors"
	"math/big"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
)

// Group first to use the gateway's model spelling rules without scanning
// every individual request in Go. The time range uses the API key/date index.
func (r *apiKeyRepository) AstraSpend(ctx context.Context, owner, key int64, from, to time.Time) (*big.Rat, error) {
	rows, err := r.sql.QueryContext(ctx, `SELECT COALESCE(NULLIF(requested_model,''),model), model, SUM(actual_cost)::text
 FROM usage_logs WHERE user_id=$1 AND api_key_id=$2 AND created_at >= $3 AND created_at < $4 GROUP BY 1,2`, owner, key, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	total := new(big.Rat)
	for rows.Next() {
		var requested, model, amount string
		if err := rows.Scan(&requested, &model, &amount); err != nil {
			return nil, err
		}
		if openai.GPT63ModelID(requested) != "gpt-6.3-astra" && openai.GPT63ModelID(model) != "gpt-6.3-astra" {
			continue
		}
		cost, ok := new(big.Rat).SetString(amount)
		if !ok || cost.Sign() < 0 {
			return nil, errors.New("invalid Astra usage cost")
		}
		total.Add(total, cost)
	}
	return total, rows.Err()
}
