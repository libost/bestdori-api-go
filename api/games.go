package api

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"
)

// Game section contains some entertainment games provided by Bestdori. These are:
// Find Me!: A game where players have to find all cards related to a specific character. Usually provide 9 cards.
// Guess Who?: A game where players have select the correct card associated to the provided card art.
// Chart Master: A game where players have to select the correct song associated to the provided chart.

///////////////////////////////////// Common Section /////////////////////////////////////

type MiniGameOptions struct {
	fixNoImage bool
}

type Mulberry32 struct {
	state uint32
}

// RandomSeed generates a random seed for the Mulberry32 random number generator.
func RandomSeed() int64 {
	return rand.Int64()
}

// NewMulberry32 creates a new Mulberry32 random number generator with the provided seed.
//
// This function is used for generating random numbers in the Bestdori Mini Games. The seed should be consistent across the game session to ensure that the same random numbers are generated for all players.
func NewMulberry32(seed int64) *Mulberry32 {
	return &Mulberry32{state: uint32(seed)}
}

func (m *Mulberry32) next() float64 {
	m.state += 1831565813
	e := m.state
	e = (e ^ (e >> 15)) * (1 | e)
	e ^= e + (e^(e>>7))*(61|e)
	return float64(e^(e>>14)) / 4294967296.0
}

// shuffle implements the Sattolo's algorithm to shuffle a slice in place.
func shuffle[T any](rng *Mulberry32, s []T) []T {
	for e := len(s) - 1; e > 0; e-- {
		a := int(math.Floor(rng.next() * float64(e)))
		s[e], s[a] = s[a], s[e]
	}
	return s
}

type MiniGameCardItem struct {
	CardID          string       `json:"cardId"`
	Rarity          int          `json:"rarity"`
	ResourceSetName string       `json:"resourceSetName"`
	CharacterID     int          `json:"characterId"`
	Trained         bool         `json:"trained"`
	supportedStatus []CardStatus // Supported art variants from the source card metadata.
}

// BuildPool builds an ordered card pool based on the provided API cards and server options.
//
// This is used for the "Find Me!" and "Guess Who?" games to generate a pool of cards that players can select from.
//
// CardMap should be generated from [ InitCards ].
//
// optionServer should be a list of servers that the player has selected. The function will filter out cards that are not released on any of the selected servers. Do not provide duplicate servers in the optionServer slice, as this will result in an empty pool being returned.
func BuildCardPool(apiCards CardsMap, optionServer []Region) []MiniGameCardItem {
	if hasDuplicates(optionServer) {
		return nil
	}
	keys := make([]string, 0, len(apiCards))
	for k := range apiCards {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(i, j string) int {
		idI, errI := strconv.Atoi(i)
		idJ, errJ := strconv.Atoi(j)
		if errI != nil || errJ != nil {
			return cmp.Compare(i, j)
		}
		return cmp.Compare(idI, idJ)
	})

	var pool []MiniGameCardItem
	now := time.Now()
	for _, k := range keys {
		card := apiCards[k]
		released := slices.ContainsFunc(optionServer, func(r Region) bool {
			releaseTime := card.GetReleaseTime(r)
			return !releaseTime.IsZero() && !releaseTime.After(now)
		})
		if !released {
			continue
		}
		supported := card.supportedCardStatuses()
		supportedStatus := card.SupportedCardStatuses()
		for _, cardStatus := range []CardStatus{CardStatusNormal, CardStatusAfterTraining} {
			if slices.Contains(supported, cardStatus) {
				pool = append(pool, MiniGameCardItem{
					CardID:          k,
					Rarity:          card.Rarity,
					ResourceSetName: card.ResourceSetName,
					CharacterID:     card.CharacterID,
					Trained:         cardStatus == CardStatusAfterTraining,
					supportedStatus: supportedStatus,
				})
			}
		}
	}
	return pool
}

// fixNoImage switches a card to its supported art status when pool metadata is available.
func (c MiniGameCardItem) fixNoImage() MiniGameCardItem {
	if len(c.supportedStatus) == 0 {
		return c
	}

	status := CardStatusNormal
	if c.Trained {
		status = CardStatusAfterTraining
	}
	if slices.Contains(c.supportedStatus, status) {
		return c
	}

	c.Trained = !c.Trained
	return c
}

// MiniGameFixNoImage is a fix for Bestdori Mini Games where some cards may not have images available.
//
// When enabled, it will switch to the supported art variant if the original selected card does not have an image.
//
// In extreme rare cases, this may result in a duplicate card in the round. If you want a more "vanilla" experience, please omit this option.
//
// This option is only applicable to the "Find Me!" and "Guess Who?" games, and will be ignored for other games.
func MiniGameFixNoImage(v bool) MiniGameOptions {
	return MiniGameOptions{
		fixNoImage: v,
	}
}

////////////////////////////////////// Find Me! Section /////////////////////////////////////

type FindMeAnswerCard struct {
	Card   MiniGameCardItem
	Pick   bool    `json:"pick"`   // True if the card is the correct answer
	Random float64 `json:"random"` // Random number used for card flipping. Flip the card if Random < 0.5, otherwise don't flip.
}

type FindMeRound struct {
	AnswerCharacterID int `json:"answerCharacterId"` // The character ID that players need to find in this round
	Answers           []FindMeAnswerCard
}

// FindMeGenerateRound generates a round of the "Find Me!" game based on the provided pool and options.
//
// This is a 1 to 1 reimplementation of the original JS function, with some minor adjustments for Go's type system and random number generation.
//
// When playing the game, this function should be called with the same Mulberry32 instance to ensure consistent random number generation across the game session for 5 times.
//
// Due to some bugs in the original game, we provide an option to fix the "no image" issue, which will switch to the supported art variant if the original selected card does not have an image. This may result in a duplicate card in the round in rare cases. Pass api.MiniGameFixNoImage(true) to enable this fix.
func FindMeGenerateRound(rng *Mulberry32, pool []MiniGameCardItem, options ...MiniGameOptions) FindMeRound {
	fixNoImage := slices.ContainsFunc(options, func(option MiniGameOptions) bool {
		return option.fixNoImage
	})

	targetCharID := pool[int(math.Floor(rng.next()*float64(len(pool))))].CharacterID

	var ansCards, nonAnsCards []MiniGameCardItem
	for _, c := range pool {
		if c.CharacterID == targetCharID {
			ansCards = append(ansCards, c)
		} else {
			nonAnsCards = append(nonAnsCards, c)
		}
	}

	maxAns := min(len(ansCards), 9)
	r := rng.next()
	e := int(math.Floor(r*r*float64(maxAns))) + 1

	shuffle(rng, ansCards)
	shuffle(rng, nonAnsCards)

	answers := make([]FindMeAnswerCard, 9)
	for i := range 9 {
		if i < e {
			card := ansCards[i]
			if fixNoImage {
				card = card.fixNoImage()
			}
			answers[i] = FindMeAnswerCard{
				Card:   card,
				Pick:   true,
				Random: rng.next(),
			}
		} else {
			card := nonAnsCards[i-e]
			if fixNoImage {
				card = card.fixNoImage()
			}
			answers[i] = FindMeAnswerCard{
				Card:   card,
				Pick:   false,
				Random: rng.next(),
			}
		}
	}

	shuffle(rng, answers)

	return FindMeRound{
		AnswerCharacterID: targetCharID,
		Answers:           answers,
	}
}

/////////////////////////////////////// Guess Who? Section /////////////////////////////////////

type GuessWhoRound struct {
	Card   MiniGameCardItem `json:"card"`
	Random [3]float64       `json:"random"` // random numbers used for Zoom X, Zoom Y, and Flip. Flip the card if Random[2] < 0.5, otherwise don't flip.
	Flip   float64          `json:"flip"`   // random number used for card flipping. Flip the card if Flip < 0.5, otherwise don't flip.
}

// GuessWhoGenerateRound generates a round of the "Guess Who?" game based on the provided pool and options.
//
// This is a 1 to 1 reimplementation of the original JS function, with some minor adjustments for Go's type system and random number generation.
//
// Due to some bugs in the original game, we provide an option to fix the "no image" issue, which will switch to the supported art variant if the original selected card does not have an image. This may result in a duplicate card in the round in rare cases. Pass api.MiniGameFixNoImage(true) to enable this fix.
func GuessWhoGenerateRound(rng *Mulberry32, pool []MiniGameCardItem, options ...MiniGameOptions) GuessWhoRound {
	fixNoImage := slices.ContainsFunc(options, func(option MiniGameOptions) bool {
		return option.fixNoImage
	})

	idx := int(math.Floor(rng.next() * float64(len(pool))))
	r := [3]float64{rng.next(), rng.next(), rng.next()}
	card := pool[idx]
	if fixNoImage {
		card = card.fixNoImage()
	}

	if card.Rarity <= 2 {
		for i := range r {
			r[i] = r[i]/2.0 + 0.25
		}
	}
	return GuessWhoRound{
		Card:   card,
		Random: r,
		Flip:   r[2],
	}
}

/////////////////////////////////////// Chart Master Section /////////////////////////////////////

type ChartMasterSongItem struct {
	SongId     string     `json:"songId"`
	Difficulty Difficulty `json:"difficulty"`
}

// BuildSongPool returns released song and difficulty combinations for selected servers.
//
// Experimental: This function can not reproduce the original behavior.
func BuildSongPool(apiSongs SongsMap, optionServer []Region) []ChartMasterSongItem {
	songIds := make([]string, 0, len(apiSongs))
	for songId := range apiSongs {
		songIds = append(songIds, songId)
	}
	slices.SortFunc(songIds, func(i, j string) int {
		idI, errI := strconv.Atoi(i)
		idJ, errJ := strconv.Atoi(j)
		if errI != nil || errJ != nil {
			return cmp.Compare(i, j)
		}
		return cmp.Compare(idI, idJ)
	})

	var pool []ChartMasterSongItem
	now := time.Now()
	for _, songId := range songIds {
		song := apiSongs[songId]
		difficulties := make([]Difficulty, 0, len(song.Difficulty))
		for diff, data := range song.Difficulty {
			difficulty := difficultyHelper(diff)
			if difficulty == "" {
				continue
			}
			publishedAt := data.PublishedAt
			if publishedAt == nil {
				publishedAt = song.PublishedAt
			}
			if slices.ContainsFunc(optionServer, func(r Region) bool {
				idx := r.Idx()
				return idx >= 0 && idx < len(publishedAt) &&
					!publishedAt[idx].IsZero() && !publishedAt[idx].After(now)
			}) {
				difficulties = append(difficulties, difficulty)
			}
		}
		slices.SortFunc(difficulties, func(i, j Difficulty) int {
			return cmp.Compare(i, j)
		})
		for _, diff := range difficulties {
			pool = append(pool, ChartMasterSongItem{
				SongId:     songId,
				Difficulty: diff,
			})
		}
	}
	return pool
}

// ChartMasterLength selects the chart segment duration for a Chart Master round.
type ChartMasterLength int

const (
	ChartMasterLengthFull ChartMasterLength = iota
	ChartMasterLength2Seconds
	ChartMasterLength10Seconds
	ChartMasterLength30Seconds
)

// ChartMasterOptions controls eligible difficulties, chart slicing, and random mirroring.
type ChartMasterOptions struct {
	DifficultyEnabled []bool
	Length            ChartMasterLength
	RandomMirror      bool
}

// ChartMasterRound contains the selected song and the chart data shown for the round.
type ChartMasterRound struct {
	SongId       string    `json:"songId"`
	DifficultyID int       `json:"difficultyId"`
	Time         float64   `json:"time"`
	Chart        SongChart `json:"chart"`
}

// ChartMasterChartFetcher retrieves one chart selected from the Chart Master song pool.
type ChartMasterChartFetcher func(songID string, difficulty Difficulty) (SongChart, error)

type chartMasterTiming struct {
	beat        float64
	time        float64
	timePerBeat float64
}

// ChartMasterGenerateRound reproduces Chart Master song selection, chart slicing, and mirroring.
//
// Experimental: This function can not reproduce the original behavior.
func ChartMasterGenerateRound(rng *Mulberry32, pool []ChartMasterSongItem, fetchChart ChartMasterChartFetcher, options ChartMasterOptions) (ChartMasterRound, error) {
	if rng == nil {
		return ChartMasterRound{}, fmt.Errorf("Chart Master random generator is nil")
	}
	if len(pool) == 0 {
		return ChartMasterRound{}, fmt.Errorf("Chart Master song pool is empty")
	}
	if fetchChart == nil {
		return ChartMasterRound{}, fmt.Errorf("Chart Master chart fetcher is nil")
	}
	if options.Length < ChartMasterLengthFull || options.Length > ChartMasterLength30Seconds {
		return ChartMasterRound{}, fmt.Errorf("invalid Chart Master length: %d", options.Length)
	}

	eligible := make([]ChartMasterSongItem, 0, len(pool))
	for _, item := range pool {
		difficultyIndex := item.Difficulty.Idx()
		if difficultyIndex < 0 {
			continue
		}
		if options.DifficultyEnabled != nil &&
			(difficultyIndex >= len(options.DifficultyEnabled) || !options.DifficultyEnabled[difficultyIndex]) {
			continue
		}
		eligible = append(eligible, item)
	}
	if len(eligible) == 0 {
		return ChartMasterRound{}, fmt.Errorf("Chart Master song pool has no enabled difficulties")
	}
	song := eligible[int(math.Floor(rng.next()*float64(len(eligible))))]
	chart, err := fetchChart(song.SongId, song.Difficulty)
	if err != nil {
		return ChartMasterRound{}, fmt.Errorf("fetch chart for song %s (%s): %w", song.SongId, song.Difficulty, err)
	}

	roundChart := chart
	startTime := float64(0)
	if options.Length != ChartMasterLengthFull {
		duration := [...]float64{0, 2, 10, 30}[options.Length]
		roundChart, startTime, err = chartMasterSplice(rng, chart, duration)
		if err != nil {
			return ChartMasterRound{}, err
		}
	}
	if options.RandomMirror && rng.next() < 0.5 {
		roundChart = chartMasterMirror(roundChart)
	}

	return ChartMasterRound{
		SongId:       song.SongId,
		DifficultyID: song.Difficulty.Idx(),
		Time:         startTime,
		Chart:        roundChart,
	}, nil
}

func chartMasterSplice(rng *Mulberry32, chart SongChart, duration float64) (SongChart, float64, error) {
	timings := chartMasterTimings(chart)
	beatToTime := func(beat float64) float64 {
		for i := len(timings) - 1; i >= 0; i-- {
			if beat >= timings[i].beat {
				return timings[i].time + (beat-timings[i].beat)*timings[i].timePerBeat
			}
		}
		return 0
	}

	maxTime := float64(0)
	for _, item := range chart {
		switch item.Type {
		case "Single", "Directional", "BPM":
			maxTime = math.Max(maxTime, beatToTime(item.Beat))
		case "Slide", "Long":
			for _, connection := range item.Connections {
				maxTime = math.Max(maxTime, beatToTime(connection.Beat))
			}
		}
	}
	if maxTime < duration {
		return nil, 0, fmt.Errorf("chart duration %.2f seconds is shorter than requested %.2f-second segment", maxTime, duration)
	}

	maxStartTime := maxTime - duration
	for {
		startTime := rng.next() * maxStartTime
		endTime := startTime + duration
		spliced := make(SongChart, 1, len(chart)+1)
		spliced[0] = SongChartSingle{Type: "BPM", Bpm: -60, Beat: -startTime}
		for _, item := range chart {
			include := false
			switch item.Type {
			case "Single", "Directional":
				timeAtBeat := beatToTime(item.Beat)
				include = timeAtBeat >= startTime && timeAtBeat <= endTime
			case "BPM":
				include = beatToTime(item.Beat) <= endTime
			case "Slide", "Long":
				include = slices.ContainsFunc(item.Connections, func(connection SongChartConnection) bool {
					timeAtBeat := beatToTime(connection.Beat)
					return timeAtBeat >= startTime && timeAtBeat <= endTime
				})
			}
			if include {
				spliced = append(spliced, item)
			}
		}
		if slices.ContainsFunc(spliced, func(item SongChartSingle) bool { return item.Type != "BPM" }) {
			return spliced, startTime, nil
		}
	}
}

func chartMasterTimings(chart SongChart) []chartMasterTiming {
	bpms := make([]SongChartSingle, 0)
	for _, item := range chart {
		if item.Type == "BPM" {
			bpms = append(bpms, item)
		}
	}
	slices.SortStableFunc(bpms, func(a, b SongChartSingle) int {
		return cmp.Compare(a.Beat, b.Beat)
	})

	timings := make([]chartMasterTiming, 0, len(bpms))
	currentBeat, elapsed, secondsPerBeat := float64(0), float64(0), float64(0)
	for _, bpm := range bpms {
		elapsed += (bpm.Beat - currentBeat) * secondsPerBeat
		currentBeat = bpm.Beat
		secondsPerBeat = 60 / float64(bpm.Bpm)
		timings = append(timings, chartMasterTiming{
			beat:        currentBeat,
			time:        elapsed,
			timePerBeat: secondsPerBeat,
		})
	}
	return timings
}

func chartMasterMirror(chart SongChart) SongChart {
	mirrored := make(SongChart, len(chart))
	for i, item := range chart {
		switch item.Type {
		case "Single":
			item.Lane = 6 - item.Lane
		case "Directional":
			item.Lane = 6 - item.Lane
			switch item.Direction {
			case "Left":
				item.Direction = "Right"
			case "Right":
				item.Direction = "Left"
			}
		case "Slide", "Long":
			item.Connections = slices.Clone(item.Connections)
			for j := range item.Connections {
				item.Connections[j].Lane = 6 - item.Connections[j].Lane
			}
		}
		mirrored[i] = item
	}
	return mirrored
}
