package service

import (
	"context"
	"errors"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
)

// This policy is opt-in on the dedicated Next Router instance. The ordinary
// team account owns one stable key per member. Never cap the shared group.
type astraQuota struct {
	owner string
	limit *big.Rat
}

func loadAstraQuota() astraQuota {
	org := strings.TrimSpace(os.Getenv("STARTWORK_ASTRA_ORG_ID"))
	if org == "" {
		return astraQuota{}
	}
	limit, _ := new(big.Rat).SetString(os.Getenv("STARTWORK_ASTRA_DAILY_USD"))
	return astraQuota{owner: "sw-" + org + "@direct.startwork.invalid", limit: limit}
}

var ErrAstraSpent = errors.New("Daily GPT-6.3 Astra quota reached. Resets at midnight in Shanghai.")
var errAstraUnavailable = errors.New("GPT-6.3 Astra quota temporarily unavailable")

func (s *APIKeyService) HasAstraQuota(k *APIKey) bool {
	return s != nil && s.astra.owner != "" && k != nil && k.User != nil && k.User.Email == s.astra.owner
}

type astraReader interface {
	AstraSpend(context.Context, int64, int64, time.Time, time.Time) (*big.Rat, error)
}

func (s *APIKeyService) CheckAstraQuota(ctx context.Context, key *APIKey, models []string) error {
	if !s.HasAstraQuota(key) {
		return nil
	}
	for _, model := range models {
		if openai.GPT63ModelID(model) != "gpt-6.3-astra" {
			continue
		}
		if s.astra.limit == nil || s.astra.limit.Sign() <= 0 {
			return errAstraUnavailable
		}
		repo, ok := s.apiKeyRepo.(astraReader)
		if !ok {
			return errAstraUnavailable
		}
		from, to := astraWindow(time.Now())
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		spent, err := repo.AstraSpend(ctx, key.UserID, key.ID, from, to)
		if err != nil || spent == nil {
			return errAstraUnavailable
		}
		if spent.Cmp(s.astra.limit) >= 0 {
			return ErrAstraSpent
		}
		break
	}
	return nil
}

func astraWindow(now time.Time) (time.Time, time.Time) {
	zone := time.FixedZone("Asia/Shanghai", 8*60*60)
	y, m, d := now.In(zone).Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, zone)
	return start, start.AddDate(0, 0, 1)
}
