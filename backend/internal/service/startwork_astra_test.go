package service

import (
	"context"
	"math/big"
	"testing"
	"time"
)

type astraTestRepo struct {
	APIKeyRepository
	calls int
}

func (r *astraTestRepo) AstraSpend(_ context.Context, owner, key int64, from, to time.Time) (*big.Rat, error) {
	r.calls++
	if owner != 7 || to.Sub(from) != 24*time.Hour {
		return nil, errAstraUnavailable
	}
	switch key {
	case 1:
		return big.NewRat(10, 1), nil
	case 2:
		return big.NewRat(99999999999, 10000000000), nil
	default:
		return nil, context.DeadlineExceeded
	}
}

func TestStartworkAstra(t *testing.T) {
	astraOwner := "sw-example@direct.startwork.invalid"
	repo := &astraTestRepo{}
	svc := &APIKeyService{apiKeyRepo: repo, astra: astraQuota{owner: astraOwner, limit: big.NewRat(10, 1)}}
	for _, tc := range []struct {
		email, model string
		key          int64
		want         error
		reads        int
	}{
		{astraOwner, "gpt-6.3-astra", 1, ErrAstraSpent, 1},
		{astraOwner, "gpt-6.3-astra", 2, nil, 1},
		{astraOwner, "openai/GPT-6.3-ASTRA-high", 1, ErrAstraSpent, 1},
		{astraOwner, "gpt-6.3-astra-2026-12-01", 1, ErrAstraSpent, 1},
		{astraOwner, "gpt-6.2-astra", 1, nil, 0},
		{astraOwner, "gpt-6.2-sol", 1, nil, 0},
		{astraOwner, "gpt-6-astra", 1, nil, 0},
		{"other@example.com", "gpt-6.3-astra", 1, nil, 0},
		{astraOwner, "gpt-6.3-astra", 3, errAstraUnavailable, 1},
	} {
		repo.calls = 0
		key := &APIKey{ID: tc.key, UserID: 7, User: &User{Email: tc.email}}
		got := svc.CheckAstraQuota(context.Background(), key, []string{"gpt-6.2-sol", tc.model})
		if got != tc.want || repo.calls != tc.reads {
			t.Fatalf("%+v: %v, %d reads", tc, got, repo.calls)
		}
	}
	boundary := time.Date(2026, 12, 12, 16, 0, 0, 0, time.UTC)
	_, end := astraWindow(boundary.Add(-time.Nanosecond))
	start, _ := astraWindow(boundary)
	if !start.Equal(boundary) || !end.Equal(start) {
		t.Fatal(start, end)
	}
}
