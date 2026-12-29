package api

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	ErrCardNotFound      = errors.New("card not found")      // ErrCardNotFound is returned when a card with the specified ID does not exist in the CardsMap.
	ErrNotValidCardId    = errors.New("not a valid card id") // ErrNotValidCardId is returned when the provided card ID is not a valid integer string.
	ErrThumbnailNotFound = errors.New("thumbnail not found") // ErrThumbnailNotFound is returned when the thumbnail for the specified card is not found.
)

type Cards struct {
	api             *Api
	id              string
	etag            string
	CharacterID     int           `json:"characterId"`     // CharacterID is the ID of the character associated with the card.
	Rarity          int           `json:"rarity"`          // Rarity is the rarity level of the card, typically ranging from 1 to 5.
	Attribute       AttributeType `json:"attribute"`       // Attribute is the attribute type of the card, such as "powerful", "cool", or "happy".
	LevelLimit      int           `json:"levelLimit"`      // LevelLimit is the maximum level that the card can reach.
	ResourceSetName string        `json:"resourceSetName"` // ResourceSetName is the name of the resource set associated with the card, used for fetching card art and other resources.
	Prefix          []string      `json:"prefix"`          // Prefix is a slice of strings representing the card's name or title in different regions. The index corresponds to the region index.
	ReleasedAt      []Timestamp   `json:"releasedAt"`      // ReleasedAt is a slice of Timestamps representing the release times of the card in different regions. The index corresponds to the region index.
	SkillID         int           `json:"skillId"`         // SkillID is the ID of the skill associated with the card.
	Type            CardType      `json:"type"`            // Type is the type of the card, such as "normal", "event", or "limited".
	Stat            Stat          `json:"stat"`            // Stat is a struct containing the card's performance, technique, and visual stats at different levels, episodes, and training stages.
}

type CardsMap map[string]Cards

type Card struct {
	api             *Api
	id              string
	CharacterID     int           `json:"characterId"`     // CharacterID is the ID of the character associated with the card.
	Rarity          int           `json:"rarity"`          // Rarity is the rarity level of the card, typically ranging from 1 to 5.
	Attribute       AttributeType `json:"attribute"`       // Attribute is the attribute type of the card, such as "powerful", "cool", or "happy".
	LevelLimit      int           `json:"levelLimit"`      // LevelLimit is the maximum level that the card can reach.
	ResourceSetName string        `json:"resourceSetName"` // ResourceSetName is the name of the resource set associated with the card, used for fetching card art and other resources.
	SdResourceName  string        `json:"sdResourceName"`  // SdResourceName is the name of the SD (Super Deformed) resource associated with the card, used for fetching SD character art and other resources.
	Episodes        struct {
		Entries []struct {
			EpisodeId         int    `json:"episodeId"`         // EpisodeId is the ID of the episode associated with the card.
			EpisodeType       string `json:"episodeType"`       // EpisodeType is the type of the episode, such as "story", "event", or "special".
			SituationId       int    `json:"situationId"`       // SituationId is the ID of the situation associated with the card, used for fetching situation-specific data and resources.
			ScenarioId        string `json:"scenarioId"`        // ScenarioId is the ID of the scenario associated with the card, used for fetching scenario-specific data and resources.
			AppendPerformance int    `json:"appendPerformance"` // AppendPerformance is the performance stat bonus after finishing the episode associated with the card.
			AppendTechnique   int    `json:"appendTechnique"`   // AppendTechnique is the technique stat bonus after finishing the episode associated with the card.
			AppendVisual      int    `json:"appendVisual"`      // AppendVisual is the visual stat bonus after finishing the episode associated with the card.
			ReleaseLevel      int    `json:"releaseLevel"`      // ReleaseLevel is the level at which the episode associated with the card is unlocked.
			Costs             struct {
				ResourceId   int    `json:"resourceId"`
				ResourceType string `json:"resourceType"`
				Quantity     int    `json:"quantity"`
				LbBonus      int    `json:"lbBonus"`
			} `json:"costs"`
			Rewards struct {
				ResourceId   *int   `json:"resourceId,omitempty"`
				ResourceType string `json:"resourceType"`
				Quantity     int    `json:"quantity"`
				LbBonus      int    `json:"lbBonus"`
			} `json:"rewards"`
			Title       []*string `json:"title"`
			CharacterId int       `json:"characterId"`
		} `json:"entries"`
	} `json:"episodes"`
	CostumeID  int         `json:"costumeId"`
	GachaText  []string    `json:"gachaText"`
	Prefix     []string    `json:"prefix"`
	ReleasedAt []Timestamp `json:"releasedAt"`
	SkillName  []string    `json:"skillName"`
	SkillID    int         `json:"skillId"`
	Source     []struct {
		Gacha map[string]struct {
			Probability float64 `json:"probability"`
		} `json:"gacha"`
	} `json:"source"`
	Type  CardType `json:"type"`
	Stats Stat     `json:"stat"`
}

type Attribute struct {
	Performance int `json:"performance"`
	Technique   int `json:"technique"`
	Visual      int `json:"visual"`
}

type Training struct {
	LevelLimit int `json:"levelLimit"`
	Attribute
}

type Stat struct {
	Levels   map[int]Attribute `json:"-"`
	Episodes []Attribute       `json:"episodes"`
	Training *Training         `json:"training,omitempty"`
}

func (s *Stat) UnmarshalJSON(data []byte) error {
	type Alias Stat
	if err := json.Unmarshal(data, (*Alias)(s)); err != nil {
		return err
	}

	var rawMap map[string]jsontext.Value
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return err
	}

	s.Levels = make(map[int]Attribute)
	for k, v := range rawMap {
		if k == "episodes" || k == "training" {
			continue
		}
		if lvl, err := strconv.Atoi(k); err == nil {
			var attr Attribute
			if err := json.Unmarshal(v, &attr); err != nil {
				return fmt.Errorf("parse level %s failed: %w", k, err)
			}
			s.Levels[lvl] = attr
		}
	}

	return nil
}

func (s Stat) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(s.Levels)+2)
	for lvl, attr := range s.Levels {
		out[strconv.Itoa(lvl)] = attr
	}
	if s.Episodes != nil {
		out["episodes"] = s.Episodes
	}
	if s.Training != nil {
		out["training"] = s.Training
	}
	return json.Marshal(out)
}

type AttributeType string

const (
	AttributeTypePowerful AttributeType = "powerful"
	AttributeTypeCool     AttributeType = "cool"
	AttributeTypeHappy    AttributeType = "happy"
	AttributeTypePure     AttributeType = "pure"
)

func (a AttributeType) String() string {
	return string(a)
}

func (a AttributeType) Idx() int {
	return indexHelper(a.String())
}

func (a *AttributeType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	s = strings.ToLower(s)
	switch s {
	case "powerful", "cool", "happy", "pure":
		*a = AttributeType(s)
	default:
		return fmt.Errorf("invalid AttributeType value: %s", s)
	}
	return nil
}

func (a AttributeType) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

type CardType string

const (
	CardTypePermanent CardType = "permanent"
	CardTypeLimited   CardType = "limited"
	CardTypeDreamFes  CardType = "dreamfes"
	CardTypeKiraFes   CardType = "kirafes"
	CardTypeBirthday  CardType = "birthday"
	CardTypeEvent     CardType = "event"
	CardTypeCampaign  CardType = "campaign"
	CardTypeInitial   CardType = "initial"
	CardTypeSpecial   CardType = "special" // Also known as "cardspecial" in the web interface.
	CardTypeOthers    CardType = "others"
)

func (c CardType) String() string {
	return string(c)
}

func (c *CardType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	s = strings.ToLower(s)
	switch s {
	case "permanent", "limited", "dreamfes", "kirafes", "birthday", "event", "campaign", "initial", "others", "special":
		*c = CardType(s)
	default:
		return fmt.Errorf("invalid CardType value: %s", s)
	}
	return nil
}

func (c CardType) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.String())
}

// InitCards returns a pointer to a CardsMap containing all cards from the API. It initializes the api field for each card in the map.
func (a *Api) InitCards(ctx context.Context) (*CardsMap, error) {
	resp, err := a.do(ctx, http.MethodGet, cardsURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var cardsMap CardsMap
	if err = json.UnmarshalRead(resp.Body, &cardsMap); err != nil {
		return nil, err
	}
	for cardID, card := range cardsMap {
		card.api = a
		card.id = cardID
		card.etag = resp.Header.Get("ETag")
		cardsMap[cardID] = card
	}
	return &cardsMap, nil
}

// UpdateCards updates the CardsMap with the latest data from the API.
//
// It uses the ETag header to check if the data has changed since the last update. If the data has not changed, it does nothing. If the data has changed, it updates the CardsMap with the new data and initializes the api field for each card in the map.
func (c *CardsMap) UpdateCards(ctx context.Context) error {
	var etag string
	var api *Api
	for _, card := range *c {
		etag = card.etag
		if etag == "" {
			continue
		}
		api = card.api
		if api == nil {
			continue
		}
		break
	}
	resp, err := api.do(ctx, http.MethodGet, cardsURL, etag, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil
	}
	var cardsMap CardsMap
	if err = json.UnmarshalRead(resp.Body, &cardsMap); err != nil {
		return err
	}
	for cardID, card := range cardsMap {
		card.api = api
		card.id = cardID
		card.etag = resp.Header.Get("ETag")
		cardsMap[cardID] = card
	}
	maps.Copy((*c), cardsMap)
	return nil
}

// GetCard returns a pointer to a Card struct for the given cardId. It returns an error if the cardId is not valid or if the card is not found in the CardsMap.
//
// Be aware that the struct returned by this function is a summary of the card data and does not contain all the information available in the API.
//
// For a more detailed representation of the card, use the GetCard function of the Api struct, which fetches the full card data from the API.
func (c *CardsMap) GetCard(cardId string) (*Cards, error) {
	if card, ok := (*c)[cardId]; ok {
		return &card, nil
	}
	return nil, ErrCardNotFound
}

type CardTitleMap struct {
	Id     string
	Titles []string
}

// GetCardTitleMap returns a slice of CardTitleMap, each containing the card ID and its corresponding titles (prefixes) for all cards in the CardsMap.
func (c *CardsMap) GetCardTitleMap() []CardTitleMap {
	titles := make([]CardTitleMap, 0, len(*c))
	for id, card := range *c {
		titles = append(titles, CardTitleMap{
			Id:     id,
			Titles: card.Prefix,
		})
	}
	return titles
}

// IsAvailable checks if the card is available in the given region. It returns true if the card has a non-zero release time for the specified region, indicating that it is available.
//
// It is recommended to use this method before calling GetCardName, GetSkillName, or GetArtsURL to ensure that the card is available in the desired region.
func (c *Cards) IsAvailable(region Region) bool {
	idx := indexHelper(region.String())
	return !c.ReleasedAt[idx].IsZero()
}

func getCard(ctx context.Context, api *Api, cardId string) (*Card, error) {
	if _, err := strconv.Atoi(cardId); err != nil {
		return nil, ErrNotValidCardId
	}
	url := "https://bestdori.com/api/cards/" + cardId + ".json"
	resp, err := api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var card Card
	if err = json.UnmarshalRead(resp.Body, &card); err != nil {
		return nil, err
	}
	card.api = api
	card.id = cardId
	return &card, nil
}

// GetCard returns a pointer to a Card struct for the given cardId. It returns an error if the cardId is not valid or if the card is not found in the API.
//
// This function fetches the full card data from the API, providing a detailed representation of the card, including all its attributes, stats, and related information.
func (a *Api) GetCard(ctx context.Context, cardId string) (*Card, error) {
	return getCard(ctx, a, cardId)
}

// GetCard returns a pointer to a Card struct and the bonus percentage of the card for specified event. It returns an error if the API call fails.
//
// This function fetches the full card data from the API, providing a detailed representation of the card, including all its attributes, stats, and related information.
func (e *EventMembers) GetCard(ctx context.Context) (*Card, int, error) {
	card, err := getCard(ctx, e.api, strconv.Itoa(e.SituationID))
	return card, e.Percent, err
}

// IsAvailable checks if the card is available in the given region. It returns true if the card has a non-zero release time for the specified region, indicating that it is available.
//
// It is recommended to use this method before calling GetCardName, GetSkillName, or GetArtsURL to ensure that the card is available in the desired region.
func (c *Card) IsAvailable(region Region) bool {
	idx := indexHelper(region.String())
	return !c.ReleasedAt[idx].IsZero()
}

// GetCardName returns the name of the card for the given region. It returns an empty string if the card is not available in the specified region.
func (c *Card) GetCardName(region Region) string {
	return c.Prefix[region.Idx()]
}

// GetCardName returns the name of the card for the given region. It returns an empty string if the card is not available in the specified region.
func (c *Cards) GetCardName(region Region) string {
	return c.Prefix[region.Idx()]
}

// GetSkillName returns the name of the skill for the given region. It returns an empty string if the card is not available in the specified region.
func (c *Card) GetSkillName(region Region) string {
	return c.SkillName[region.Idx()]
}

// GetRarity returns the rarity of the card.
func (c *Cards) GetRarity() int {
	return c.Rarity
}

// GetRarity returns the rarity of the card.
func (c *Card) GetRarity() int {
	return c.Rarity
}

// GetAttribute returns the attribute of the card.
func (c *Cards) GetAttribute() AttributeType {
	return c.Attribute
}

// GetAttribute returns the attribute of the card.
func (c *Card) GetAttribute() AttributeType {
	return c.Attribute
}

// GetLevelLimit returns the level limit of the card.
func (c *Cards) GetLevelLimit() int {
	return c.LevelLimit
}

// GetLevelLimit returns the level limit of the card.
func (c *Card) GetLevelLimit() int {
	return c.LevelLimit
}

// GetType returns the type of the card.
func (c *Cards) GetType() CardType {
	return c.Type
}

// GetType returns the type of the card.
func (c *Card) GetType() CardType {
	return c.Type
}

// GetArtsURL returns the URLs of the card arts for the specified region and status.
//
// If the card art is not available, it will return an empty string.
func (c *Card) GetArtsURL(ctx context.Context, region Region, status CardStatus) string {
	url := "https://bestdori.com/assets/" + region.String() + "/characters/resourceset/" + c.ResourceSetName + "_rip/card_" + status.String() + ".png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetArtsURL returns the URLs of the card arts for the specified region and status.
//
// If the card art is not available, it will return an empty string.
func (c *Cards) GetArtsURL(ctx context.Context, region Region, status CardStatus) string {
	url := "https://bestdori.com/assets/" + region.String() + "/characters/resourceset/" + c.ResourceSetName + "_rip/card_" + status.String() + ".png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetArtsFile returns the card arts as byte slices for the specified region and status.
//
// If the card art is not available, it will return nil.
func (c *Card) GetArtsFile(ctx context.Context, region Region, status CardStatus) ([]byte, error) {
	url := c.GetArtsURL(ctx, region, status)
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetArtsFile returns the card arts as byte slices for the specified region and status.
//
// If the card art is not available, it will return nil.
func (c *Cards) GetArtsFile(ctx context.Context, region Region, status CardStatus) ([]byte, error) {
	url := c.GetArtsURL(ctx, region, status)
	if url == "" {
		return nil, nil
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetReleaseTime returns the release time of the card for the given region.
func (c *Card) GetReleaseTime(region Region) time.Time {
	return c.ReleasedAt[region.Idx()].Time
}

// GetReleaseTime returns the release time of the card for the given region.
func (c *Cards) GetReleaseTime(region Region) time.Time {
	return c.ReleasedAt[region.Idx()].Time
}

// GetGachaText returns the gacha text of the card for the given region. It returns an empty string if the card is not available in the specified region.
func (c *Card) GetGachaText(region Region) string {
	return c.GachaText[region.Idx()]
}

// GetCard returns the card for the given NewCards. It returns an error if the card is not found or if the API call fails.
func (n *NewCards) GetCard(ctx context.Context) (*Card, error) {
	return getCard(ctx, n.a, strconv.Itoa(n.id))
}

// GetThumbnailURL returns the URL of the card thumbnail for the given region and status. It returns an empty string if the thumbnail is not available.
func (c *Card) GetThumbnailURL(ctx context.Context, region Region, status CardStatus) string {
	id, _ := strconv.Atoi(c.id)
	cardPack := fmt.Sprintf("%05d", id/50)
	url := "https://bestdori.com/assets/" + region.String() + "/thumb/chara/card" + cardPack + "_rip/" + c.ResourceSetName + "_" + status.String() + ".png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetThumbnailURL returns the URL of the card thumbnail for the given region and status. It returns an empty string if the thumbnail is not available.
func (c *Cards) GetThumbnailURL(ctx context.Context, region Region, status CardStatus) string {
	id, _ := strconv.Atoi(c.id)
	cardPack := fmt.Sprintf("%05d", id/50)
	url := "https://bestdori.com/assets/" + region.String() + "/thumb/chara/card" + cardPack + "_rip/" + c.ResourceSetName + "_" + status.String() + ".png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetThumbnailFile retrieves the card thumbnail image file for the given region and status.
//
// The format of the card thumbnail image is PNG.
//
// If the card thumbnail is not available, an ErrThumbnailNotFound error is returned.
func (c *Card) GetThumbnailFile(ctx context.Context, region Region, status CardStatus) ([]byte, error) {
	url := c.GetThumbnailURL(ctx, region, status)
	if url == "" {
		return nil, ErrThumbnailNotFound
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetThumbnailFile retrieves the card thumbnail image file for the given region and status.
//
// The format of the card thumbnail image is PNG.
//
// If the card thumbnail is not available, an ErrThumbnailNotFound error is returned.
func (c *Cards) GetThumbnailFile(ctx context.Context, region Region, status CardStatus) ([]byte, error) {
	url := c.GetThumbnailURL(ctx, region, status)
	if url == "" {
		return nil, ErrThumbnailNotFound
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetThumbnailFrameURL returns the URL of the card thumbnail frame for the given card. It returns an empty string if the thumbnail frame is not available.
func (c *Card) GetThumbnailFrameURL() string {
	if c.Rarity == 1 {
		return cardFrame1[c.Attribute.Idx()]
	}
	return cardFrame[c.Rarity-2]
}

// GetThumbnailFrameURL returns the URL of the card thumbnail frame for the given card. It returns an empty string if the thumbnail frame is not available.
func (c *Cards) GetThumbnailFrameURL() string {
	if c.Rarity == 1 {
		return cardFrame1[c.Attribute.Idx()]
	}
	return cardFrame[c.Rarity-2]
}

// GetThumbnailFrameFile retrieves the card thumbnail frame image file for the given card.
//
// The format of the card thumbnail frame image is PNG.
//
// If the card thumbnail frame is not available, an ErrThumbnailNotFound error is returned.
func (c *Card) GetThumbnailFrameFile(ctx context.Context) ([]byte, error) {
	url := c.GetThumbnailFrameURL()
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetThumbnailFrameFile retrieves the card thumbnail frame image file for the given card.
//
// The format of the card thumbnail frame image is PNG.
//
// If the card thumbnail frame is not available, an ErrThumbnailNotFound error is returned.
func (c *Cards) GetThumbnailFrameFile(ctx context.Context) ([]byte, error) {
	url := c.GetThumbnailFrameURL()
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetAttributeIconURL returns the URL of the attribute icon for the given card.
func (c *Card) GetAttributeIconURL() string {
	return attributeFrames[c.Attribute.Idx()]
}

// GetAttributeIconURL returns the URL of the attribute icon for the given card.
func (c *Cards) GetAttributeIconURL() string {
	return attributeFrames[c.Attribute.Idx()]
}

// GetAttributeIconFile retrieves the attribute icon image file for the given card.
//
// The format of the attribute icon image is SVG.
func (c *Card) GetAttributeIconFile(ctx context.Context) ([]byte, error) {
	url := c.GetAttributeIconURL()
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetAttributeIconFile retrieves the attribute icon image file for the given card.
//
// The format of the attribute icon image is SVG.
func (c *Cards) GetAttributeIconFile(ctx context.Context) ([]byte, error) {
	url := c.GetAttributeIconURL()
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetCard returns a pointer to a Card struct for the given cardId. It returns an error if the cardId is not valid.
func (c *Cards) GetCard(ctx context.Context) (*Card, error) {
	return getCard(ctx, c.api, c.id)
}

// GetSdCharaURL returns the URL of the SD character art for the given card and region.
//
// It returns an empty string if the SD character art is not available.
//
// The file format of the SD character art is PNG.
func (c *Card) GetSdCharaURL(ctx context.Context, region Region) string {
	url := "https://bestdori.com/assets/" + region.String() + "/characters/livesd/" + c.SdResourceName + "_rip/sdchara.png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetSdCharaFile retrieves the SD character art image file for the given card and region.
//
// The format of the SD character art image is PNG.
//
// If the SD character art is not available, an ErrThumbnailNotFound error is returned.
func (c *Card) GetSdCharaFile(ctx context.Context, region Region) ([]byte, error) {
	url := c.GetSdCharaURL(ctx, region)
	if url == "" {
		return nil, ErrThumbnailNotFound
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetTrimmedArtsURL returns the URL of the trimmed card arts for the specified region and status.
//
// If the trimmed card art is not available, it will return an empty string.
//
// The file format of the trimmed card art is PNG.
//
// A trimmed card art is a version of the card art that has been cropped or resized(i.e., removed background) to focus on the character or specific elements of the card, often used for promotional or display purposes.
func (c *Card) GetTrimmedArtsURL(ctx context.Context, region Region, status CardStatus) string {
	url := "https://bestdori.com/assets/" + region.String() + "/characters/resourceset/" + c.ResourceSetName + "_rip/trim_" + status.String() + ".png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetTrimmedArtsFile retrieves the trimmed card arts as byte slices for the specified region and status.
//
// If the trimmed card art is not available, it will return an ErrThumbnailNotFound error.
//
// The file format of the trimmed card art is PNG.
//
// A trimmed card art is a version of the card art that has been cropped or resized(i.e., removed background) to focus on the character or specific elements of the card, often used for promotional or display purposes.
func (c *Card) GetTrimmedArtsFile(ctx context.Context, region Region, status CardStatus) ([]byte, error) {
	url := c.GetTrimmedArtsURL(ctx, region, status)
	if url == "" {
		return nil, ErrThumbnailNotFound
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetTrimmedArtsURL returns the URL of the trimmed card arts for the specified region and status.
//
// If the trimmed card art is not available, it will return an empty string.
//
// The file format of the trimmed card art is PNG.
//
// A trimmed card art is a version of the card art that has been cropped or resized(i.e., removed background) to focus on the character or specific elements of the card, often used for promotional or display purposes.
func (c *Cards) GetTrimmedArtsURL(ctx context.Context, region Region, status CardStatus) string {
	url := "https://bestdori.com/assets/" + region.String() + "/characters/resourceset/" + c.ResourceSetName + "_rip/trim_" + status.String() + ".png"
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetTrimmedArtsFile retrieves the trimmed card arts as byte slices for the specified region and status.
//
// If the trimmed card art is not available, it will return an ErrThumbnailNotFound error.
//
// The file format of the trimmed card art is PNG.
//
// A trimmed card art is a version of the card art that has been cropped or resized(i.e., removed background) to focus on the character or specific elements of the card, often used for promotional or display purposes.
func (c *Cards) GetTrimmedArtsFile(ctx context.Context, region Region, status CardStatus) ([]byte, error) {
	url := c.GetTrimmedArtsURL(ctx, region, status)
	if url == "" {
		return nil, ErrThumbnailNotFound
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// SupportedCardStatuses returns a slice of CardStatus values that are supported for the card in the available region.
//
// This function is useful due to the fact that not all cards have both normal and after-training versions available in every region. It checks the availability of card arts for each status and returns only those that are supported.
func (c *Cards) SupportedCardStatuses() []CardStatus {
	if c.Stat.Training == nil {
		return []CardStatus{CardStatusNormal}
	} else if c.Stat.Training.LevelLimit == 0 && c.Stat.Training.Performance == 0 && c.Stat.Training.Technique == 0 && c.Stat.Training.Visual == 0 {
		return []CardStatus{CardStatusAfterTraining}
	}
	return []CardStatus{CardStatusNormal, CardStatusAfterTraining}
}

// SupportedCardStatuses returns a slice of CardStatus values that are supported for the card in the available region.
//
// This function is useful due to the fact that not all cards have both normal and after-training versions available in every region. It checks the availability of card arts for each status and returns only those that are supported.
func (c *Card) SupportedCardStatuses() []CardStatus {
	if c.Stats.Training == nil {
		return []CardStatus{CardStatusNormal}
	} else if c.Stats.Training.LevelLimit == 0 && c.Stats.Training.Performance == 0 && c.Stats.Training.Technique == 0 && c.Stats.Training.Visual == 0 {
		return []CardStatus{CardStatusAfterTraining}
	}
	return []CardStatus{CardStatusNormal, CardStatusAfterTraining}
}

// This is a compatibility function for Bestdori Mini Games.
//
// It is not designed for general use.
func (c *Cards) supportedCardStatuses() []CardStatus {
	if c.Stat.Training == nil {
		return []CardStatus{CardStatusNormal}
	}
	return []CardStatus{CardStatusNormal, CardStatusAfterTraining}
}
