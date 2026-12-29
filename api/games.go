package api

import (
	"cmp"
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
	FixNoImage bool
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

type CardItem struct {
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
// CardMap should be generated from api.InitCards(ctx).
//
// optionServer should be a list of servers that the player has selected. The function will filter out cards that are not released on any of the selected servers. Do not provide duplicate servers in the optionServer slice, as this will result in an empty pool being returned.
func BuildPool(apiCards CardsMap, optionServer []Region) []CardItem {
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

	var pool []CardItem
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
				pool = append(pool, CardItem{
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
func (c CardItem) fixNoImage() CardItem {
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
		FixNoImage: v,
	}
}

////////////////////////////////////// Find Me! Section /////////////////////////////////////

type FindMeAnswerCard struct {
	Card   CardItem
	Pick   bool    `json:"pick"`   // True if the card is the correct answer
	Random float64 `json:"random"` // Random number used for card flipping. Flip the card if Random < 0.5, otherwise don't flip.
}

type Round struct {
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
func FindMeGenerateRound(rng *Mulberry32, pool []CardItem, options ...MiniGameOptions) Round {
	fixNoImage := slices.ContainsFunc(options, func(option MiniGameOptions) bool {
		return option.FixNoImage
	})

	targetCharID := pool[int(math.Floor(rng.next()*float64(len(pool))))].CharacterID

	var ansCards, nonAnsCards []CardItem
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

	return Round{
		AnswerCharacterID: targetCharID,
		Answers:           answers,
	}
}

/////////////////////////////////////// Guess Who? Section /////////////////////////////////////

type GuessWhoRound struct {
	Card   CardItem   `json:"card"`
	Random [3]float64 `json:"random"` // random numbers used for Zoom X, Zoom Y, and Flip. Flip the card if Random[2] < 0.5, otherwise don't flip.
	Flip   float64    `json:"flip"`   // random number used for card flipping. Flip the card if Flip < 0.5, otherwise don't flip.
}

// GuessWhoGenerateRound generates a round of the "Guess Who?" game based on the provided pool and options.
//
// This is a 1 to 1 reimplementation of the original JS function, with some minor adjustments for Go's type system and random number generation.
//
// Due to some bugs in the original game, we provide an option to fix the "no image" issue, which will switch to the supported art variant if the original selected card does not have an image. This may result in a duplicate card in the round in rare cases. Pass api.MiniGameFixNoImage(true) to enable this fix.
func GuessWhoGenerateRound(rng *Mulberry32, pool []CardItem, options ...MiniGameOptions) GuessWhoRound {
	fixNoImage := slices.ContainsFunc(options, func(option MiniGameOptions) bool {
		return option.FixNoImage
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
