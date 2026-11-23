package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"feastogether/config"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	content := `[user]
account = 0912341234
password = secret
ga = GA1.1.111
ga_9PQXQP3QD6 = GS1.1.222

[restaurant]
storeID = S2212290001
peopleCount = 2
mealPeriod = lunch
mealDate = 2023-01-01
mealTime = 11:30
`
	if err := os.WriteFile(filepath.Join(dir, "config.ini"), []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config.ini: %v", err)
	}

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.User.Account != "0912341234" {
		t.Errorf("User.Account = %q, want %q", cfg.User.Account, "0912341234")
	}
	if cfg.User.Password != "secret" {
		t.Errorf("User.Password = %q, want %q", cfg.User.Password, "secret")
	}
	if cfg.User.GA != "GA1.1.111" {
		t.Errorf("User.GA = %q, want %q", cfg.User.GA, "GA1.1.111")
	}
	if cfg.User.GA9PQXQP3QD6 != "GS1.1.222" {
		t.Errorf("User.GA9PQXQP3QD6 = %q, want %q", cfg.User.GA9PQXQP3QD6, "GS1.1.222")
	}
	if cfg.Restaurant.StoreID != "S2212290001" {
		t.Errorf("Restaurant.StoreID = %q, want %q", cfg.Restaurant.StoreID, "S2212290001")
	}
	if cfg.Restaurant.PeopleCount != 2 {
		t.Errorf("Restaurant.PeopleCount = %d, want %d", cfg.Restaurant.PeopleCount, 2)
	}
	if cfg.Restaurant.MealPeriod != "lunch" {
		t.Errorf("Restaurant.MealPeriod = %q, want %q", cfg.Restaurant.MealPeriod, "lunch")
	}
	if cfg.Restaurant.MealDate != "2023-01-01" {
		t.Errorf("Restaurant.MealDate = %q, want %q", cfg.Restaurant.MealDate, "2023-01-01")
	}
	if cfg.Restaurant.MealTime != "11:30" {
		t.Errorf("Restaurant.MealTime = %q, want %q", cfg.Restaurant.MealTime, "11:30")
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := config.Load(t.TempDir())
	if err == nil {
		t.Fatal("Load() expected error for missing config.ini, got nil")
	}
}
