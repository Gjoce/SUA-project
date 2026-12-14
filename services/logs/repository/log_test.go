package repository

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"library/logs/model"
)

func TestListBetweenUsesImportTime(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "logs.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.AutoMigrate(&model.Log{}); err != nil {
		t.Fatal(err)
	}

	day := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	nextDay := day.AddDate(0, 0, 1)
	repo := NewLogRepository(db)
	if err := repo.CreateAll([]model.Log{
		{Message: "imported on selected day", Timestamp: day.Add(-time.Hour), ImportedAt: day},
		{Message: "imported on next day", Timestamp: day, ImportedAt: nextDay},
	}); err != nil {
		t.Fatal(err)
	}

	logs, err := repo.ListBetween(day, nextDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Message != "imported on selected day" {
		t.Fatalf("ListBetween returned %+v", logs)
	}
}
