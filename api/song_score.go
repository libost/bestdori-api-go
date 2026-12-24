package api

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"
)

const songSkillSlots = 6

// SongScoringOptions fixes the judgement and Fever settings for one chart.
type SongScoringOptions struct {
	PerfectRate float64 // Mean-score probability in [0, 1]; other hits are Great (full combo).
	Fever       bool    // Enable the chart's Fever interval for Multi Live.
}

// SongScoreSkill describes a skill after resolving its level, life and team conditions.
type SongScoreSkill struct {
	Duration        time.Duration
	Bonus           float64  // 1 means +100% score.
	PerfectOnly     bool     // Great hits do not receive the bonus.
	PerfectLock     bool     // Great hits become Perfect, including for bonus conditions.
	AfterGreatBonus *float64 // If set, use this bonus starting at the first Great in the window.
}

// SongScoreTeam supplies the final band power and the pool of five first-window
// skills. In Multi Live the pool consists of the five players' center skills.
type SongScoreTeam struct {
	BandPower float64
	Skills    [5]SongScoreSkill
	Encore    int // Zero-based index of the fixed sixth skill (the center in solo play).
}

// SongScoreEstimate contains scores without per-note rounding.
type SongScoreEstimate struct {
	Average float64
	MaxAP   float64
}

// SongScore contains the mean after per-note rounding and the highest all-Perfect score.
type SongScore struct {
	Average float64
	MaxAP   int64
}

// SongScorer prepares a full-combo chart for repeated team evaluation.
type SongScorer struct {
	notes       []songScoreNote
	starts      [songSkillSlots + 1]int
	weights     []float64
	streak      []float64
	modifier    float64
	perfectRate float64
}

type songScoreNote struct {
	ms    int64
	skill bool
	fever float64
}

func (e *EventSongRank) convertToSongScoreTeam(ctx context.Context, region Region) (SongScoreTeam, error) {
	var team SongScoreTeam
	team.BandPower = e.BandPower
	cardMap, err := e.api.InitCards(ctx)
	if err != nil {
		return team, err
	}
	for i, id := range e.Team {
		card, exists := cardMap.GetCard(id)
		if exists != nil {
			return team, fmt.Errorf("card not found: %s", id)
		}
		skill, err := card.GetSkill(ctx)
		if err != nil {
			return team, fmt.Errorf("failed to get skill for card %s: %w", id, err)
		}
		unified := (skill.ActivationEffect.UnificationActivateConditionBandId != 0 || skill.ActivationEffect.UnificationActivateConditionType != "") && skill.ActivationEffect.UnificationActivateEffectValue != 0
		eventSongSkill, err := resolveEventSongSkill(*skill, e.SkillLevels[i], region.Idx(), unified)
		if err != nil {
			return team, fmt.Errorf("failed to resolve skill for card %s: %w", id, err)
		}
		team.Skills[i] = eventSongSkill.SongScoreSkill
	}
	return team, nil
}

// NewSongScorer prepares a timed chart with six skill notes. Use the selected
// difficulty's play level (e.g. 26), not its difficulty index. Simultaneous hits
// use chart order for combo, and a new skill replaces the previous one.
func NewSongScorer(chart TimedChart, playLevel int, opts SongScoringOptions) (*SongScorer, error) {
	if playLevel <= 0 || !(opts.PerfectRate >= 0 && opts.PerfectRate <= 1) {
		return nil, fmt.Errorf("invalid play level or Perfect rate")
	}
	var notes []songScoreNote
	var feverStart, feverEnd int64
	var hasStart, hasEnd bool
	for _, entry := range chart {
		switch entry.Type {
		case "Single":
			notes = append(notes, songScoreNote{ms: entry.Time, skill: entry.Skill})
		case "Slide", "Long":
			for _, conn := range entry.Connections {
				notes = append(notes, songScoreNote{ms: conn.Time, skill: conn.Skill})
			}
		case "Fever_Start":
			if opts.Fever && hasStart {
				return nil, fmt.Errorf("multiple Fever starts")
			}
			feverStart, hasStart = entry.Time, true
		case "Fever_End":
			if opts.Fever && hasEnd {
				return nil, fmt.Errorf("multiple Fever ends")
			}
			feverEnd, hasEnd = entry.Time, true
		}
	}
	if opts.Fever && (!hasStart || !hasEnd || feverEnd <= feverStart) {
		return nil, fmt.Errorf("fever requires a valid start and end")
	}
	slices.SortStableFunc(notes, func(a, b songScoreNote) int { return cmp.Compare(a.ms, b.ms) })
	s := &SongScorer{notes: notes, perfectRate: opts.PerfectRate}
	var count int
	for i := range s.notes {
		if !s.notes[i].skill {
			continue
		}
		start := i
		for start > 0 && notes[start-1].ms == notes[i].ms {
			start--
		}
		if count == songSkillSlots || (count > 0 && s.starts[count-1] == start) {
			return nil, fmt.Errorf("chart must have six distinct skill timestamps")
		}
		s.starts[count] = start
		count++
	}
	if count != songSkillSlots {
		return nil, fmt.Errorf("chart must have six distinct skill timestamps, got %d", count)
	}
	s.starts[songSkillSlots] = len(notes)
	s.modifier = songModifier(playLevel, len(notes))
	s.weights = make([]float64, len(notes)+1)
	s.streak = make([]float64, len(notes)+1)
	prob := 0.0 // No streak bonus before the first skill starts.
	next := 0
	for i := range s.notes {
		note := &s.notes[i]
		note.fever = 1
		if opts.Fever && note.ms >= feverStart && note.ms < feverEnd {
			note.fever = 2
		}
		if i == s.starts[next] {
			prob = opts.PerfectRate
			next++
		}
		weight := s.modifier * comboMod(i+1) * note.fever
		s.weights[i+1] = s.weights[i] + weight
		s.streak[i+1] = s.streak[i] + weight*prob
		prob *= opts.PerfectRate
	}
	return s, nil
}

// EstimateScore uses chart prefix sums instead of scoring individual notes.
// Window boundaries are found by binary search, so team evaluation is O(log n)
// for n notes and a fixed number of skill slots.
func (s *SongScorer) EstimateScore(team SongScoreTeam) (SongScoreEstimate, error) {
	if err := s.validateTeam(team); err != nil {
		return SongScoreEstimate{}, err
	}
	p := s.perfectRate
	accuracy := p*1.1 + (1-p)*0.8
	total := s.weights[len(s.notes)]
	var average float64
	var ap [songSkillSlots][5]float64
	for slot := range songSkillSlots {
		start := s.starts[slot]
		for player, skill := range team.Skills {
			if slot == songSkillSlots-1 && player != team.Encore {
				continue
			}
			end := s.skillEnd(slot, skill.Duration)
			weight := s.weights[end] - s.weights[start]
			ap[slot][player] = weight * 1.1 * skill.Bonus
			low, great := skillBonuses(skill)
			var gain float64
			if skill.PerfectLock {
				gain = weight*(1.1-accuracy) + ap[slot][player]
			} else {
				gain = weight*(p*1.1*low+(1-p)*0.8*great) + (s.streak[end]-s.streak[start])*1.1*(skill.Bonus-low)
			}
			average += gain * slotProbability(slot)
		}
	}
	return SongScoreEstimate{
		Average: team.BandPower * (total*accuracy + average),
		MaxAP:   team.BandPower * (total*1.1 + bestSongAssignment(ap, team.Encore)),
	}, nil
}

// ExactScore applies both floors per note before averaging judgement outcomes.
// MaxAP maximizes the all-Perfect score over the 120 first-window orders.
func (s *SongScorer) ExactScore(team SongScoreTeam) (SongScore, error) {
	if err := s.validateTeam(team); err != nil {
		return SongScore{}, err
	}
	type hitScores struct{ perfect, great float64 }
	hits := make([]hitScores, len(s.notes))
	p := s.perfectRate
	var average float64
	var baseAP int64
	for i, note := range s.notes {
		base := team.BandPower * s.modifier * comboMod(i+1) * note.fever
		perfect, great := math.Floor(base*1.1), math.Floor(base*0.8)
		hits[i] = hitScores{perfect, great}
		average += p*perfect + (1-p)*great
		baseAP += int64(perfect)
	}
	var ap [songSkillSlots][5]int64
	for slot := range songSkillSlots {
		start := s.starts[slot]
		for player, skill := range team.Skills {
			if slot == songSkillSlots-1 && player != team.Encore {
				continue
			}
			end := s.skillEnd(slot, skill.Duration)
			low, great := skillBonuses(skill)
			var gain float64
			streak := p
			for _, hit := range hits[start:end] {
				highPerfect := math.Floor(hit.perfect * (1 + skill.Bonus))
				ap[slot][player] += int64(highPerfect - hit.perfect)
				if skill.PerfectLock {
					gain += highPerfect - (p*hit.perfect + (1-p)*hit.great)
				} else {
					lowPerfect := math.Floor(hit.perfect * (1 + low))
					boostedGreat := math.Floor(hit.great * (1 + great))
					gain += p*(lowPerfect-hit.perfect) + (1-p)*(boostedGreat-hit.great) + streak*(highPerfect-lowPerfect)
				}
				streak *= p
			}
			average += gain * slotProbability(slot)
		}
	}
	return SongScore{Average: average, MaxAP: baseAP + bestSongAssignment(ap, team.Encore)}, nil
}

func (s *SongScorer) skillEnd(slot int, duration time.Duration) int {
	start, limit := s.starts[slot], s.starts[slot+1]
	ms := s.notes[start].ms
	// TimedChart has integer timestamps; round up the exclusive end for sub-ms durations.
	length := uint64(duration / time.Millisecond)
	if duration%time.Millisecond != 0 {
		length++
	}
	return start + sort.Search(limit-start, func(i int) bool {
		return uint64(s.notes[start+i].ms)-uint64(ms) >= length
	})
}

func (s *SongScorer) validateTeam(team SongScoreTeam) error {
	if s == nil || len(s.notes) == 0 {
		return fmt.Errorf("uninitialized song scorer")
	}
	if !finiteNonnegative(team.BandPower) || team.Encore < 0 || team.Encore >= len(team.Skills) {
		return fmt.Errorf("invalid band power or Encore index")
	}
	maxBonus := 0.0
	for i, skill := range team.Skills {
		if skill.Duration < 0 || !finiteNonnegative(skill.Bonus) ||
			(skill.AfterGreatBonus != nil && (!finiteNonnegative(*skill.AfterGreatBonus) || *skill.AfterGreatBonus > skill.Bonus)) {
			return fmt.Errorf("invalid skill at index %d", i)
		}
		maxBonus = max(maxBonus, skill.Bonus)
	}
	// Bound even the unrounded total so AP sums cannot overflow int64.
	if team.BandPower*s.weights[len(s.notes)]*1.1*(1+maxBonus) >= 1<<62 {
		return fmt.Errorf("song score exceeds supported range")
	}
	return nil
}

func finiteNonnegative(v float64) bool { return v >= 0 && !math.IsInf(v, 0) }

func skillBonuses(skill SongScoreSkill) (perfect, great float64) {
	perfect = skill.Bonus
	if skill.AfterGreatBonus != nil {
		perfect = *skill.AfterGreatBonus
	}
	if !skill.PerfectOnly {
		great = perfect
	}
	return perfect, great
}

func slotProbability(slot int) float64 {
	if slot == songSkillSlots-1 {
		return 1
	}
	return 1.0 / 5
}

func bestSongAssignment[T float64 | int64](scores [songSkillSlots][5]T, encore int) T {
	var best T
	var visit func(slot int, used uint8, total T)
	visit = func(slot int, used uint8, total T) {
		if slot == songSkillSlots-1 {
			best = max(best, total)
			return
		}
		for player, score := range scores[slot] {
			bit := uint8(1 << player)
			if used&bit == 0 {
				visit(slot+1, used|bit, total+score)
			}
		}
	}
	visit(0, 0, scores[songSkillSlots-1][encore])
	return best
}
