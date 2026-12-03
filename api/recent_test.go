package api

import (
	"encoding/json/v2"
	"testing"
)

func TestGetRecentLoginBonusForRegionParsesLoginBonuses(t *testing.T) {
	var recent Recent
	err := json.Unmarshal([]byte(`{
		"loginBonuses": {
			"123": {
				"caption": ["JP", "EN"],
				"publishedAt": ["1704067200000", "1704067200000", null, null, null],
				"closedAt": ["4102444800000", "4102444800000", null, null, null]
			},
			"124": {
				"caption": ["JP future", "EN future"],
				"publishedAt": ["4102444800000", "4102444800000", null, null, null],
				"closedAt": ["4102444800000", null, null, null, null]
			}
		}
	}`), &recent)
	if err != nil {
		t.Fatalf("failed to unmarshal recent login bonuses: %v", err)
	}

	results := recent.GetRecentLoginBonusForRegion(RegionEN)
	if len(results) != 1 {
		t.Fatalf("expected 1 active EN login bonus, got %d", len(results))
	}
	if results[0].id != "123" {
		t.Fatalf("expected login bonus ID 123, got %q", results[0].id)
	}
}

func TestGetRecentByRegion(t *testing.T) {
	client := NewApi(nil)
	// Get recent data first
	recent, err := client.GetRecent(t.Context())
	if err != nil {
		t.Fatalf("Expected no error when getting recent data, got error: %v", err)
	}
	if recent == nil {
		t.Fatal("Expected recent data to be non-empty")
	}
	if err = recent.UpdateRecent(t.Context()); err != nil {
		t.Fatalf("Expected no error when updating recent data, got error: %v", err)
	}
	if len(recent.GetRecentEventsForRegion(RegionCN)) == 0 {
		t.Fatal("Expected recent events for region CN to be non-empty")
	}
	if len(recent.GetRecentEventsForRegion(RegionKR)) != 0 {
		t.Fatal("Expected recent events for region KR to be empty")
	}
	if event, err := recent.GetRecentEventsForRegion(RegionCN)[0].GetEvent(t.Context()); err != nil || event == nil {
		t.Fatalf("Expected to get event for recent event in region CN, got event: %v, error: %v", event, err)
	}
	if len(recent.GetRecentGachasForRegion(RegionCN)) == 0 {
		t.Fatal("Expected recent gachas for region CN to be non-empty")
	}
	if len(recent.GetRecentGachasForRegion(RegionKR)) != 0 {
		t.Fatal("Expected recent gachas for region KR to be empty")
	}
	if gacha, err := recent.GetRecentGachasForRegion(RegionCN)[0].GetGacha(t.Context()); err != nil || gacha == nil {
		t.Fatalf("Expected to get gacha for recent gacha in region CN, got gacha: %v, error: %v", gacha, err)
	}
	if len(recent.GetRecentLoginBonusForRegion(RegionKR)) != 0 {
		t.Fatal("Expected recent login bonuses for region KR to be empty")
	}
	if len(recent.GetRecentSongsForRegion(RegionKR)) != 0 {
		t.Fatal("Expected recent songs for region KR to be empty")
	}
}
