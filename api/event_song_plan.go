package api

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	eventTeamSize      = 5
	powerShortlistSize = 50
	scoreShortlistSize = 10
)

type eventLineup struct {
	ids    [eventTeamSize]int
	power  int64
	config int
}

func compareEventLineup(a, b eventLineup) int {
	return cmp.Or(cmp.Compare(b.power, a.power), slices.Compare(a.ids[:], b.ids[:]))
}

// shortlistEventLineups keeps each card set once, with its highest-power item configuration.
func shortlistEventLineups(ctx context.Context, candidates []eventCandidate, configs []areaItemConfig) ([]eventLineup, error) {
	characters := make(map[int]bool)
	for _, card := range candidates {
		characters[card.character] = true
	}
	if len(characters) < eventTeamSize {
		return nil, fmt.Errorf("need %d distinct characters, got %d", eventTeamSize, len(characters))
	}
	type poweredCard struct {
		id, character int
		power         int64
	}
	cards := make([]poweredCard, len(candidates))
	best := make([]eventLineup, 0, powerShortlistSize+1)
	for index, config := range configs {
		for i, card := range candidates {
			cards[i] = poweredCard{card.id, card.character, config.cardPower(card.stats, card.band, card.attribute)}
		}
		slices.SortFunc(cards, func(a, b poweredCard) int {
			return cmp.Or(cmp.Compare(b.power, a.power), cmp.Compare(a.id, b.id))
		})
		var used [eventTeamSize]int
		var visit func(int, int, eventLineup) error
		visit = func(start, size int, lineup eventLineup) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			// For this configuration, greedily filling with the strongest unused
			// characters gives the exact best completion, including the ID tie-break.
			bound, n := lineup, size
			for i := start; n < eventTeamSize && i < len(cards); i++ {
				card := cards[i]
				if !slices.Contains(used[:n], card.character) {
					used[n], bound.ids[n] = card.character, card.id
					bound.power += card.power
					n++
				}
			}
			if n < eventTeamSize {
				return nil
			}
			slices.Sort(bound.ids[:])
			if len(best) == powerShortlistSize && compareEventLineup(bound, best[len(best)-1]) >= 0 {
				return nil
			}
			if size == eventTeamSize {
				if i := slices.IndexFunc(best, func(other eventLineup) bool { return other.ids == bound.ids }); i >= 0 {
					if compareEventLineup(bound, best[i]) >= 0 {
						return nil
					}
					best = slices.Delete(best, i, i+1)
				}
				i, _ := slices.BinarySearchFunc(best, bound, compareEventLineup)
				best = slices.Insert(best, i, bound)
				best = best[:min(len(best), powerShortlistSize)]
				return nil
			}
			for i := start; i <= len(cards)-(eventTeamSize-size); i++ {
				card := cards[i]
				if len(best) == powerShortlistSize && lineup.power+int64(eventTeamSize-size)*card.power < best[len(best)-1].power {
					break
				}
				if slices.Contains(used[:size], card.character) {
					continue
				}
				used[size], lineup.ids[size] = card.character, card.id
				child := lineup
				child.power += card.power
				if err := visit(i+1, size+1, child); err != nil {
					return err
				}
			}
			return nil
		}
		if err := visit(0, 0, eventLineup{config: index}); err != nil {
			return nil, err
		}
	}
	return best, nil
}

type eventSongSkill struct {
	SongScoreSkill
	unmodeled []string
}

func resolveEventSongSkill(skill Skills, level, region int, unified bool) (eventSongSkill, error) {
	if level < 1 || level > len(skill.Duration) || skill.Duration[level-1].Duration <= 0 {
		return eventSongSkill{}, fmt.Errorf("invalid duration for skill level %d", level)
	}
	result := eventSongSkill{SongScoreSkill: SongScoreSkill{Duration: skill.Duration[level-1].Duration}}
	effect := skill.ActivationEffect
	var base, streak float64
	perfectOnly := true
	mark := func(kind SkillEffectType) { result.unmodeled = append(result.unmodeled, kind.String()) }
	for kind, entry := range effect.ActivateEffectTypes {
		switch kind {
		case "judge":
			result.PerfectLock = entry.ActivateCondition != "" && entry.ActivateCondition != JudgementPerfect && entry.ActivateCondition != JudgementNone
			continue
		case "damage", "never_die":
			continue // The full-combo model contains no damage.
		case "score", "score_over_life", "score_under_life", "score_continued_note_judge", "score_only_perfect", "score_under_great_half":
		default:
			mark(kind)
			continue
		}
		// The effect values are regional; only the duration is indexed by skill level.
		if region >= len(entry.ActivateEffectValue) || entry.ActivateEffectValue[region] == nil {
			return eventSongSkill{}, fmt.Errorf("invalid regional value for %s", kind)
		}
		bonus := float64(*entry.ActivateEffectValue[region]) / 100
		switch kind {
		case "score_over_life", "score_under_life":
			mark(kind)
			if (kind == "score_over_life") != (entry.ActivateConditionLife <= 1000) {
				continue
			}
		case "score_continued_note_judge":
			if entry.ActivateCondition == JudgementPerfect {
				streak = bonus
				continue
			}
		case "score_only_perfect", "score_under_great_half":
			// Preserve the Perfect boost; the current scorer cannot penalize Greats.
			mark(kind)
		}
		onlyPerfect := kind == "score_only_perfect" || kind == "score_under_great_half" || entry.ActivateCondition == JudgementPerfect
		if bonus > base {
			base, perfectOnly = bonus, onlyPerfect
		} else if bonus == base {
			perfectOnly = perfectOnly && onlyPerfect
		}
	}
	if unified {
		bonus := float64(effect.UnificationActivateEffectValue) / 100
		if streak > 0 {
			streak = bonus
		} else {
			base = bonus
		}
	}
	result.Bonus, result.PerfectOnly = base, perfectOnly
	if streak > base {
		result.Bonus, result.AfterGreatBonus = streak, &base
	}
	slices.Sort(result.unmodeled)
	return result, nil
}

func (s *SanitizedUserProfile) rankEventSong(ctx context.Context, eventID, songID string, opts EventLiveOpts, candidates []eventCandidate, configs []areaItemConfig, characters *CharactersMap) (*EventPlan, error) {
	coop := opts.LiveType == LiveCoop
	if !coop && opts.LiveType != "" && opts.LiveType != LiveFreelance {
		return nil, fmt.Errorf("unsupported scoring live type %q", opts.LiveType)
	}
	if coop && (opts.LastSkill < 0 || opts.LastSkill > len(opts.Team)) {
		return nil, fmt.Errorf("invalid coop Encore index %d", opts.LastSkill)
	}
	difficulty := opts.Difficulty
	if difficulty == "" {
		difficulty = DifficultyExpert
	}
	difficultyIndex := slices.Index([]Difficulty{DifficultyEasy, DifficultyNormal, DifficultyHard, DifficultyExpert, DifficultySpecial}, difficulty)
	if difficultyIndex < 0 {
		return nil, fmt.Errorf("invalid difficulty %q", difficulty)
	}
	perfectRate := 1.0
	if opts.PerfectRate != nil {
		perfectRate = *opts.PerfectRate
	}
	if !(perfectRate >= 0 && perfectRate <= 1) {
		return nil, fmt.Errorf("invalid Perfect rate %v", perfectRate)
	}
	region := s.Server.Idx()
	if region < 0 || regionHelper(region) != s.Server {
		return nil, fmt.Errorf("invalid score region %q", s.Server)
	}
	lineups, err := shortlistEventLineups(ctx, candidates, configs)
	if err != nil {
		return nil, err
	}
	song, err := s.api.GetSong(ctx, songID)
	if err != nil {
		return nil, fmt.Errorf("song %s: %w", songID, err)
	}
	playLevel := song.Difficulty[strconv.Itoa(difficultyIndex)].PlayLevel
	if playLevel <= 0 {
		return nil, fmt.Errorf("song %s has no %s difficulty", songID, difficulty)
	}
	chart, err := song.GetChart(ctx, difficulty)
	if err != nil {
		return nil, fmt.Errorf("song %s %s chart: %w", songID, difficulty, err)
	}
	timed := chart.ConvertToTimedChart()
	if timed == nil {
		return nil, fmt.Errorf("song %s %s chart has no valid tempo", songID, difficulty)
	}
	scorer, err := NewSongScorer(*timed, playLevel, SongScoringOptions{PerfectRate: perfectRate, Fever: coop})
	if err != nil {
		return nil, fmt.Errorf("song %s %s chart: %w", songID, difficulty, err)
	}
	skills, err := s.api.fetchSkills(ctx)
	if err != nil {
		return nil, err
	}
	cards := make(map[int]eventCandidate, len(candidates))
	for _, card := range candidates {
		cards[card.id] = card
	}
	bandFor := func(id int) (int, error) {
		if characters == nil {
			var err error
			characters, err = s.api.InitCharacters(ctx)
			if err != nil {
				return 0, err
			}
		}
		character, err := characters.GetCharacter(strconv.Itoa(id))
		if err != nil {
			return 0, fmt.Errorf("character %d: %w", id, err)
		}
		return character.BandID, nil
	}
	ranking, err := scoreEventLineups(ctx, s.api, lineups, configs, cards, scorer, opts, region, skills, bandFor)
	if err != nil {
		return nil, err
	}
	winner := ranking[0]
	return &EventPlan{
		EventID: eventID, Region: s.Server, Ranking: ranking, BasePower: winner.BasePower,
		BandPower: winner.BandPower, Team: slices.Clone(winner.Team), AreaItems: slices.Clone(winner.AreaItems),
	}, nil
}

func scoreEventLineups(ctx context.Context, api *Api, lineups []eventLineup, configs []areaItemConfig, cards map[int]eventCandidate, scorer *SongScorer, opts EventLiveOpts, region int, skills SkillsMap, bandFor func(int) (int, error)) ([]EventSongRank, error) {
	coop := opts.LiveType == LiveCoop
	var peers [4]eventSongSkill
	if coop {
		for i, peer := range opts.Team {
			if peer.ResolvedSkill != nil {
				peers[i].SongScoreSkill = *peer.ResolvedSkill
				continue
			}
			skill, ok := skills[peer.Skill]
			if !ok {
				return nil, fmt.Errorf("coop teammate %d: skill %q not found", i+1, peer.Skill)
			}
			resolved, err := resolveEventSongSkill(skill, peer.Level, region, false)
			if err != nil {
				return nil, fmt.Errorf("coop teammate %d: %w", i+1, err)
			}
			if skill.ActivationEffect.UnificationActivateEffectValue != 0 {
				resolved.unmodeled = append(resolved.unmodeled, "unification")
			}
			peers[i] = resolved
		}
	}
	type finalist struct {
		eventLineup
		team     SongScoreTeam
		own      [eventTeamSize]eventSongSkill
		estimate SongScoreEstimate
		exact    SongScore
		center   int
	}
	teamFor := func(f finalist, center int) SongScoreTeam {
		team := f.team
		if coop {
			team.Skills[0], team.Encore = f.own[center].SongScoreSkill, opts.LastSkill
		} else {
			team.Encore = center
		}
		return team
	}
	finalists := make([]finalist, 0, len(lineups))
	for _, lineup := range lineups {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f := finalist{eventLineup: lineup, team: SongScoreTeam{BandPower: float64(lineup.power) / powerScale}}
		for i, id := range lineup.ids {
			card := cards[id]
			skillID := strconv.Itoa(card.skillID)
			skill, ok := skills[skillID]
			if !ok {
				return nil, fmt.Errorf("card %d: skill %s not found", id, skillID)
			}
			e := skill.ActivationEffect
			unified := e.UnificationActivateEffectValue != 0 && (e.UnificationActivateConditionBandId != 0 || e.UnificationActivateConditionType != "")
			for _, id := range lineup.ids {
				if !unified {
					break
				}
				member := cards[id]
				if e.UnificationActivateConditionBandId != 0 {
					if member.band == 0 {
						band, err := bandFor(member.character)
						if err != nil {
							return nil, err
						}
						member.band = band
						cards[id] = member
					}
					unified = member.band == e.UnificationActivateConditionBandId
				}
				if e.UnificationActivateConditionType != "" {
					unified = unified && strings.EqualFold(member.attribute, e.UnificationActivateConditionType.String())
				}
			}
			resolved, err := resolveEventSongSkill(skill, card.skillLevel, region, unified)
			if err != nil {
				return nil, fmt.Errorf("card %d skill %s: %w", id, skillID, err)
			}
			f.own[i] = resolved
			if !coop {
				f.team.Skills[i] = resolved.SongScoreSkill
			}
		}
		if coop {
			for i, peer := range peers {
				f.team.Skills[i+1] = peer.SongScoreSkill
			}
		}
		for center := range lineup.ids {
			score, err := scorer.EstimateScore(teamFor(f, center))
			if err != nil {
				return nil, fmt.Errorf("estimate team %v: %w", lineup.ids, err)
			}
			if center == 0 || cmp.Or(cmp.Compare(score.Average, f.estimate.Average), cmp.Compare(score.MaxAP, f.estimate.MaxAP)) > 0 {
				f.estimate = score
			}
		}
		finalists = append(finalists, f)
	}
	slices.SortFunc(finalists, func(a, b finalist) int {
		return cmp.Or(cmp.Compare(b.estimate.Average, a.estimate.Average), cmp.Compare(b.estimate.MaxAP, a.estimate.MaxAP), compareEventLineup(a.eventLineup, b.eventLineup))
	})
	finalists = finalists[:min(len(finalists), scoreShortlistSize)]
	for i := range finalists {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f := &finalists[i]
		// Rounding may change the best center, so recheck all five for finalists.
		for center := range f.ids {
			score, err := scorer.ExactScore(teamFor(*f, center))
			if err != nil {
				return nil, fmt.Errorf("score team %v: %w", f.ids, err)
			}
			if center == 0 || cmp.Or(cmp.Compare(score.Average, f.exact.Average), cmp.Compare(score.MaxAP, f.exact.MaxAP)) > 0 {
				f.exact, f.center = score, center
			}
		}
	}
	slices.SortFunc(finalists, func(a, b finalist) int {
		return cmp.Or(cmp.Compare(b.exact.Average, a.exact.Average), cmp.Compare(b.exact.MaxAP, a.exact.MaxAP), compareEventLineup(a.eventLineup, b.eventLineup))
	})
	ranking := make([]EventSongRank, 0, len(finalists))
	for _, f := range finalists {
		row := EventSongRank{
			Team: []string{strconv.Itoa(f.ids[f.center])}, AreaItems: configs[f.config].equipped(), BandPower: f.team.BandPower,
			AverageScore: f.exact.Average, MaxAPScore: f.exact.MaxAP,
		}
		for i, id := range f.ids {
			if i != f.center {
				row.Team = append(row.Team, strconv.Itoa(id))
			}
			stats := cards[id].stats
			row.BasePower += stats.Performance + stats.Technique + stats.Visual
			if !coop || i == f.center {
				row.UnmodeledSkillEffects = append(row.UnmodeledSkillEffects, f.own[i].unmodeled...)
			}
			row.SkillLevels = append(row.SkillLevels, cards[id].skillLevel)
			row.api = api
		}
		if coop {
			for _, peer := range peers {
				row.UnmodeledSkillEffects = append(row.UnmodeledSkillEffects, peer.unmodeled...)
			}
		}
		slices.Sort(row.UnmodeledSkillEffects)
		row.UnmodeledSkillEffects = slices.Compact(row.UnmodeledSkillEffects)
		ranking = append(ranking, row)
	}
	return ranking, nil
}
