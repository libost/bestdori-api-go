package api

import (
	"testing"
)

func TestMissions(t *testing.T) {
	client := NewApi(nil)
	missionsMap, err := client.InitMissions(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize missions: %v", err)
	}
	if len(*missionsMap) == 0 {
		t.Fatal("Expected non-empty missions map")
	}
	missions, err := missionsMap.GetMission("1")
	if err != nil {
		t.Fatalf("Failed to get mission with ID '1': %v", err)
	}
	if missions.GetType() != "normal" {
		t.Fatalf("Expected mission type 'normal', got '%s'", missions.Type)
	}
	if !missions.IsAvailable(RegionJP) {
		t.Fatal("Expected mission to be available in RegionJP")
	}
	if missions.GetTitle(RegionJP) == "" {
		t.Fatal("Expected non-empty title for RegionJP")
	}
	if _, err := missions.GetPostList(t.Context(), nil); err != nil {
		t.Fatalf("Expected to get post list for mission, got error: %v", err)
	}
	mission, err := client.GetMission(t.Context(), "1")
	if err != nil {
		t.Fatalf("Failed to get mission with ID '1': %v", err)
	}
	if mission.GetType() != "normal" {
		t.Fatalf("Expected mission type 'normal', got '%s'", mission.Type)
	}
	if !mission.IsAvailable(RegionJP) {
		t.Fatal("Expected mission to be available in RegionJP")
	}
	if mission.GetTitle(RegionJP) == "" {
		t.Fatal("Expected non-empty title for RegionJP")
	}
	if _, err := mission.GetPostList(t.Context(), nil); err != nil {
		t.Fatalf("Expected to get post list for mission, got error: %v", err)
	}
}
