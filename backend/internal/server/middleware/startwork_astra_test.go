package middleware

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type astraHTTPRepo struct{ service.APIKeyRepository }

func (astraHTTPRepo) AstraSpend(_ context.Context, owner, id int64, _, _ time.Time) (*big.Rat, error) {
	if owner != 4 || id != 5 {
		return nil, context.DeadlineExceeded
	}
	return big.NewRat(10, 1), nil
}

func TestStartworkAstraHTTP(t *testing.T) {
	t.Setenv("STARTWORK_ASTRA_ORG_ID", "example")
	t.Setenv("STARTWORK_ASTRA_DAILY_USD", "10")
	keys := service.NewAPIKeyService(astraHTTPRepo{}, nil, nil, nil, nil, nil, nil)
	router := gin.New()
	key := &service.APIKey{ID: 5, UserID: 4, User: &service.User{Email: "sw-example@direct.startwork.invalid"}}
	router.Use(func(c *gin.Context) { c.Set(string(ContextKeyAPIKey), key) }, CheckGatewayFields(keys))
	for _, path := range []string{"/v1/responses", "/v1/chat/completions", "/responses", "/backend-api/codex/responses"} {
		router.POST(path, func(c *gin.Context) { c.Status(200) })
		for body, want := range map[string]int{
			`{"model":"gpt-6.3-astra","stream":true}`:         429,
			`{"model":"gpt-6.3-astra-xhigh"}`:                 429,
			`{"model":"gpt-6.2-sol","stream":true}`:           200,
			`{"model":"gpt-6.2-astra"}`:                       200,
			`{"model":"gpt-6.2-sol","model":"gpt-6.3-astra"}`: 400,
		} {
			w := doJSON(t, router, "POST", path, body)
			if w.Code != want {
				t.Fatalf("%s %s got %d, want %d", path, body, w.Code, want)
			}
		}
	}
}
