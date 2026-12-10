package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// DBTX adalah kumpulan method yang dimiliki *sql.DB maupun *sql.Tx.
// Repository menulis query lewat interface ini, sehingga query yang sama
// bisa berjalan di dalam atau di luar transaksi.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type txKey struct{}

// Conn mengembalikan transaksi aktif dari context jika ada, jika tidak *sql.DB.
// Pakai di setiap method repository:
//
//	row := repository.Conn(ctx, r.db).QueryRowContext(ctx, `SELECT ... WHERE id = $1`, id)
func Conn(ctx context.Context, db *sql.DB) DBTX {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return db
}

// TxManager menjalankan beberapa operasi repository dalam satu transaksi.
// Service memakainya lewat interface domain.Transactor.
type TxManager struct {
	db *sql.DB
}

// NewTxManager membuat TxManager.
func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}

// WithTx menjalankan fn dalam transaksi. Commit jika fn sukses, rollback jika error/panic.
// Jika sudah ada transaksi di context, fn ikut transaksi yang sama.
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	if _, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
			}
			return
		}
		if cErr := tx.Commit(); cErr != nil {
			err = fmt.Errorf("commit tx: %w", cErr)
		}
	}()

	return fn(context.WithValue(ctx, txKey{}, tx))
}
