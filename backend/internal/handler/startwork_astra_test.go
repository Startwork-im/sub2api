package handler

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type astraWSRepo struct{ *wsGroupPricingAPIKeyRepoStub }

func (astraWSRepo) AstraSpend(context.Context, int64, int64, time.Time, time.Time) (*big.Rat, error) {
	return big.NewRat(10, 1), nil
}

func TestStartworkAstraWebSocket(t *testing.T) {
	t.Setenv("STARTWORK_ASTRA_ORG_ID", "example")
	t.Setenv("STARTWORK_ASTRA_DAILY_USD", "10")
	const astra = `{"type":"response.create","model":"gpt-6.3-astra","stream":false}`
	for _, mode := range []string{service.OpenAIWSIngressModePassthrough, service.OpenAIWSIngressModeDedicated} {
		for _, first := range []bool{true, false} {
			repo := astraWSRepo{newWSGroupPricingAPIKeyRepoStub(1)}
			repo.apiKey.User.Email = "sw-example@direct.startwork.invalid"
			tc := openAIResponsesWSUsageLogCase{
				apiKeyService:    service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, &config.Config{}),
				apiKeyCredential: wsGroupPricingKey, ingressMode: mode,
				firstFrameCloseExpected: first, secondTurnCloseExpected: !first,
				firstPayload: astra, closeReason: service.ErrAstraSpent.Error(),
			}
			if !first {
				tc.firstPayload, tc.secondPayload = wsGroupPricingFirst, astra
			}
			runOpenAIResponsesWebSocketUsageLogCase(t, tc)
		}
	}
}
