package fixtures

import (
	"testing"

	"github.com/Baroneee/EBVN_Assignment_1/pkg/sqldb"
	"gorm.io/gorm"
)

type Fixture interface {
	SetupDB(db *gorm.DB)

	Migrate() error

	GenerateData() error

	DB() *gorm.DB
}

type base struct {
	db *gorm.DB
}

func (b *base) SetupDB(db *gorm.DB)  {
	b.db = db
}

func (b *base) DB() *gorm.DB {
	return b.db
}

func NewFixture(t *testing.T, fix Fixture) *gorm.DB {
	fix.SetupDB(sqldb.CreateTestDB(t))

	err := fix.Migrate()
	if err != nil {
		t.Fatal("unable to migrate database:", err)
	}

	err = fix.GenerateData()
	if err != nil {
		t.Fatal("unable to generate test data:", err)
	}

	return fix.DB()
}