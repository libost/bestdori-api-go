package api

import (
	"errors"
	"testing"
)

func TestOptimizerOptionsValidation(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		var opts OptimizerOpts
		if err := opts.checkOpts(); err != nil {
			t.Fatal(err)
		}
		if opts.MinimumStep != 0.5 || opts.JudgementRange.Tap != [2]float64{-7.5, 8.5} {
			t.Fatalf("defaults not applied: step=%v tap=%v", opts.MinimumStep, opts.JudgementRange.Tap)
		}
	})
	t.Run("literal zero range", func(t *testing.T) {
		var opts OptimizerOpts
		opts.JudgementRangeSpecific = true
		opts.JudgementRange.Tap = [2]float64{0, 0}
		if err := opts.checkOpts(); err != nil {
			t.Fatal(err)
		}
		if opts.JudgementRange.Tap != [2]float64{0, 0} {
			t.Fatalf("literal zero range changed to %v", opts.JudgementRange.Tap)
		}
	})
	t.Run("duplicate ordering", func(t *testing.T) {
		var opts OptimizerOpts
		opts.SkillOrderOpts.SkillOrderSpecific = true
		opts.SkillOrderOpts.SkillOrdering = [6]int{0, 1, 1, 3, 4, 0}
		if err := opts.checkOpts(); !errors.Is(err, ErrInvalidSkillOrderingDuplicates) {
			t.Fatalf("checkOpts error = %v, want duplicate-index error", err)
		}
	})
	t.Run("range too wide", func(t *testing.T) {
		var opts OptimizerOpts
		opts.JudgementRange.Tap = [2]float64{-40, 40}
		if err := opts.checkOpts(); !errors.Is(err, ErrJudgementRangeTooWide) {
			t.Fatalf("checkOpts error = %v, want too-wide error", err)
		}
	})
}

func TestOptimizerSkillWindowEndIsExclusive(t *testing.T) {
	note := optimizerNote{perfectAP: [2]int64{100, 200}}
	team := SongScoreTeam{}
	team.Skills[0].Bonus = 0.5
	var starts, ends [songSkillSlots]int64
	starts[0], ends[0] = 100, 200
	var order [songSkillSlots]int

	if got := optimizerHitScore(note, 199, order, starts, ends, team, false, nil); got != 150 {
		t.Fatalf("score before end = %d, want 150", got)
	}
	if got := optimizerHitScore(note, 200, order, starts, ends, team, false, nil); got != 100 {
		t.Fatalf("score at end = %d, want unskilled score 100", got)
	}
}

func TestOptimizer(t *testing.T) {
	client := NewApi(nil)
	eventSongRank := &EventSongRank{
		api:                   client,
		Team:                  []string{"430", "522", "553", "1154", "1222"},
		AreaItems:             []EquippedAreaItem{{ID: 1, Level: 8}, {ID: 6, Level: 8}, {ID: 11, Level: 8}, {ID: 16, Level: 8}, {ID: 21, Level: 8}, {ID: 26, Level: 8}, {ID: 31, Level: 8}, {ID: 69, Level: 8}, {ID: 60, Level: 8}, {ID: 81, Level: 8}},
		BasePower:             166610,
		BandPower:             321939.91,
		SkillLevels:           []int{5, 5, 5, 5, 5},
		AverageScore:          2276693,
		MaxAPScore:            2279515,
		UnmodeledSkillEffects: []string{"score_over_life", "score_under_life"},
	}
	var opts OptimizerOpts
	opts.SkillOrderOpts.SkillOrderSpecific = true
	opts.SkillOrderOpts.SkillOrdering = [6]int{0, 1, 2, 3, 4, 0}

	result, err := eventSongRank.OptimizeSong(t.Context(), RegionJP, "306", DifficultyExpert, &opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(result)
}
