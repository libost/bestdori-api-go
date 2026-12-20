package api

import (
	"testing"
)

func TestSkills_MaxLevel(t *testing.T) {
	client := NewApi(nil)
	card, err := client.GetCard(t.Context(), "947")
	if err != nil {
		t.Fatalf("GetCard failed: %v", err)
	}
	skill, err := card.GetSkill(t.Context())
	if err != nil {
		t.Fatalf("GetSkill failed: %v", err)
	}
	if got := skill.MaxLevel(); got != 5 {
		t.Errorf("MaxLevel() = %v, want %v", got, 5)
	}
}
