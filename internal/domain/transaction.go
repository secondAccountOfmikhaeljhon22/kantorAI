package domain

import "context"

// Transactor dipakai service untuk menjalankan beberapa operasi repository
// dalam satu transaksi database, tanpa service tahu detail SQL.
//
//	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
//		if err := s.userRepo.Create(ctx, u); err != nil { return err }
//		return s.auditRepo.Log(ctx, "user created")
//	})
type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
