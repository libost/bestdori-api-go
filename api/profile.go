package api

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"strconv"
)

var (
	// ErrNoCookies is returned when the API client does not have any cookies set, which is required for certain API calls.
	ErrNoCookies = errors.New("no cookies found in the API client; please log in first")
)

type UserProfile struct {
	Result   bool      `json:"result"`
	Profiles []Profile `json:"profiles"`
}

// Profile uses RLE.
type Profile struct {
	api  *Api
	Data struct {
		Cards CardsProfile `json:"cards"`
		Items ItemsProfile `json:"items"`
	} `json:"data"`
	Name        string `json:"name"`
	Server      int    `json:"server"`
	Compression string `json:"compression"`
}

type CardsProfile struct {
	Eps      []int  `json:"eps"`
	Ids      string `json:"ids"`
	Arts     []int  `json:"arts"`
	Levels   []int  `json:"levels"`
	Skills   []int  `json:"skills"`
	Trains   []int  `json:"trains"`
	Masters  []int  `json:"masters"`
	Excludes []any  `json:"excludes"`
}

type ItemsProfile struct {
	Menu            []int `json:"Menu"`
	MyGo            []int `json:"MyGO"`
	Plaza           []int `json:"Plaza"`
	Roselia         []int `json:"Roselia"`
	Everyone        []int `json:"Everyone"`
	Magazine        []int `json:"Magazine"`
	Afterglow       []int `json:"Afterglow"`
	Morfonica       []int `json:"Morfonica"`
	Potentials      []int `json:"potentials"`
	PoppinParty     []int `json:"PoppinParty"`
	RaiseASuilen    []int `json:"RaiseASuilen"`
	PastelPalettes  []int `json:"PastelPalettes"`
	HelloHappyWorld []int `json:"HelloHappyWorld"`
}

// GetUserProfile fetches the user profile from the Bestdori API.
//
// It requires the API client to have cookies set (i.e., the user must be logged in).
// If the client does not have cookies, it returns an ErrNoCookies error.
func (a *Api) GetUserProfile(ctx context.Context) (*UserProfile, error) {
	if a.client.Jar == nil {
		return nil, ErrNoCookies
	}
	url := "https://bestdori.com/api/user/profiles"
	resp, err := a.do(ctx, http.MethodGet, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var userProfile UserProfile
	if err = json.UnmarshalRead(resp.Body, &userProfile); err != nil {
		return nil, err
	}
	for i := range userProfile.Profiles {
		userProfile.Profiles[i].api = a
	}
	return &userProfile, nil
}

func decodeUserProfile(ids string) ([]uint16, error) {
	raw, err := base64.StdEncoding.DecodeString(ids)
	if err != nil {
		return nil, err
	}
	if len(raw)%2 != 0 {
		return nil, errors.New("invalid length of decoded data")
	}
	output := make([]uint16, len(raw)/2)
	for i := range output {
		output[i] = binary.LittleEndian.Uint16(raw[i*2 : i*2+2])
	}
	return output, nil
}

func encodeUserProfile(ids []uint16) string {
	raw := make([]byte, len(ids)*2)
	for i, id := range ids {
		binary.LittleEndian.PutUint16(raw[i*2:i*2+2], id)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func decodeProfileRLE(encoded []int, size int) ([]int, error) {
	if len(encoded)%2 != 0 {
		return nil, errors.New("invalid RLE data: expected count-value pairs")
	}
	if len(encoded) == 0 {
		return make([]int, size), nil
	}
	output := make([]int, 0, size)
	for i := 0; i < len(encoded); i += 2 {
		count, value := encoded[i], encoded[i+1]
		if count <= 0 || count > size-len(output) {
			return nil, errors.New("invalid RLE data: run length does not match expected size")
		}
		for range count {
			output = append(output, value)
		}
	}
	if len(output) != size {
		return nil, errors.New("invalid RLE data: run length does not match expected size")
	}
	return output, nil
}

func encodeProfileRLE(values []int) []int {
	if len(values) == 0 {
		return nil
	}
	encoded := make([]int, 0, len(values)*2)
	for start := 0; start < len(values); {
		end := start + 1
		for end < len(values) && values[end] == values[start] {
			end++
		}
		encoded = append(encoded, end-start, values[start])
		start = end
	}
	return encoded
}

// UploadUserProfile uploads the provided user profile to the Bestdori API.
//
// It requires the API client to have cookies set (i.e., the user must be logged in).
// If the client does not have cookies, it returns an ErrNoCookies error.
//
// If the upload fails, it returns an error with the status code and response body.
func (a *Api) UploadUserProfile(ctx context.Context, userProfile *UserProfile) error {
	if a.client.Jar == nil {
		return ErrNoCookies
	}
	url := "https://bestdori.com/api/user/profiles"
	body, err := json.Marshal(userProfile)
	if err != nil {
		return err
	}
	resp, err := a.doWithBody(ctx, http.MethodPost, url, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to upload user profile: " + resp.Status)
	}
	if err = json.UnmarshalRead(resp.Body, &userProfile); err != nil {
		return err
	}
	if !userProfile.Result {
		return errors.New("failed to upload user profile: result is false")
	}
	return nil
}

type SanitizedUserProfile struct {
	api    *Api
	Name   string     `json:"name"`
	Server Region     `json:"server"`
	Cards  []CardInfo `json:"cards"`
	Items  ItemInfo   `json:"items"`
}

type CardInfo struct {
	ID      int  `json:"id"`
	Level   int  `json:"level"`
	Master  int  `json:"master"`
	Skill   int  `json:"skill"`
	Trained bool `json:"trained"`
	Eps     int  `json:"eps"`
	Arts    int  `json:"arts"`
}

type ItemInfo struct {
	// level 0 is 2%, every level is 0.5% more, so level 7 is 5.5%.
	// but for the last 2 items, level 0 is 6%, every level is 1% more, so level 7 is 13%
	PoppinParty     [7]int `json:"PoppinParty"`
	Afterglow       [7]int `json:"Afterglow"`
	HelloHappyWorld [7]int `json:"HelloHappyWorld"`
	PastelPalettes  [7]int `json:"PastelPalettes"`
	Roselia         [7]int `json:"Roselia"`
	RaiseASuilen    [7]int `json:"RaiseASuilen"`
	Morfonica       [7]int `json:"Morfonica"`
	MyGO            [7]int `json:"MyGO"`
	// level 0 is 1%, every level is 0.25% more, so level 7 is 2.75%.
	// But for the last 2 items, level 0 is 3%, every level is 0.5% more, so level 7 is 6.5%
	Everyone [7]int `json:"Everyone"`
	// level 0 is 8%, every level is 2% more, so level 7 is 22%.
	// order: performance, technique, visual
	Magazine [3]int `json:"Magazine"`
	// level 0 is 2%, every level is 2% more, so level 7 is 16%.
	// order: powerful, cool, happy, pure
	Plaza [4]int `json:"Plaza"`
	// level 0 is 2%, every level is 2% more, so level 7 is 16%.
	// order: powerful, cool, happy, pure
	Menu       [4]int  `json:"Menu"`
	Potentials [40]int `json:"potentials"`
}

// Sanitize processes the Profile data and returns a SanitizedUserProfile with structured card information.
func (p *Profile) Sanitize() (*SanitizedUserProfile, error) {
	ids := p.Data.Cards.Ids
	decodedIds, err := decodeUserProfile(ids)
	if err != nil {
		return nil, err
	}
	id := make([]int, len(decodedIds))
	for i, v := range decodedIds {
		id[i] = int(v)
	}
	result := &SanitizedUserProfile{
		Name:   p.Name,
		Server: regionHelper(p.Server),
		Cards:  make([]CardInfo, len(id)),
		Items:  ItemInfo{},
	}
	attributes := []struct {
		name string
		data []int
	}{
		{"eps", p.Data.Cards.Eps},
		{"arts", p.Data.Cards.Arts},
		{"levels", p.Data.Cards.Levels},
		{"skills", p.Data.Cards.Skills},
		{"trains", p.Data.Cards.Trains},
		{"masters", p.Data.Cards.Masters},
	}
	decoded := make([][]int, len(attributes))
	for i, attribute := range attributes {
		decoded[i], err = decodeProfileRLE(attribute.data, len(id))
		if err != nil {
			return nil, fmt.Errorf("decode card %s: %w", attribute.name, err)
		}
	}
	for i := range id {
		result.Cards[i] = CardInfo{
			ID:      id[i],
			Eps:     decoded[0][i],
			Arts:    decoded[1][i],
			Level:   decoded[2][i],
			Skill:   decoded[3][i],
			Trained: decoded[4][i] != 0,
			Master:  decoded[5][i],
		}
	}
	poppinParty, err := decodeProfileRLE(p.Data.Items.PoppinParty, len(result.Items.PoppinParty))
	if err != nil {
		return nil, fmt.Errorf("decode PoppinParty items: %w", err)
	}
	copy(result.Items.PoppinParty[:], poppinParty)
	afterglow, err := decodeProfileRLE(p.Data.Items.Afterglow, len(result.Items.Afterglow))
	if err != nil {
		return nil, fmt.Errorf("decode Afterglow items: %w", err)
	}
	copy(result.Items.Afterglow[:], afterglow)
	helloHappyWorld, err := decodeProfileRLE(p.Data.Items.HelloHappyWorld, len(result.Items.HelloHappyWorld))
	if err != nil {
		return nil, fmt.Errorf("decode HelloHappyWorld items: %w", err)
	}
	copy(result.Items.HelloHappyWorld[:], helloHappyWorld)
	pastelPalettes, err := decodeProfileRLE(p.Data.Items.PastelPalettes, len(result.Items.PastelPalettes))
	if err != nil {
		return nil, fmt.Errorf("decode PastelPalettes items: %w", err)
	}
	copy(result.Items.PastelPalettes[:], pastelPalettes)
	roselia, err := decodeProfileRLE(p.Data.Items.Roselia, len(result.Items.Roselia))
	if err != nil {
		return nil, fmt.Errorf("decode Roselia items: %w", err)
	}
	copy(result.Items.Roselia[:], roselia)
	raiseASuilen, err := decodeProfileRLE(p.Data.Items.RaiseASuilen, len(result.Items.RaiseASuilen))
	if err != nil {
		return nil, fmt.Errorf("decode RaiseASuilen items: %w", err)
	}
	copy(result.Items.RaiseASuilen[:], raiseASuilen)
	morfonica, err := decodeProfileRLE(p.Data.Items.Morfonica, len(result.Items.Morfonica))
	if err != nil {
		return nil, fmt.Errorf("decode Morfonica items: %w", err)
	}
	copy(result.Items.Morfonica[:], morfonica)
	myGO, err := decodeProfileRLE(p.Data.Items.MyGo, len(result.Items.MyGO))
	if err != nil {
		return nil, fmt.Errorf("decode MyGO items: %w", err)
	}
	copy(result.Items.MyGO[:], myGO)
	everyone, err := decodeProfileRLE(p.Data.Items.Everyone, len(result.Items.Everyone))
	if err != nil {
		return nil, fmt.Errorf("decode Everyone items: %w", err)
	}
	copy(result.Items.Everyone[:], everyone)
	magazine, err := decodeProfileRLE(p.Data.Items.Magazine, len(result.Items.Magazine))
	if err != nil {
		return nil, fmt.Errorf("decode Magazine items: %w", err)
	}
	copy(result.Items.Magazine[:], magazine)
	plaza, err := decodeProfileRLE(p.Data.Items.Plaza, len(result.Items.Plaza))
	if err != nil {
		return nil, fmt.Errorf("decode Plaza items: %w", err)
	}
	copy(result.Items.Plaza[:], plaza)
	menu, err := decodeProfileRLE(p.Data.Items.Menu, len(result.Items.Menu))
	if err != nil {
		return nil, fmt.Errorf("decode Menu items: %w", err)
	}
	copy(result.Items.Menu[:], menu)
	potentials, err := decodeProfileRLE(p.Data.Items.Potentials, len(result.Items.Potentials))
	if err != nil {
		return nil, fmt.Errorf("decode Potentials items: %w", err)
	}
	copy(result.Items.Potentials[:], potentials)
	result.api = p.api
	return result, nil
}

func (s *SanitizedUserProfile) Desanitize() (*Profile, error) {
	ids := make([]uint16, len(s.Cards))
	for i, card := range s.Cards {
		if card.ID < 0 || card.ID > 65535 {
			return nil, fmt.Errorf("card %d has ID out of uint16 range: %d", i, card.ID)
		}
		ids[i] = uint16(card.ID)
	}

	profile := &Profile{
		Name:   s.Name,
		Server: s.Server.Idx(),
	}
	if profile.Server < 0 {
		return nil, fmt.Errorf("invalid profile server: %q", s.Server)
	}
	profile.Data.Cards.Ids = encodeUserProfile(ids)

	eps := make([]int, len(s.Cards))
	arts := make([]int, len(s.Cards))
	levels := make([]int, len(s.Cards))
	skills := make([]int, len(s.Cards))
	trains := make([]int, len(s.Cards))
	masters := make([]int, len(s.Cards))
	for i, card := range s.Cards {
		eps[i] = card.Eps
		arts[i] = card.Arts
		levels[i] = card.Level
		skills[i] = card.Skill
		masters[i] = card.Master
		if card.Trained {
			trains[i] = 1
		}
	}
	profile.Data.Cards.Eps = encodeProfileRLE(eps)
	profile.Data.Cards.Arts = encodeProfileRLE(arts)
	profile.Data.Cards.Levels = encodeProfileRLE(levels)
	profile.Data.Cards.Skills = encodeProfileRLE(skills)
	profile.Data.Cards.Trains = encodeProfileRLE(trains)
	profile.Data.Cards.Masters = encodeProfileRLE(masters)
	profile.Data.Items.PoppinParty = encodeProfileRLE(s.Items.PoppinParty[:])
	profile.Data.Items.Afterglow = encodeProfileRLE(s.Items.Afterglow[:])
	profile.Data.Items.HelloHappyWorld = encodeProfileRLE(s.Items.HelloHappyWorld[:])
	profile.Data.Items.PastelPalettes = encodeProfileRLE(s.Items.PastelPalettes[:])
	profile.Data.Items.Roselia = encodeProfileRLE(s.Items.Roselia[:])
	profile.Data.Items.RaiseASuilen = encodeProfileRLE(s.Items.RaiseASuilen[:])
	profile.Data.Items.Morfonica = encodeProfileRLE(s.Items.Morfonica[:])
	profile.Data.Items.MyGo = encodeProfileRLE(s.Items.MyGO[:])
	profile.Data.Items.Everyone = encodeProfileRLE(s.Items.Everyone[:])
	profile.Data.Items.Magazine = encodeProfileRLE(s.Items.Magazine[:])
	profile.Data.Items.Plaza = encodeProfileRLE(s.Items.Plaza[:])
	profile.Data.Items.Menu = encodeProfileRLE(s.Items.Menu[:])
	profile.Data.Items.Potentials = encodeProfileRLE(s.Items.Potentials[:])

	return profile, nil
}

// saveToFile saves the sanitized user profile to a JSON file with the specified filename.
//
// This function is primarily intended for testing purposes and may contain sensitive information. Ensure that the file is stored securely and not shared publicly.
//
// Therefore, it is possible that this function will be removed in the future without notice. Use it with caution.
func saveToFile(profile *SanitizedUserProfile, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return err
}

type EventPlan struct {
	EventID string   `json:"event_id"`
	Region  Region   `json:"region"`
	Team    []string `json:"team"`
}

type Team struct {
	Members       []string `json:"members"`
	Pt            int      `json:"pt"`
	PtBonus       int      `json:"pt_bonus"`
	Ep            int      `json:"ep"`
	EpRoom        int      `json:"ep_room"`
	BandPower     int      `json:"band_power"`
	BandPowerRaw  int      `json:"band_power_raw"`
	BandItem      int      `json:"band_item"`
	AttrItem      string   `json:"attr_item"`
	ParameterItem string   `json:"parameter_item"`
}

type EventLiveOpts struct {
	LiveType  Live             `json:"live_type"`
	RoomType  Room             `json:"room_type"`
	AvgPower  int              `json:"avg_power"`
	LastSkill int              `json:"last_skill"`
	Team      [4]EventLiveTeam `json:"team"`
}

type EventLiveTeam struct {
	Skill string `json:"skill"`
	Level int    `json:"level"`
}

type Live string

const (
	LiveFreelance Live = "freelance"
	LiveCoop      Live = "coop"
	LiveTogether  Live = "together"
)

func (l *Live) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*l = Live(s)
	return nil
}

func (l Live) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(l))
}

func (l Live) String() string {
	return string(l)
}

type Room string

const (
	RoomFreelance Room = "freelance"
	RoomRegular   Room = "regular"
	RoomGrand     Room = "grand"
	RoomLegend    Room = "legend"
)

func (r *Room) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*r = Room(s)
	return nil
}

func (r Room) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(r))
}

func (r Room) String() string {
	return string(r)
}

// GetEventPlan selects five distinct characters by total basic event bonus, then by
// total raw stats at the owned cards' levels. The basic bonus adds character and
// attribute percentages plus the event's extra point percentage for matching both.
// Other bonuses, items and skills are not modeled. Team contains card IDs in rank
// order (lower ID breaks ties), not skill activation order. songID and opts are
// reserved for future live scoring; this method does not predict event points.
func (s *SanitizedUserProfile) GetEventPlan(ctx context.Context, eventID string, songID string, opts EventLiveOpts) (*EventPlan, error) {
	event, err := s.api.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, fmt.Errorf("event %s not found", eventID)
	}
	charBonuses := make(map[int]int, len(event.Characters))
	for _, char := range event.Characters {
		id, err := char.CharacterID.Int()
		if err != nil {
			return nil, err
		}
		charBonuses[id] = char.Percent
	}
	attr, attrBonus := event.GetAttribute()
	type candidate struct{ id, bonus, power int }
	rank := func(a, b candidate) int {
		return cmp.Or(cmp.Compare(b.bonus, a.bonus), cmp.Compare(b.power, a.power), cmp.Compare(a.id, b.id))
	}
	// Scores are additive, so replacing a character's card with its best one cannot hurt the team.
	best := make(map[int]candidate)
	// Initialize the card map once to reduce API calls. This is a performance optimization to avoid fetching card details multiple times.
	cardMap, err := s.api.InitCards(ctx)
	if err != nil {
		return nil, err
	}
	for _, card := range s.Cards {
		summary, err := cardMap.GetCard(strconv.Itoa(card.ID))
		if err != nil {
			return nil, err
		}
		// Skip cards that are not complying with the event's attribute filter, if any.
		// This can improve performance by reducing the number of cards to consider, especially if the profile contains enormous amounts of cards.
		if attr != "" && attr != summary.GetAttribute() {
			continue
		}
		// In the card map, it contains the card's stats for highest and lowest levels. Therefore we can use the card map to get the stats for the card's level without making additional API calls.
		// This can be the most performance optimization, as user profiles are generated with cards at highest levels by default.
		stats, ok := summary.Stat.Levels[card.Level]
		if !ok {
			detail, err := s.api.GetCard(ctx, strconv.Itoa(card.ID))
			if err != nil {
				return nil, err
			}
			// Unfortunately, the stats for the card are not increased by level in a linear fashion, so we have no choice but to get the card's details to get the stats for the card's level. This is a performance hit, but it is necessary to get the correct stats for the card's level.
			stats, ok = detail.Stats.Levels[card.Level]
			if !ok {
				return nil, fmt.Errorf("card %d has no stats for level %d", card.ID, card.Level)
			}
		}
		bonus, charMatch := charBonuses[summary.CharacterID]
		if attr != "" && attr == summary.GetAttribute() {
			bonus += attrBonus
			if charMatch {
				bonus += event.EventAttributeAndCharacterBonus.PointPercent
			}
		}
		if card.Eps > 0 {
			for i := range card.Eps {
				stats.Performance += summary.Stat.Episodes[i].Performance
				stats.Technique += summary.Stat.Episodes[i].Technique
				stats.Visual += summary.Stat.Episodes[i].Visual
			}
		}
		c := candidate{card.ID, bonus, stats.Performance + stats.Technique + stats.Visual}
		if prev, ok := best[summary.CharacterID]; !ok || rank(c, prev) < 0 {
			best[summary.CharacterID] = c
		}
	}
	const teamSize = 5
	if len(best) < teamSize {
		return nil, fmt.Errorf("need %d distinct characters, got %d", teamSize, len(best))
	}
	members := slices.SortedFunc(maps.Values(best), rank)
	plan := &EventPlan{EventID: eventID, Region: s.Server, Team: make([]string, teamSize)}
	for i, member := range members[:teamSize] {
		plan.Team[i] = strconv.Itoa(member.id)
	}
	return plan, nil
}
