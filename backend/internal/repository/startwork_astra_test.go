package repository

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestStartworkAstraSpend(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Now()
	end := start.Add(24 * time.Hour)
	mock.ExpectQuery(`FROM usage_logs WHERE user_id=\$1 AND api_key_id=\$2 AND created_at >= \$3 AND created_at < \$4`).WithArgs(7, 11, start, end).WillReturnRows(sqlmock.NewRows([]string{"requested_model", "model", "cost"}).
		AddRow("gpt-6.3-astra-high", "gpt-6.3-astra", "9.9999999999").
		AddRow("gpt-6.3-astra", "gpt-6.3-astra", "0.0000000001").
		AddRow("gpt-6.2-sol", "gpt-6.2-sol", "120.0000000000"))
	repo := &apiKeyRepository{sql: db}
	total, err := repo.AstraSpend(context.Background(), 7, 11, start, end)
	if err != nil || total.Cmp(big.NewRat(10, 1)) != 0 {
		t.Fatal(total, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
