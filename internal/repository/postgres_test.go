package repository

import (
	"context"
	"database/sql"
	"testing"
)

func TestConn_FallsBackToDB(t *testing.T) {
	db := &sql.DB{}
	if got := Conn(context.Background(), db); got != DBTX(db) {
		t.Fatal("expected *sql.DB when no tx in context")
	}
}

func TestConn_UsesTxFromContext(t *testing.T) {
	tx := &sql.Tx{}
	ctx := context.WithValue(context.Background(), txKey{}, tx)
	if got := Conn(ctx, &sql.DB{}); got != DBTX(tx) {
		t.Fatal("expected *sql.Tx from context")
	}
}

func TestWithTx_NestedReusesTx(t *testing.T) {
	tx := &sql.Tx{}
	ctx := context.WithValue(context.Background(), txKey{}, tx)
	called := false
	err := NewTxManager(&sql.DB{}).WithTx(ctx, func(ctx context.Context) error {
		called = true
		if Conn(ctx, nil) != DBTX(tx) {
			t.Fatal("nested call should reuse outer tx")
		}
		return nil
	})
	if err != nil || !called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}
