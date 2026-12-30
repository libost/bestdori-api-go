package api

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"slices"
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

	pool := BuildCardPool(cards, []Region{RegionJP})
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
	pool := make([]MiniGameCardItem, 18)
	for i := range pool {
		pool[i] = MiniGameCardItem{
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

func TestBuildSongPoolUsesDifficultyReleaseTimes(t *testing.T) {
	now := time.Now()
	songs := SongsMap{
		"1": {
			PublishedAt: []Timestamp{{Time: now.Add(-time.Hour)}},
			Difficulty: map[string]SongsDifficultyData{
				"0": {PublishedAt: []Timestamp{{Time: now.Add(-time.Hour)}}},
				"1": {PublishedAt: []Timestamp{{Time: now.Add(time.Hour)}}},
				"2": {},
			},
		},
	}

	pool := BuildSongPool(songs, []Region{RegionJP})
	want := []Difficulty{DifficultyEasy, DifficultyHard}
	if len(pool) != len(want) {
		t.Fatalf("BuildSongPool returned %v, want difficulties %v", pool, want)
	}
	for i, item := range pool {
		if item.Difficulty != want[i] {
			t.Errorf("pool[%d].Difficulty = %q, want %q", i, item.Difficulty, want[i])
		}
	}
}

func TestChartMasterGenerateRoundRandomMirror(t *testing.T) {
	pool := []ChartMasterSongItem{{SongId: "12", Difficulty: DifficultyExpert}}
	chart := SongChart{
		{Type: "BPM", Bpm: 120, Beat: 0},
		{Type: "Single", Lane: 1, Beat: 2},
		{Type: "Directional", Lane: 2, Direction: "Left", Beat: 4},
		{Type: "Long", Connections: []SongChartConnection{{Lane: 1, Beat: 6}, {Lane: 2, Beat: 8}}},
	}
	rng := NewMulberry32(42)
	expectedRNG := NewMulberry32(42)
	expectedRNG.next() // Song selection.
	wantMirrored := expectedRNG.next() < 0.5

	round, err := ChartMasterGenerateRound(rng, pool, func(songID string, difficulty Difficulty) (SongChart, error) {
		if songID != "12" || difficulty != DifficultyExpert {
			t.Fatalf("fetchChart called with (%q, %q)", songID, difficulty)
		}
		return chart, nil
	}, ChartMasterOptions{RandomMirror: true})
	if err != nil {
		t.Fatalf("ChartMasterGenerateRound returned error: %v", err)
	}
	if round.SongId != "12" || round.DifficultyID != DifficultyExpert.Idx() || round.Time != 0 {
		t.Errorf("round metadata = (%q, %d, %v), want (%q, %d, 0)", round.SongId, round.DifficultyID, round.Time, "12", DifficultyExpert.Idx())
	}
	wantLane := float64(1)
	wantDirectionalLane := float64(2)
	wantDirection := "Left"
	if wantMirrored {
		wantLane = 5
		wantDirectionalLane = 4
		wantDirection = "Right"
	}
	if round.Chart[1].Lane != wantLane || round.Chart[2].Lane != wantDirectionalLane || round.Chart[2].Direction != wantDirection {
		t.Errorf("mirrored chart note values = (%v, %v, %q), want (%v, %v, %q)", round.Chart[1].Lane, round.Chart[2].Lane, round.Chart[2].Direction, wantLane, wantDirectionalLane, wantDirection)
	}
	if chart[1].Lane != 1 || chart[2].Direction != "Left" || chart[3].Connections[0].Lane != 1 {
		t.Errorf("round generation mutated its source chart: %+v", chart)
	}
}

func TestChartMasterGenerateRoundFiltersDifficulties(t *testing.T) {
	pool := []ChartMasterSongItem{
		{SongId: "easy", Difficulty: DifficultyEasy},
		{SongId: "normal", Difficulty: DifficultyNormal},
	}
	round, err := ChartMasterGenerateRound(
		NewMulberry32(42),
		pool,
		func(songID string, difficulty Difficulty) (SongChart, error) {
			if songID != "normal" || difficulty != DifficultyNormal {
				t.Fatalf("fetchChart called with (%q, %q), want only the enabled Normal difficulty", songID, difficulty)
			}
			return nil, nil
		},
		ChartMasterOptions{DifficultyEnabled: []bool{false, true}},
	)
	if err != nil {
		t.Fatalf("ChartMasterGenerateRound returned error: %v", err)
	}
	if round.SongId != "normal" || round.DifficultyID != DifficultyNormal.Idx() {
		t.Errorf("round = %+v, want the Normal-difficulty song", round)
	}
}

func TestChartMasterGenerateRoundSplicesChart(t *testing.T) {
	chart := SongChart{{Type: "BPM", Bpm: 120, Beat: 0}}
	for beat := 2.0; beat <= 16; beat += 2 {
		chart = append(chart, SongChartSingle{Type: "Single", Lane: 1, Beat: beat})
	}
	round, err := ChartMasterGenerateRound(
		NewMulberry32(42),
		[]ChartMasterSongItem{{SongId: "1", Difficulty: DifficultyNormal}},
		func(string, Difficulty) (SongChart, error) { return chart, nil },
		ChartMasterOptions{Length: ChartMasterLength2Seconds},
	)
	if err != nil {
		t.Fatalf("ChartMasterGenerateRound returned error: %v", err)
	}
	if round.Time < 0 || round.Time > 6 {
		t.Errorf("round.Time = %v, want within [0, 6]", round.Time)
	}
	if len(round.Chart) < 2 || round.Chart[0].Type != "BPM" || round.Chart[0].Bpm != -60 || round.Chart[0].Beat != -round.Time {
		t.Fatalf("spliced chart start = %+v, want synthetic BPM at beat %v", round.Chart, -round.Time)
	}
	if !slices.ContainsFunc(round.Chart, func(item SongChartSingle) bool { return item.Type == "Single" }) {
		t.Fatalf("spliced chart contains no notes: %+v", round.Chart)
	}
}

func TestFindMe(t *testing.T) {
	type answer map[int]FindMeRound
	client := NewApi(nil)
	cards, err := client.InitCards(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize cards: %v", err)
	}
	mulberry := NewMulberry32(1814076164)
	pool := BuildCardPool(*cards, []Region{RegionJP, RegionEN})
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
	pool := BuildCardPool(*cards, []Region{RegionJP, RegionEN})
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

func TestChartMaster(t *testing.T) {
	client := NewApi(nil)
	songs, err := client.InitSongs(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize songs: %v", err)
	}
	rng := NewMulberry32(211210755)
	pool := BuildSongPool(*songs, []Region{RegionJP, RegionEN})
	if pool == nil {
		t.Fatalf("Failed to build song pool: %v", err)
	}
	answerO := make(map[int]ChartMasterRound)
	for i := range 5 {
		answers, err := ChartMasterGenerateRound(rng, pool, func(songID string, difficulty Difficulty) (SongChart, error) {
			song, err := client.GetSong(t.Context(), songID)
			if err != nil {
				return nil, err
			}
			chart, err := song.GetChart(t.Context(), difficulty)
			if err != nil {
				return nil, err
			}
			return chart, nil
		}, ChartMasterOptions{RandomMirror: true, Length: ChartMasterLength30Seconds, DifficultyEnabled: []bool{true, true, true, true, true}})
		if err != nil {
			t.Fatalf("ChartMasterGenerateRound returned error: %v", err)
		}
		answerO[i] = answers
	}
	data, err := json.Marshal(answerO, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatalf("Failed to marshal answer: %v", err)
	}
	if err := os.WriteFile("answer_chartmaster.json", data, 0644); err != nil {
		t.Fatalf("Failed to write answer to file: %v", err)
	}
}
