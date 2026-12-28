package api

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Characters struct {
	api                  *Api
	id                   string
	etag                 string
	CharacterType        string   `json:"characterType"`
	CharacterName        []string `json:"characterName"`
	FirstName            []string `json:"firstName"`
	LastName             []string `json:"lastName"`
	Nickname             []string `json:"nickname"`
	BandID               int      `json:"bandId"`
	ColorCode            string   `json:"colorCode"`
	SeasonCostumeListMap struct {
		// Entries is a map where the key is the season costume type (e.g., "season_1", "season_2", "season_3") and the value is a struct containing a slice of CharacterSeasonCostume entries for that season costume type.
		Entries map[string]struct {
			Entries []CharacterSeasonCostume `json:"entries"`
		} `json:"entries"`
	} `json:"seasonCostumeListMap"`
}

type CharactersMap map[string]Characters

type Character struct {
	api                  *Api
	id                   string
	CharacterType        string   `json:"characterType"`
	CharacterName        []string `json:"characterName"`
	FirstName            []string `json:"firstName"`
	LastName             []string `json:"lastName"`
	Nickname             []string `json:"nickname"`
	BandID               int      `json:"bandId"`
	ColorCode            string   `json:"colorCode"`
	SdAssetBundleName    string   `json:"sdAssetBundleName"`
	DefaultCostumeId     int      `json:"defaultCostumeId"`
	SeasonCostumeListMap struct {
		// Entries is a map where the key is the season costume type (e.g., "season_1", "season_2", "season_3") and the value is a struct containing a slice of CharacterSeasonCostume entries for that season costume type.
		Entries map[string]struct {
			Entries []CharacterSeasonCostume `json:"entries"`
		} `json:"entries"`
	} `json:"seasonCostumeListMap"`
	Ruby    []string `json:"ruby"`
	Profile struct {
		CharacterVoice   []string `json:"characterVoice"`
		FavoriteFood     []string `json:"favoriteFood"`
		HatedFood        []string `json:"hatedFood"`
		Hobby            []string `json:"hobby"`
		SelfIntroduction []string `json:"selfIntroduction"`
		School           []string `json:"school"`
		SchoolCls        []string `json:"schoolCls"`
		// SchoolYear can be int or string
		SchoolYear    []Any                  `json:"schoolYear"`
		Part          string                 `json:"part"`
		Birthday      Timestamp              `json:"birthday"`
		Constellation CharacterConstellation `json:"constellation"`
		Height        int                    `json:"height"`
	} `json:"profile"`
}

type CharacterSeasonCostume struct {
	CharacterId           int    `json:"characterId"`
	BasicSeasonId         int    `json:"basicSeasonId"`
	CostumeType           string `json:"costumeType"`
	SeasonCostumeType     string `json:"seasonCostumeType"`
	SdAssetBundleName     string `json:"sdAssetBundleName"`
	Live2dAssetBundleName string `json:"live2dAssetBundleName"`
	SeasonType            string `json:"seasonType"`
}

// InitCharacters initializes the CharactersMap by fetching character data from the API.
//
// It returns a pointer to the CharactersMap.
//
// If there is an error during the API request or JSON unmarshalling, it returns an error.
func (a *Api) InitCharacters(ctx context.Context) (*CharactersMap, error) {
	resp, err := a.do(ctx, http.MethodGet, charactersURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var charactersMap CharactersMap
	if err = json.UnmarshalRead(resp.Body, &charactersMap); err != nil {
		return nil, err
	}
	for characterID, character := range charactersMap {
		character.api = a
		character.etag = resp.Header.Get("ETag")
		charactersMap[characterID] = character
	}
	return &charactersMap, nil
}

// UpdateCharacters updates the CharactersMap with the latest data from the API.
//
// It uses the ETag header to check if the data has changed since the last update. If the data has not changed, it does nothing. If the data has changed, it updates the CharactersMap with the new data and initializes the api field for each character in the map.
func (c *CharactersMap) UpdateCharacters(ctx context.Context) error {
	var api *Api
	var etag string
	for _, character := range *c {
		api = character.api
		if api == nil {
			continue
		}
		etag = character.etag
		if etag == "" {
			continue
		}
		break
	}
	if api == nil {
		return errors.New("api is nil")
	}
	resp, err := api.do(ctx, http.MethodGet, charactersURL, etag, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil
	}
	var charactersMap CharactersMap
	if err = json.UnmarshalRead(resp.Body, &charactersMap); err != nil {
		return err
	}
	for characterID, character := range charactersMap {
		character.api = api
		charactersMap[characterID] = character
	}
	maps.Copy(*c, charactersMap)
	return nil
}

// GetCharacter retrieves a Character from the CharactersMap based on the provided character ID.
//
// Be aware that the Characters struct that is returned is a summary of the character data, and does not include all the details that can be found in the Character struct.
//
// If the character ID is not found in the CharactersMap, it returns an error.
func (c *CharactersMap) GetCharacter(characterID string) (*Characters, error) {
	character, exists := (*c)[characterID]
	if !exists {
		return nil, errors.New("character not found")
	}
	return &character, nil
}

type CharNameMap struct {
	Id    string
	Names []string
}

// GetCharacterNameMap returns a slice of CharNameMap structs, each containing the character ID and a slice of names (including character names and nicknames) for all characters in the CharactersMap.
func (c *CharactersMap) GetCharacterNameMap() []CharNameMap {
	titles := make([]CharNameMap, 0, len(*c))
	for id, character := range *c {
		names := append([]string{}, character.CharacterName...)
		names = append(names, character.Nickname...)
		titles = append(titles, CharNameMap{
			Id:    id,
			Names: names,
		})
	}
	return titles
}

func (a *Api) GetCharacter(ctx context.Context, characterID string) (*Character, error) {
	return getCharacter(ctx, a, characterID)
}

// GetCharacter retrieves a Character struct from the API based on the Card.
func (c *Cards) GetCharacter(ctx context.Context) (*Character, error) {
	return getCharacter(ctx, c.api, strconv.Itoa(c.CharacterID))
}

// GetCharacter retrieves a Character struct from the API based on the Card.
func (c *Card) GetCharacter(ctx context.Context) (*Character, error) {
	return getCharacter(ctx, c.api, strconv.Itoa(c.CharacterID))
}

// GetCharacter retrieves a Character struct from the API based on the EventCharacters.
//
// It also returns the bonus percentage associated with the EventCharacters.
func (e *EventCharacters) GetCharacter(ctx context.Context) (*Character, int, error) {
	charId := e.CharacterID.String()
	char, err := getCharacter(ctx, e.api, charId)
	return char, e.Percent, err
}

// GetCharacter retrieves a Character struct from the API based on the EventsCharacters.
//
// It also returns the bonus percentage associated with the EventsCharacters.
func (e *EventsCharacters) GetCharacter(ctx context.Context) (*Character, int, error) {
	charId := e.CharacterID.String()
	char, err := getCharacter(ctx, e.api, charId)
	return char, e.Percent, err
}

func getCharacter(ctx context.Context, api *Api, characterID string) (*Character, error) {
	url := "https://bestdori.com/api/characters/" + characterID + ".json"
	resp, err := api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var character Character
	if err = json.UnmarshalRead(resp.Body, &character); err != nil {
		return nil, err
	}
	character.api = api
	character.id = characterID
	return &character, nil
}

// GetCharacter retrieves a Character struct from the API based on the Costumes.
func (c *Costumes) GetCharacter(ctx context.Context) (*Character, error) {
	return getCharacter(ctx, c.api, strconv.Itoa(c.CharacterId))
}

// GetCharacter retrieves a Character struct from the API based on the Costume.
func (c *Costume) GetCharacter(ctx context.Context) (*Character, error) {
	return getCharacter(ctx, c.api, strconv.Itoa(c.CharacterId))
}

// IsAvailable checks if the character is available in the given region.
//
// It is recommended to use this method before calling any other methods that require the character to be available in the specified region.
func (c *Characters) IsAvailable(region Region) bool {
	idx := indexHelper(region.String())
	return c.CharacterName[idx] != ""
}

func (c *Characters) GetCharacter(ctx context.Context) (*Character, error) {
	return getCharacter(ctx, c.api, c.id)
}

// GetCharacterName returns the character name for the given region.
func (c *Characters) GetCharacterName(region Region) string {
	return c.CharacterName[region.Idx()]
}

// GetCharacterFirstName returns the character's first name for the given region.
func (c *Characters) GetCharacterFirstName(region Region) string {
	return c.FirstName[region.Idx()]
}

// GetCharacterLastName returns the character's last name for the given region.
func (c *Characters) GetCharacterLastName(region Region) string {
	return c.LastName[region.Idx()]
}

// GetCharacterType returns the character type.
func (c *Characters) GetCharacterType() string {
	return c.CharacterType
}

// GetCharacterColor returns the character color code in hex format (e.g., "#FFFFFF").
func (c *Characters) GetCharacterColor() string {
	return c.ColorCode
}

// GetCharacterNickname returns the character nickname for the given region.
//
// Be aware that at this time, only member in the band "RAISE A SUILEN" has a nickname, and the rest of the characters will return an empty string.
func (c *Characters) GetCharacterNickname(region Region) string {
	return c.Nickname[region.Idx()]
}

// IsAvailable checks if the character is available in the given region.
//
// It is recommended to use this method before calling any other methods that require the character to be available in the specified region.
func (c *Character) IsAvailable(region Region) bool {
	return c.CharacterName[region.Idx()] != ""
}

// GetCharacterName returns the character name for the given region.
func (c *Character) GetCharacterName(region Region) string {
	return c.CharacterName[region.Idx()]
}

// GetCharacterFirstName returns the character's first name for the given region.
func (c *Character) GetCharacterFirstName(region Region) string {
	return c.FirstName[region.Idx()]
}

// GetCharacterLastName returns the character's last name for the given region.
func (c *Character) GetCharacterLastName(region Region) string {
	return c.LastName[region.Idx()]
}

// GetCharacterType returns the character type.
func (c *Character) GetCharacterType() string {
	return c.CharacterType
}

// GetCharacterColor returns the character color code in hex format (e.g., "#FFFFFF").
func (c *Character) GetCharacterColor() string {
	return c.ColorCode
}

// GetCharacterNickname returns the character nickname for the given region.
//
// Be aware that at this time, only member in the band "RAISE A SUILEN" has a nickname, and the rest of the characters will return an empty string.
func (c *Character) GetCharacterNickname(region Region) string {
	return c.Nickname[region.Idx()]
}

// GetCharacters returns a slice of Character structs for the given comics.
//
// It fetches the character data from the API based on the character IDs associated with the comics. If any error occurs during the API request or JSON unmarshalling, it returns an error.
func (c *Comics) GetCharacters(ctx context.Context) ([]*Character, error) {
	characters := make([]*Character, 0, len(c.CharacterId))
	for _, charId := range c.CharacterId {
		character, err := getCharacter(ctx, c.api, strconv.Itoa(charId))
		if err != nil {
			return nil, err
		}
		characters = append(characters, character)
	}
	return characters, nil
}

// GetHeight returns the character's height in centimeters.
func (c *Character) GetHeight() int {
	return c.Profile.Height
}

// GetVoice returns the character's voice actor's name localized for the given region.
func (c *Character) GetVoice(region Region) string {
	return c.Profile.CharacterVoice[region.Idx()]
}

// GetFavoriteFood returns the character's favorite food localized for the given region.
func (c *Character) GetFavoriteFood(region Region) string {
	return c.Profile.FavoriteFood[region.Idx()]
}

// GetHatedFood returns the character's hated food localized for the given region.
func (c *Character) GetHatedFood(region Region) string {
	return c.Profile.HatedFood[region.Idx()]
}

// GetHobby returns the character's hobby localized for the given region.
func (c *Character) GetHobby(region Region) string {
	return c.Profile.Hobby[region.Idx()]
}

// GetSelfIntroduction returns the character's self-introduction localized for the given region.
func (c *Character) GetSelfIntroduction(region Region) string {
	return c.Profile.SelfIntroduction[region.Idx()]
}

// GetSchool returns the character's school localized for the given region.
func (c *Character) GetSchool(region Region) string {
	return c.Profile.School[region.Idx()]
}

// GetSchoolCls returns the character's school class localized for the given region.
func (c *Character) GetSchoolCls(region Region) string {
	return c.Profile.SchoolCls[region.Idx()]
}

// GetSchoolYear returns the character's school year localized for the given region.
func (c *Character) GetSchoolYear(region Region) string {
	return c.Profile.SchoolYear[region.Idx()].String()
}

// CharacterRolePart represents the role part of a character in a band. It is used to categorize characters based on their musical role within the band.
type CharacterRolePart string

const (
	CharacterRolePartVocal          CharacterRolePart = "vocal"           // CharacterRolePartVocal represents the vocal role part of a character in a band. It indicates that the character is primarily responsible for singing and performing vocals in the band's music.
	CharacterRolePartGuitar         CharacterRolePart = "guitar"          // CharacterRolePartGuitar represents the guitar role part of a character in a band. It indicates that the character is primarily responsible for playing the guitar in the band's music.
	CharacterRolePartBase           CharacterRolePart = "base"            // CharacterRolePartBase represents the bass role part of a character in a band. It indicates that the character is primarily responsible for playing the bass guitar in the band's music.
	CharacterRolePartDrum           CharacterRolePart = "drum"            // CharacterRolePartDrum represents the drum role part of a character in a band. It indicates that the character is primarily responsible for playing the drums in the band's music.
	CharacterRolePartKeyboard       CharacterRolePart = "keyboard"        // CharacterRolePartKeyboard represents the keyboard role part of a character in a band. It indicates that the character is primarily responsible for playing the keyboard or synthesizer in the band's music.
	CharacterRolePartDJ             CharacterRolePart = "dj"              // CharacterRolePartDJ represents the DJ role part of a character in a band. It indicates that the character is primarily responsible for DJing and electronic music production in the band's music.
	CharacterRolePartViolin         CharacterRolePart = "violin"          // CharacterRolePartViolin represents the violin role part of a character in a band. It indicates that the character is primarily responsible for playing the violin in the band's music.
	CharacterRolePartNotImplemented CharacterRolePart = "not-implemented" // CharacterRolePartNotImplemented is used when the character role part is not implemented in the API response. This is a placeholder for future expansion and should be handled gracefully in the code.
)

// GetPart returns a slice of CharacterRolePart representing the character's role parts.
func (c *Character) GetPart() []CharacterRolePart {
	s := c.Profile.Part
	result := make([]CharacterRolePart, 0)
	for part := range strings.SplitSeq(s, "_") {
		rolePart := CharacterRolePart(strings.ToLower(part))
		switch rolePart {
		case CharacterRolePartVocal, CharacterRolePartGuitar, CharacterRolePartBase,
			CharacterRolePartDrum, CharacterRolePartKeyboard, CharacterRolePartDJ,
			CharacterRolePartViolin:
		default:
			rolePart = CharacterRolePartNotImplemented
		}
		result = append(result, rolePart)
	}
	return result
}

// GetBirthday returns the character's birthday as a time.Month and day (int).
//
// The birthday is localized to the Asia/Tokyo timezone.
func (c *Character) GetBirthday() (time.Month, int) {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		loc = time.FixedZone("Asia/Tokyo", 9*60*60) // Fallback to fixed offset if timezone database is not available
	}
	month := c.Profile.Birthday.Time.In(loc).Month()
	day := c.Profile.Birthday.Time.In(loc).Day()
	return month, day
}

// CharacterConstellation represents the zodiac sign of a character. It is used to categorize characters based on their astrological sign.
type CharacterConstellation string

const (
	CharacterConstellationAries       CharacterConstellation = "aries"
	CharacterConstellationTaurus      CharacterConstellation = "taurus"
	CharacterConstellationGemini      CharacterConstellation = "gemini"
	CharacterConstellationCancer      CharacterConstellation = "cancer"
	CharacterConstellationLeo         CharacterConstellation = "leo"
	CharacterConstellationVirgo       CharacterConstellation = "virgo"
	CharacterConstellationLibra       CharacterConstellation = "libra"
	CharacterConstellationScorpio     CharacterConstellation = "scorpio"
	CharacterConstellationSagittarius CharacterConstellation = "sagittarius"
	CharacterConstellationCapricorn   CharacterConstellation = "capricorn"
	CharacterConstellationAquarius    CharacterConstellation = "aquarius"
	CharacterConstellationPisces      CharacterConstellation = "pisces"
)

func (cc CharacterConstellation) String() string {
	return string(cc)
}

func (cc CharacterConstellation) MarshalJSON() ([]byte, error) {
	return json.Marshal(cc.String())
}

func (cc *CharacterConstellation) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	s = strings.ToLower(s)
	switch s {
	case "aries", "taurus", "gemini", "cancer", "leo", "virgo", "libra", "scorpio", "sagittarius", "capricorn", "aquarius", "pisces":
		*cc = CharacterConstellation(s)
	default:
		return fmt.Errorf("invalid CharacterConstellation value: %s", s)
	}
	return nil
}

// GetConstellation returns the character's constellation.
func (c *Character) GetConstellation() CharacterConstellation {
	return c.Profile.Constellation
}
