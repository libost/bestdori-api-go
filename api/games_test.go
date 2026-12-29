package api

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"testing"
	"time"
)

func TestBuildPoolTracksSupportedStatuses(t *testing.T) {
	cards := CardsMap{
		"1": {
			CharacterID:     1,
			ResourceSetName: "res00001",
			ReleasedAt:      []Timestamp{{Time: time.Now()}},
			Stat:            Stat{Training: &Training{}},
		},
	}

	pool := BuildPool(cards, []Region{RegionJP})
	if len(pool) != 2 {
		t.Fatalf("BuildPool returned %d card statuses, want 2", len(pool))
	}
	for _, card := range pool {
		if len(card.supportedStatus) != 1 || card.supportedStatus[0] != CardStatusAfterTraining {
			t.Errorf("supportedStatus = %v, want [%s]", card.supportedStatus, CardStatusAfterTraining)
		}
	}
}

func TestGenerateRoundFixNoImage(t *testing.T) {
	pool := make([]CardItem, 18)
	for i := range pool {
		pool[i] = CardItem{
			CardID:          "card",
			CharacterID:     i % 2,
			Trained:         false,
			supportedStatus: []CardStatus{CardStatusAfterTraining},
		}
	}

	for _, tc := range []struct {
		name        string
		option      MiniGameOptions
		wantTrained bool
	}{
		{name: "disabled", option: MiniGameFixNoImage(false), wantTrained: false},
		{name: "enabled", option: MiniGameFixNoImage(true), wantTrained: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			round := FindMeGenerateRound(NewMulberry32(42), pool, tc.option)
			for i, answer := range round.Answers {
				if answer.Card.Trained != tc.wantTrained {
					t.Errorf("answer %d trained = %t, want %t", i, answer.Card.Trained, tc.wantTrained)
				}
			}
		})
	}
}

func TestFindMe(t *testing.T) {
	type answer map[int]Round
	client := NewApi(nil)
	cards, err := client.InitCards(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize cards: %v", err)
	}
	mulberry := NewMulberry32(1814076164)
	pool := BuildPool(*cards, []Region{RegionJP, RegionEN})
	if pool == nil {
		t.Fatalf("Failed to build pool: %v", err)
	}
	answerO := make(answer)
	for i := range 5 {
		answers := FindMeGenerateRound(mulberry, pool, MiniGameFixNoImage(false))
		answerO[i] = answers
	}
	data, err := json.Marshal(answerO, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatalf("Failed to marshal answer: %v", err)
	}
	if err := os.WriteFile("answer.json", data, 0644); err != nil {
		t.Fatalf("Failed to write answer to file: %v", err)
	}
}

func TestGuessWho(t *testing.T) {
	client := NewApi(nil)
	cards, err := client.InitCards(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize cards: %v", err)
	}
	rng := NewMulberry32(211210755)
	pool := BuildPool(*cards, []Region{RegionJP, RegionEN})
	if pool == nil {
		t.Fatalf("Failed to build pool: %v", err)
	}
	answerO := make(map[int]GuessWhoRound)
	for i := range 5 {
		answers := GuessWhoGenerateRound(rng, pool, MiniGameFixNoImage(false))
		answerO[i] = answers
	}
	data, err := json.Marshal(answerO, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatalf("Failed to marshal answer: %v", err)
	}
	if err := os.WriteFile("answer_guesswho.json", data, 0644); err != nil {
		t.Fatalf("Failed to write answer to file: %v", err)
	}
}
