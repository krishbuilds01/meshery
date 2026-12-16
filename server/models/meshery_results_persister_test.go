package models

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/meshery/meshkit/database"
	"github.com/meshery/meshkit/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestMesheryResultsPersisterGetResults_SearchAndOrder(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to create in-memory database: %v", err)
	}
	if err := db.AutoMigrate(&MesheryResult{}); err != nil {
		t.Fatalf("failed to auto-migrate meshery results: %v", err)
	}
	log, err := logger.New("test", logger.Options{})
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	persister := &MesheryResultsPersister{DB: &database.Handler{DB: db}}
	profileID := uuid.Must(uuid.NewV4())
	otherProfileID := uuid.Must(uuid.NewV4())
	now := time.Now().UTC().Round(time.Second)

	seed := []struct {
		id        string
		name      string
		mesh      string
		profileID uuid.UUID
		startTime *time.Time
	}{
		{"11111111-1111-4111-8111-111111111111", "alpha-run", "istio", profileID, timePtr(now.Add(-3 * time.Hour))},
		{"22222222-2222-4222-8222-222222222222", "beta-run", "linkerd", profileID, timePtr(now.Add(-2 * time.Hour))},
		{"33333333-3333-4333-8333-333333333333", "gamma-test", "istio", profileID, timePtr(now.Add(-time.Hour))},
		{"44444444-4444-4444-8444-444444444444", "delta", "cilium", profileID, nil},
		{"55555555-5555-4555-8555-555555555555", "alpha-other", "istio", otherProfileID, timePtr(now)},
	}
	for _, s := range seed {
		err := db.Exec(
			"INSERT INTO meshery_results (id, name, mesh, performance_profile, result, test_start_time) VALUES (?, ?, ?, ?, ?, ?)",
			s.id, s.name, s.mesh, s.profileID.String(), "{}", s.startTime,
		).Error
		if err != nil {
			t.Fatalf("failed to seed result %s: %v", s.name, err)
		}
	}

	for _, tc := range []struct {
		search string
		order  string
		want   []string
	}{
		{"", "name asc", []string{"alpha-run", "beta-run", "delta", "gamma-test"}},
		{"", "name desc", []string{"gamma-test", "delta", "beta-run", "alpha-run"}},
		{"", "mesh asc", []string{"delta", "alpha-run", "gamma-test", "beta-run"}},
		{"", "testStartTime asc", []string{"alpha-run", "beta-run", "gamma-test", "delta"}},
		{"", "testStartTime desc", []string{"gamma-test", "beta-run", "alpha-run", "delta"}},
		{"RUN", "", []string{"beta-run", "alpha-run"}},
		{"gamma", "name asc", []string{"gamma-test"}},
	} {
		got, err := persister.GetResults(0, 10, tc.search, tc.order, profileID.String(), log)
		if err != nil {
			t.Fatalf("GetResults(search=%q, order=%q): %v", tc.search, tc.order, err)
		}
		var page MesheryResultPage
		if err := json.Unmarshal(got, &page); err != nil {
			t.Fatalf("search %q order %q: decode response: %v", tc.search, tc.order, err)
		}
		names := make([]string, 0, len(page.Results))
		for _, result := range page.Results {
			names = append(names, result.Name)
		}
		if !reflect.DeepEqual(names, tc.want) {
			t.Errorf("search %q order %q: got %v, want %v", tc.search, tc.order, names, tc.want)
		}
		if page.TotalCount != len(tc.want) {
			t.Errorf("search %q order %q: totalCount got %d, want %d", tc.search, tc.order, page.TotalCount, len(tc.want))
		}
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}
