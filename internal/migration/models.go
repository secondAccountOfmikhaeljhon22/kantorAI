package migration

// Models mengembalikan daftar struct skema yang akan di-migrate oleh GORM.
// Struct di sini HANYA untuk definisi tabel (kolom, index, constraint),
// bukan entity domain. Urutkan dari tabel induk ke tabel anak (yang punya foreign key).
//
// Contoh menambah tabel:
//
//	type User struct {
//		ID        int64     `gorm:"primaryKey"`
//		Name      string    `gorm:"type:varchar(100);not null"`
//		Email     string    `gorm:"type:varchar(150);uniqueIndex;not null"`
//		CreatedAt time.Time `gorm:"not null;default:now()"`
//		UpdatedAt time.Time `gorm:"not null;default:now()"`
//	}
//
//	func (User) TableName() string { return "users" }
//
// lalu daftarkan: return []any{&User{}}
func Models() []any {
	return []any{}
}
