package sqldb

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func CreateTestDB(t *testing.T) *gorm.DB {
	dsn := ":memory:"
	db, err := gorm.Open(sqlite.Open(dsn))
	if err != nil {
		t.Fatal("unable to connect to database:", err)
	}
	return db
}
