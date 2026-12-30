package api

import "testing"

func TestMiracleTickets(t *testing.T) {
	client := NewApi(nil)
	mtMap, err := client.InitMiracleTicket(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize miracle tickets: %v", err)
	}
	sample, err := mtMap.GetMiracleTicket("10023")
	if err != nil {
		t.Fatalf("Failed to get miracle ticket: %v", err)
	}
	if !sample.IsAvailable(RegionCN) {
		t.Errorf("Expected miracle ticket to be available in CN region")
	}
	if sample.IsAvailable(RegionJP) {
		t.Errorf("Expected miracle ticket to not be available in JP region")
	}
	if !sample.IsExpired(RegionCN) {
		t.Errorf("Expected miracle ticket to be expired in CN region")
	}
}
