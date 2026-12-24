package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"
)

var (
	ErrInvalidMinimumStep                = errors.New("invalid minimum step, must be 0.5 or 1.0")
	ErrInvalidSkillOrderingLeader        = errors.New("invalid skill ordering, leader index must be between 0 and 4")
	ErrInvalidSkillOrderingNoLeader      = errors.New("invalid skill ordering, must have the same first and last index for the leader card")
	ErrInvalidSkillOrderingIndex         = errors.New("invalid skill ordering, indices must be between 0 and 4")
	ErrInvalidSkillOrderingDuplicates    = errors.New("invalid skill ordering, cannot have duplicate indices")
	ErrInvalidJudgementRangeMinMax       = errors.New("invalid judgement range, min must be less than or equal to max")
	ErrInvalidJudgementRangeTooHighOrLow = errors.New("invalid judgement range, min must be less than or equal to 0 and max must be greater than or equal to 0")
	ErrInvalidJudgementRangeStep         = errors.New("invalid judgement range, values must be multiples of 0.5")
	ErrJudgementRangeTooWide             = errors.New("judgement range produces too many search steps")
)

const (
	// Bound search work for user-supplied ranges and the 120 possible skill orders.
	maxJudgementCandidates  = 64
	maxSkillOrderCandidates = 4
	maxCoordinateSweeps     = 4
)

// OptimizerOpts controls skill ordering, Fever, and allowed judgement offsets.
// Ranges are expressed in frames and offset candidates are aligned to zero.
type OptimizerOpts struct {
	SkillOrderOpts struct {
		SkillOrderSpecific bool   // If true, use SkillOrdering; otherwise search orders for LeaderIndex.
		LeaderIndex        int    // Encore card index when searching skill orders.
		SkillOrdering      [6]int // First five entries are a permutation; the last entry repeats the leader index.
	}
	JudgementRange struct {
		Tap              [2]float64 // [min, max] in frames; defaults to [-7.5, 8.5].
		Flick            [2]float64 // [min, max] in frames; defaults to [-8.5, 8.5].
		DirectionalFlick [2]float64 // [min, max] in frames; defaults to [-8.5, 8.5].
		LongStart        [2]float64 // [min, max] in frames; defaults to [-8.5, 8.5].
		LongEnd          [2]float64 // [min, max] in frames; defaults to [-9.5, 9.5].
		LongFlick        [2]float64 // [min, max] in frames; defaults to [-9.5, 9.5].
		SlideStart       [2]float64 // [min, max] in frames; defaults to [-8.5, 12.5].
		SlideTick        [2]float64 // [min, max] in frames; defaults to [0, 12.5].
		SlideEnd         [2]float64 // [min, max] in frames; defaults to [-8.5, 12.5].
		SlideFlick       [2]float64 // [min, max] in frames; defaults to [0, 6.5].
	}
	JudgementRangeSpecific bool    // If true, zero ranges are literal; otherwise zero ranges use defaults.
	MinimumStep            float64 // Offset search increment in frames: 0.5 or 1.0; defaults to 0.5.
	Fever                  bool    // Apply the chart's Fever multiplier while optimizing.
}

func frameOffsetsArray(offsets [songSkillSlots]int64) [songSkillSlots]float64 {
	var result [songSkillSlots]float64
	for i, offset := range offsets {
		result[i] = float64(offset) / 2
	}
	return result
}

// SongOptimizationResult is the best AP result found by the optimizer.
// NoteOffsets follows chronological note order, with slide connections flattened.
type SongOptimizationResult struct {
	MaxAPScore             int64      `json:"max_ap_score"`
	SkillOrdering          [6]int     `json:"skill_ordering"`
	SkillActivationOffsets [6]float64 `json:"skill_activation_offsets"`
	NoteOffsets            []float64  `json:"note_offsets"`
}

func (opt *OptimizerOpts) checkOpts() error {
	if opt == nil {
		return fmt.Errorf("nil optimizer options")
	}
	if opt.MinimumStep == 0 {
		opt.MinimumStep = 0.5
	}
	if opt.MinimumStep != 0.5 && opt.MinimumStep != 1 {
		return ErrInvalidMinimumStep
	}
	if !opt.SkillOrderOpts.SkillOrderSpecific {
		if opt.SkillOrderOpts.LeaderIndex < 0 || opt.SkillOrderOpts.LeaderIndex > 4 {
			return ErrInvalidSkillOrderingLeader
		}
	} else {
		if opt.SkillOrderOpts.SkillOrdering[0] != opt.SkillOrderOpts.SkillOrdering[5] {
			return ErrInvalidSkillOrderingNoLeader
		}
		for _, idx := range opt.SkillOrderOpts.SkillOrdering[:5] {
			if idx < 0 || idx > 4 {
				return ErrInvalidSkillOrderingIndex
			}
		}
		if hasDuplicates(opt.SkillOrderOpts.SkillOrdering[:5]) {
			return ErrInvalidSkillOrderingDuplicates
		}
	}
	ranges := []*[2]float64{
		&opt.JudgementRange.Tap, &opt.JudgementRange.Flick,
		&opt.JudgementRange.DirectionalFlick, &opt.JudgementRange.LongStart,
		&opt.JudgementRange.LongEnd, &opt.JudgementRange.LongFlick,
		&opt.JudgementRange.SlideStart, &opt.JudgementRange.SlideTick,
		&opt.JudgementRange.SlideEnd, &opt.JudgementRange.SlideFlick,
	}
	defaults := [][2]float64{
		{-7.5, 8.5}, {-8.5, 8.5}, {-8.5, 8.5}, {-8.5, 8.5}, {-9.5, 9.5},
		{-9.5, 9.5}, {-8.5, 12.5}, {0, 12.5}, {-8.5, 12.5}, {0, 6.5},
	}
	for i := range ranges {
		if !opt.JudgementRangeSpecific && *ranges[i] == [2]float64{0, 0} {
			*ranges[i] = defaults[i]
		} else if err := checkRange(*ranges[i]); err != nil {
			return err
		}
		if (*ranges[i])[1]-(*ranges[i])[0] > float64(maxJudgementCandidates)*opt.MinimumStep {
			return ErrJudgementRangeTooWide
		}
	}
	return nil
}

func hasDuplicates[T comparable](slice []T) bool {
	seen := make(map[T]struct{}, len(slice))
	for _, item := range slice {
		if _, exists := seen[item]; exists {
			return true
		}
		seen[item] = struct{}{}
	}
	return false
}

func checkRange(rangeArr [2]float64) error {
	if rangeArr[0] > rangeArr[1] {
		return ErrInvalidJudgementRangeMinMax
	}
	if rangeArr[0] > 0 || rangeArr[1] < 0 {
		return ErrInvalidJudgementRangeTooHighOrLow
	}
	for _, val := range rangeArr {
		if math.IsNaN(val) || math.IsInf(val, 0) || math.Mod(val, 0.5) != 0 {
			return ErrInvalidJudgementRangeStep
		}
	}
	return nil
}

// OptimizeSong searches note judgement offsets and skill orders to maximize an
// all-Perfect score. Timing search uses coordinate ascent and an order shortlist,
// so the returned score is exact for its selected offsets but is not guaranteed
// to be the global optimum. TimedChart has no directional-flick or long-note
// subtype metadata; those ranges are reserved for a richer chart representation.
// The Encore member is selected by SkillOrderOpts, not team.Encore. Note offsets
// are optimized independently; hit-order feasibility is not enforced.
func (e *EventSongRank) OptimizeSong(ctx context.Context, region Region, songId string, difficulty Difficulty, opts *OptimizerOpts) (SongOptimizationResult, error) {
	if err := opts.checkOpts(); err != nil {
		return SongOptimizationResult{}, err
	}
	team, err := e.convertToSongScoreTeam(ctx, region)
	if err != nil {
		return SongOptimizationResult{}, err
	}
	song, err := e.api.GetSong(ctx, songId)
	if err != nil {
		return SongOptimizationResult{}, err
	}
	ogchart, err := song.GetChart(ctx, difficulty)
	if err != nil {
		return SongOptimizationResult{}, err
	}
	chart := ogchart.ConvertToTimedChart()
	playLevel := song.GetDifficulties(region)[difficulty.Idx()]
	scorer, err := NewSongScorer(*chart, playLevel, SongScoringOptions{PerfectRate: 1, Fever: opts.Fever})
	if err != nil {
		return SongOptimizationResult{}, err
	}
	notes, skillNotes, feverRanges, err := optimizerNotes(*chart, scorer.modifier, opts)
	if err != nil {
		return SongOptimizationResult{}, err
	}
	if len(skillNotes) != songSkillSlots {
		return SongOptimizationResult{}, fmt.Errorf("optimizer requires six skill notes, got %d", len(skillNotes))
	}
	for _, leader := range optimizerLeaders(opts) {
		checkTeam := team
		checkTeam.Encore = leader
		if err := scorer.validateTeam(checkTeam); err != nil {
			return SongOptimizationResult{}, err
		}
	}
	if !optimizerScoreWithinRange(notes, team) {
		return SongOptimizationResult{}, fmt.Errorf("optimized song score exceeds supported range")
	}
	for i := range notes {
		base := team.BandPower * notes[i].modifier * comboMod(notes[i].combo)
		notes[i].perfectAP[0] = int64(math.Floor(base * 1.1))
		notes[i].perfectAP[1] = int64(math.Floor(base * 2 * 1.1))
	}

	orders := optimizerSkillOrders(opts)
	type candidate struct {
		order [songSkillSlots]int
		score int64
	}
	candidates := make([]candidate, 0, len(orders))
	zeroOffsets := [songSkillSlots]int64{}
	for _, order := range orders {
		score, _, ok := evaluateOptimizerScore(notes, skillNotes, feverRanges, order, zeroOffsets, team, opts.Fever)
		if ok {
			candidates = append(candidates, candidate{order: order, score: score})
		}
	}
	if len(candidates) == 0 {
		return SongOptimizationResult{}, fmt.Errorf("no valid skill ordering and activation timing")
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return slices.Compare(candidates[i].order[:], candidates[j].order[:]) < 0
	})
	if !opts.SkillOrderOpts.SkillOrderSpecific {
		candidates = candidates[:min(len(candidates), maxSkillOrderCandidates)]
	}

	var best SongOptimizationResult
	hasBest := false
	for _, candidate := range candidates {
		skillOffsetCandidates := [songSkillSlots][]int64{}
		for slot, noteIndex := range skillNotes {
			skillOffsetCandidates[slot] = notes[noteIndex].offsets
		}
		seeds := [][songSkillSlots]int64{zeroOffsets}
		early, late := [songSkillSlots]int64{}, [songSkillSlots]int64{}
		for slot := range songSkillSlots {
			early[slot] = skillOffsetCandidates[slot][0]
			late[slot] = skillOffsetCandidates[slot][len(skillOffsetCandidates[slot])-1]
		}
		seeds = append(seeds, early, late)
		for _, seed := range seeds {
			result := optimizeSkillTiming(notes, skillNotes, feverRanges, candidate.order, skillOffsetCandidates, seed, team, opts.Fever)
			if result.NoteOffsets == nil {
				continue
			}
			if !hasBest || result.MaxAPScore > best.MaxAPScore ||
				(result.MaxAPScore == best.MaxAPScore && optimizationResultLess(result, best)) {
				best = result
				hasBest = true
			}
		}
	}
	return best, nil
}

type optimizerNote struct {
	time       int64
	combo      int
	skillSlot  int
	modifier   float64
	offsets    []int64
	minimum    int64
	maximum    int64
	offsetStep int64
	perfectAP  [2]int64
}

type optimizerFeverRange struct {
	start int64
	end   int64
}

func optimizerNotes(chart TimedChart, modifier float64, opts *OptimizerOpts) ([]optimizerNote, []int, []optimizerFeverRange, error) {
	type rawNote struct {
		time  int64
		skill bool
		kind  int
	}
	const (
		optimizerTap = iota
		optimizerFlick
		optimizerSlideStart
		optimizerSlideTick
		optimizerSlideEnd
		optimizerSlideFlick
	)
	var raw []rawNote
	var feverStart, feverEnd int64
	var hasFeverStart, hasFeverEnd bool
	for _, entry := range chart {
		switch entry.Type {
		case "Single":
			kind := optimizerTap
			if entry.Flick {
				kind = optimizerFlick
			}
			raw = append(raw, rawNote{time: entry.Time, skill: entry.Skill, kind: kind})
		case "Slide":
			for i, connection := range entry.Connections {
				kind := optimizerSlideTick
				switch {
				case connection.Flick:
					kind = optimizerSlideFlick
				case i == 0:
					kind = optimizerSlideStart
				case i == len(entry.Connections)-1:
					kind = optimizerSlideEnd
				}
				raw = append(raw, rawNote{time: connection.Time, skill: connection.Skill, kind: kind})
			}
		case "Fever_Start":
			if opts.Fever && hasFeverStart {
				return nil, nil, nil, fmt.Errorf("multiple Fever starts")
			}
			feverStart, hasFeverStart = entry.Time, true
		case "Fever_End":
			if opts.Fever && hasFeverEnd {
				return nil, nil, nil, fmt.Errorf("multiple Fever ends")
			}
			feverEnd, hasFeverEnd = entry.Time, true
		}
	}
	if opts.Fever && (!hasFeverStart || !hasFeverEnd || feverEnd <= feverStart) {
		return nil, nil, nil, fmt.Errorf("fever requires a valid start and end")
	}
	if opts.Fever && (feverStart < 0 || feverEnd > math.MaxInt64/120) {
		return nil, nil, nil, fmt.Errorf("invalid Fever timestamp")
	}
	slices.SortStableFunc(raw, func(a, b rawNote) int { return cmp.Compare(a.time, b.time) })
	ranges := [6][2]float64{
		opts.JudgementRange.Tap,
		opts.JudgementRange.Flick,
		opts.JudgementRange.SlideStart,
		opts.JudgementRange.SlideTick,
		opts.JudgementRange.SlideEnd,
		opts.JudgementRange.SlideFlick,
	}
	notes := make([]optimizerNote, 0, len(raw))
	skillNotes := make([]int, 0, songSkillSlots)
	for index, note := range raw {
		if note.time < 0 || note.time > math.MaxInt64/120 {
			return nil, nil, nil, fmt.Errorf("invalid note time %d", note.time)
		}
		offsets, minimum, maximum, err := optimizerOffsets(ranges[note.kind], opts.MinimumStep)
		if err != nil {
			return nil, nil, nil, err
		}
		optimizerNote := optimizerNote{
			time: note.time * 120, combo: index + 1, skillSlot: -1, modifier: modifier,
			offsets: offsets, minimum: minimum, maximum: maximum, offsetStep: int64(opts.MinimumStep * 2),
		}
		if note.skill {
			optimizerNote.skillSlot = len(skillNotes)
			skillNotes = append(skillNotes, len(notes))
		}
		notes = append(notes, optimizerNote)
	}
	feverRanges := []optimizerFeverRange(nil)
	if opts.Fever {
		feverRanges = []optimizerFeverRange{{start: feverStart * 120, end: feverEnd * 120}}
	}
	return notes, skillNotes, feverRanges, nil
}

func optimizerOffsets(judgementRange [2]float64, minimumStep float64) ([]int64, int64, int64, error) {
	minimum := int64(math.Round(judgementRange[0] * 2))
	maximum := int64(math.Round(judgementRange[1] * 2))
	step := int64(minimumStep * 2)
	first := ceilDiv(minimum, step) * step
	last := floorDiv(maximum, step) * step
	if last < first || (last-first)/step+1 > maxJudgementCandidates {
		return nil, 0, 0, ErrJudgementRangeTooWide
	}
	offsets := make([]int64, 0, (last-first)/step+1)
	for offset := first; offset <= last; offset += step {
		offsets = append(offsets, offset)
	}
	return offsets, first, last, nil
}

func optimizerSkillOrders(opts *OptimizerOpts) [][songSkillSlots]int {
	if opts.SkillOrderOpts.SkillOrderSpecific {
		return [][songSkillSlots]int{opts.SkillOrderOpts.SkillOrdering}
	}
	leader := opts.SkillOrderOpts.LeaderIndex
	var orders [][songSkillSlots]int
	var visit func(int, uint8, [songSkillSlots]int)
	visit = func(slot int, used uint8, order [songSkillSlots]int) {
		if slot == 5 {
			order[5] = leader
			orders = append(orders, order)
			return
		}
		for card := range 5 {
			bit := uint8(1 << card)
			if used&bit != 0 {
				continue
			}
			order[slot] = card
			visit(slot+1, used|bit, order)
		}
	}
	visit(0, 0, [songSkillSlots]int{})
	return orders
}

func optimizerLeaders(opts *OptimizerOpts) []int {
	if opts.SkillOrderOpts.SkillOrderSpecific {
		return []int{opts.SkillOrderOpts.SkillOrdering[5]}
	}
	return []int{opts.SkillOrderOpts.LeaderIndex}
}

func optimizeSkillTiming(
	notes []optimizerNote,
	skillNotes []int,
	feverRanges []optimizerFeverRange,
	order [songSkillSlots]int,
	offsetCandidates [songSkillSlots][]int64,
	offsets [songSkillSlots]int64,
	team SongScoreTeam,
	fever bool,
) SongOptimizationResult {
	var bestScore int64
	var bestOffsets [songSkillSlots]int64
	var bestNoteOffsets []int64
	found := false
	for range maxCoordinateSweeps {
		improved := false
		for slot := range songSkillSlots {
			slotBestScore := int64(-1)
			slotBestOffset := offsets[slot]
			for _, candidate := range offsetCandidates[slot] {
				trial := offsets
				trial[slot] = candidate
				score, noteOffsets, ok := evaluateOptimizerScore(notes, skillNotes, feverRanges, order, trial, team, fever)
				if !ok {
					continue
				}
				if score > slotBestScore || (score == slotBestScore && offsetLess(candidate, slotBestOffset)) {
					slotBestScore, slotBestOffset = score, candidate
					if !found || score > bestScore || (score == bestScore && offsetsLess(trial, bestOffsets)) {
						bestScore, bestOffsets, bestNoteOffsets = score, trial, noteOffsets
						found = true
					}
				}
			}
			if slotBestScore >= 0 && slotBestOffset != offsets[slot] {
				offsets[slot] = slotBestOffset
				improved = true
			}
		}
		if !improved {
			break
		}
	}
	score, noteOffsets, ok := evaluateOptimizerScore(notes, skillNotes, feverRanges, order, offsets, team, fever)
	if ok && (!found || score > bestScore || (score == bestScore && offsetsLess(offsets, bestOffsets))) {
		bestScore, bestOffsets, bestNoteOffsets, found = score, offsets, noteOffsets, true
	}
	if !found {
		return SongOptimizationResult{}
	}
	result := SongOptimizationResult{
		MaxAPScore: bestScore, SkillOrdering: order,
		SkillActivationOffsets: frameOffsetsArray(bestOffsets),
		NoteOffsets:            frameOffsets(bestNoteOffsets),
	}
	return result
}

func evaluateOptimizerScore(
	notes []optimizerNote,
	skillNotes []int,
	feverRanges []optimizerFeverRange,
	order [songSkillSlots]int,
	offsets [songSkillSlots]int64,
	team SongScoreTeam,
	fever bool,
) (int64, []int64, bool) {
	var starts, ends [songSkillSlots]int64
	for slot, noteIndex := range skillNotes {
		starts[slot] = notes[noteIndex].time + offsets[slot]*1000
		if slot > 0 && starts[slot] <= starts[slot-1] {
			return 0, nil, false
		}
		duration := team.Skills[order[slot]].Duration
		ends[slot] = starts[slot] + durationUnits(duration)
		if slot > 0 && ends[slot-1] > starts[slot] {
			ends[slot-1] = starts[slot]
		}
	}
	var total int64
	noteOffsets := make([]int64, len(notes))
	for noteIndex, note := range notes {
		if note.skillSlot >= 0 {
			noteOffsets[noteIndex] = offsets[note.skillSlot]
			score := optimizerHitScore(note, note.time+offsets[note.skillSlot]*1000, order, starts, ends, team, fever, feverRanges)
			total += score
			continue
		}
		bestScore, bestOffset := bestOptimizerNote(note, order, starts, ends, team, fever, feverRanges)
		total += bestScore
		noteOffsets[noteIndex] = bestOffset
	}
	return total, noteOffsets, true
}

func optimizerHitScore(
	note optimizerNote,
	hitTime int64,
	order [songSkillSlots]int,
	starts, ends [songSkillSlots]int64,
	team SongScoreTeam,
	fever bool,
	feverRanges []optimizerFeverRange,
) int64 {
	base := note.perfectAP[0]
	if fever {
		for _, interval := range feverRanges {
			if hitTime >= interval.start && hitTime < interval.end {
				base = note.perfectAP[1]
				break
			}
		}
	}
	active := -1
	for slot := songSkillSlots - 1; slot >= 0; slot-- {
		if hitTime >= starts[slot] && hitTime < ends[slot] {
			active = slot
			break
		}
	}
	if active >= 0 {
		return int64(math.Floor(float64(base) * (1 + team.Skills[order[active]].Bonus)))
	}
	return base
}

func optimizerScoreWithinRange(notes []optimizerNote, team SongScoreTeam) bool {
	maxBonus := 0.0
	for _, skill := range team.Skills {
		maxBonus = max(maxBonus, skill.Bonus)
	}
	var maximum float64
	for _, note := range notes {
		maximum += team.BandPower * note.modifier * comboMod(note.combo) * 2 * 1.1 * (1 + maxBonus)
	}
	return maximum < 1<<62
}

func bestOptimizerNote(
	note optimizerNote,
	order [songSkillSlots]int,
	starts, ends [songSkillSlots]int64,
	team SongScoreTeam,
	fever bool,
	feverRanges []optimizerFeverRange,
) (int64, int64) {
	bestScore, bestOffset := int64(-1), int64(0)
	minTime := note.time + note.minimum*1000
	maxTime := note.time + note.maximum*1000 + 1
	try := func(start, end int64, slot int, isFever bool) {
		start, end = max(start, minTime), min(end, maxTime)
		offset, ok := offsetInTimeRange(note, start, end)
		if !ok {
			return
		}
		base := note.perfectAP[0]
		if isFever {
			base = note.perfectAP[1]
		}
		score := base
		if slot >= 0 {
			score = int64(math.Floor(float64(base) * (1 + team.Skills[order[slot]].Bonus)))
		}
		if score > bestScore || (score == bestScore && offsetLess(offset, bestOffset)) {
			bestScore, bestOffset = score, offset
		}
	}
	trySegments := func(start, end int64, slot int) {
		if !fever {
			try(start, end, slot, false)
			return
		}
		for _, interval := range feverRanges {
			try(max(start, interval.start), min(end, interval.end), slot, true)
		}
		cursor := start
		for _, interval := range feverRanges {
			if interval.end <= cursor || interval.start >= end {
				continue
			}
			try(cursor, min(end, interval.start), slot, false)
			cursor = max(cursor, interval.end)
		}
		try(cursor, end, slot, false)
	}
	trySegments(minTime, maxTime, -1)
	for slot := range songSkillSlots {
		trySegments(starts[slot], ends[slot], slot)
	}
	return bestScore, bestOffset
}

func offsetInTimeRange(note optimizerNote, start, end int64) (int64, bool) {
	if end <= start {
		return 0, false
	}
	first := max(note.minimum, ceilDiv(start-note.time, 1000))
	last := min(note.maximum, floorDiv(end-1-note.time, 1000))
	first = ceilDiv(first, note.offsetStep) * note.offsetStep
	last = floorDiv(last, note.offsetStep) * note.offsetStep
	if first > last {
		return 0, false
	}
	if first <= 0 && last >= 0 {
		return 0, true
	}
	if first > 0 {
		return first, true
	}
	return last, true
}

func durationUnits(duration time.Duration) int64 {
	nanoseconds := int64(duration)
	milliseconds := nanoseconds / int64(time.Millisecond)
	remainder := nanoseconds % int64(time.Millisecond)
	units := milliseconds * 120
	if remainder != 0 {
		units += (remainder*120 + int64(time.Millisecond) - 1) / int64(time.Millisecond)
	}
	return units
}

func ceilDiv(value, divisor int64) int64 {
	return -floorDiv(-value, divisor)
}

func floorDiv(value, divisor int64) int64 {
	quotient, remainder := value/divisor, value%divisor
	if remainder != 0 && value < 0 {
		quotient--
	}
	return quotient
}

func offsetLess(a, b int64) bool {
	if absInt64(a) != absInt64(b) {
		return absInt64(a) < absInt64(b)
	}
	return a < b
}

func offsetsLess(a, b [songSkillSlots]int64) bool {
	for i := range a {
		if a[i] != b[i] {
			return offsetLess(a[i], b[i])
		}
	}
	return false
}

func optimizationResultLess(a, b SongOptimizationResult) bool {
	for i := range a.SkillActivationOffsets {
		if a.SkillActivationOffsets[i] != b.SkillActivationOffsets[i] {
			return math.Abs(a.SkillActivationOffsets[i]) < math.Abs(b.SkillActivationOffsets[i])
		}
	}
	return slices.Compare(a.SkillOrdering[:], b.SkillOrdering[:]) < 0
}

func frameOffsets(offsets []int64) []float64 {
	result := make([]float64, len(offsets))
	for i, offset := range offsets {
		result[i] = float64(offset) / 2
	}
	return result
}

func absInt64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
