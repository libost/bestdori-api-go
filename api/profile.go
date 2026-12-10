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
	"strings"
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
	Menu            AreaItemLevels `json:"Menu"`
	MyGo            AreaItemLevels `json:"MyGO"`
	Plaza           AreaItemLevels `json:"Plaza"`
	Roselia         AreaItemLevels `json:"Roselia"`
	Everyone        AreaItemLevels `json:"Everyone"`
	Magazine        AreaItemLevels `json:"Magazine"`
	Afterglow       AreaItemLevels `json:"Afterglow"`
	Morfonica       AreaItemLevels `json:"Morfonica"`
	Potentials      []int          `json:"potentials"`
	PoppinParty     AreaItemLevels `json:"PoppinParty"`
	RaiseASuilen    AreaItemLevels `json:"RaiseASuilen"`
	PastelPalettes  AreaItemLevels `json:"PastelPalettes"`
	HelloHappyWorld AreaItemLevels `json:"HelloHappyWorld"`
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

// ItemInfo stores area-item levels as zero-based values, with UnownedAreaItem for absent items.
// Potentials use their original Bestdori values, not area-item levels.
type ItemInfo struct {
	PoppinParty     [7]int `json:"PoppinParty"`
	Afterglow       [7]int `json:"Afterglow"`
	HelloHappyWorld [7]int `json:"HelloHappyWorld"`
	PastelPalettes  [7]int `json:"PastelPalettes"`
	Roselia         [7]int `json:"Roselia"`
	RaiseASuilen    [7]int `json:"RaiseASuilen"`
	Morfonica       [7]int `json:"Morfonica"`
	MyGO            [7]int `json:"MyGO"`
	Everyone        [7]int `json:"Everyone"`
	// Order: performance, technique, visual.
	Magazine [3]int `json:"Magazine"`
	// Order for Plaza and Menu: powerful, cool, happy, pure.
	Plaza      [4]int  `json:"Plaza"`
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
	items := p.Data.Items
	for _, group := range []struct {
		name string
		src  AreaItemLevels
		dst  []int
	}{
		{"PoppinParty", items.PoppinParty, result.Items.PoppinParty[:]},
		{"Afterglow", items.Afterglow, result.Items.Afterglow[:]},
		{"HelloHappyWorld", items.HelloHappyWorld, result.Items.HelloHappyWorld[:]},
		{"PastelPalettes", items.PastelPalettes, result.Items.PastelPalettes[:]},
		{"Roselia", items.Roselia, result.Items.Roselia[:]},
		{"RaiseASuilen", items.RaiseASuilen, result.Items.RaiseASuilen[:]},
		{"Morfonica", items.Morfonica, result.Items.Morfonica[:]},
		{"MyGO", items.MyGo, result.Items.MyGO[:]},
		{"Everyone", items.Everyone, result.Items.Everyone[:]},
		{"Magazine", items.Magazine, result.Items.Magazine[:]},
		{"Plaza", items.Plaza, result.Items.Plaza[:]},
		{"Menu", items.Menu, result.Items.Menu[:]},
	} {
		if len(group.src) == 0 {
			for i := range group.dst {
				group.dst[i] = UnownedAreaItem
			}
			continue
		}
		levels, err := decodeProfileRLE(group.src, len(group.dst))
		if err != nil {
			return nil, fmt.Errorf("decode %s items: %w", group.name, err)
		}
		copy(group.dst, levels)
	}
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
	EventID   string             `json:"event_id"`
	Region    Region             `json:"region"`
	Team      []string           `json:"team"`
	AreaItems []EquippedAreaItem `json:"area_items,omitempty"`
	BasePower int                `json:"base_power"`
	BandPower float64            `json:"band_power"` // Base power plus area items, before display rounding.
	Ranking   []EventSongRank    `json:"ranking,omitempty"`
}

// EventSongRank describes one shortlisted lineup. Team lists the center first.
type EventSongRank struct {
	Team                  []string           `json:"team"`
	AreaItems             []EquippedAreaItem `json:"area_items,omitempty"`
	BasePower             int                `json:"base_power"`
	BandPower             float64            `json:"band_power"`
	AverageScore          float64            `json:"average_score"`
	MaxAPScore            int64              `json:"max_ap_score"`
	UnmodeledSkillEffects []string           `json:"unmodeled_skill_effects,omitempty"`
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
	LiveType    Live             `json:"live_type"`
	RoomType    Room             `json:"room_type"`
	AvgPower    int              `json:"avg_power"`  // Not used for personal song scoring.
	LastSkill   int              `json:"last_skill"` // Coop Encore: 0 for self, 1–4 for Team.
	Team        [4]EventLiveTeam `json:"team"`
	Difficulty  Difficulty       `json:"difficulty,omitempty"`   // Defaults to Expert.
	PerfectRate *float64         `json:"perfect_rate,omitempty"` // Nil defaults to 100%; zero is valid.
}

type EventLiveTeam struct {
	Skill         string          `json:"skill"` // Bestdori skill ID, unless ResolvedSkill is supplied.
	Level         int             `json:"level"` // One-based skill level.
	ResolvedSkill *SongScoreSkill `json:"resolved_skill,omitempty"`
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

// GetEventPlan selects five distinct characters, filtering by the event attribute
// when specified. With no songID it maximizes basic event bonus, then band power.
// With a songID it shortlists up to 50 lineups by band power and estimates their
// scores, then ranks up to 10 finalists by exact average score and AP score.
// The top-level team and power fields describe the winner; for a scored plan the
// center is listed first. No event points or event stat bonuses are modeled.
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
	configs := []areaItemConfig{{}}
	var characters *CharactersMap
	if levels := s.Items.areaItemLevelMap(); len(levels) > 0 {
		master, err := s.api.areaItemMaster(ctx)
		if err != nil {
			return nil, err
		}
		configs, err = buildAreaItemConfigs(levels, master, s.Server)
		if err != nil {
			return nil, err
		}
		if len(configs) > 1 || len(configs[0].equipped()) > 0 {
			characters, err = s.api.InitCharacters(ctx)
			if err != nil {
				return nil, err
			}
		}
	}
	candidates := make([]eventCandidate, 0, len(s.Cards))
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
		if card.Eps < 0 || card.Eps > len(summary.Stat.Episodes) {
			return nil, fmt.Errorf("card %d has invalid episode count %d", card.ID, card.Eps)
		}
		for _, episode := range summary.Stat.Episodes[:card.Eps] {
			stats.Performance += episode.Performance
			stats.Technique += episode.Technique
			stats.Visual += episode.Visual
		}
		var bandID int
		if characters != nil {
			character, err := characters.GetCharacter(strconv.Itoa(summary.CharacterID))
			if err != nil {
				return nil, err
			}
			bandID = character.BandID
		}
		candidates = append(candidates, eventCandidate{
			id: card.ID, character: summary.CharacterID, band: bandID, bonus: bonus,
			attribute: strings.ToLower(summary.GetAttribute()), stats: stats,
			skillID: summary.SkillID, skillLevel: card.Skill + 1,
		})
	}
	if songID != "" {
		return s.rankEventSong(ctx, eventID, songID, opts, candidates, configs, characters)
	}
	plan, err := selectEventTeam(ctx, candidates, configs)
	if err != nil {
		return nil, err
	}
	plan.EventID, plan.Region = eventID, s.Server
	return plan, nil
}

type eventCandidate struct {
	id, character, band, bonus int
	skillID, skillLevel        int
	attribute                  string
	stats                      Attribute
}

func selectEventTeam(ctx context.Context, candidates []eventCandidate, configs []areaItemConfig) (*EventPlan, error) {
	const teamSize = 5
	type rankedCard struct {
		eventCandidate
		power int64
	}
	rank := func(a, b rankedCard) int {
		return cmp.Or(cmp.Compare(b.bonus, a.bonus), cmp.Compare(b.power, a.power), cmp.Compare(a.id, b.id))
	}
	var bestMembers []rankedCard
	var bestConfig areaItemConfig
	var bestBonus int
	var bestPower int64
	best := make(map[int]rankedCard)
	for _, config := range configs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// For a fixed configuration, power is additive and choosing a card cannot change another card's power.
		clear(best)
		for _, candidate := range candidates {
			card := rankedCard{candidate, config.cardPower(candidate.stats, candidate.band, candidate.attribute)}
			if prev, exists := best[card.character]; !exists || rank(card, prev) < 0 {
				best[card.character] = card
			}
		}
		if len(best) < teamSize {
			return nil, fmt.Errorf("need %d distinct characters, got %d", teamSize, len(best))
		}
		members := slices.SortedFunc(maps.Values(best), rank)[:teamSize]
		var bonus int
		var power int64
		for _, member := range members {
			bonus += member.bonus
			power += member.power
		}
		if bestMembers == nil || cmp.Or(cmp.Compare(bestBonus, bonus), cmp.Compare(bestPower, power),
			slices.CompareFunc(members, bestMembers, func(a, b rankedCard) int { return cmp.Compare(a.id, b.id) })) < 0 {
			bestMembers, bestConfig, bestBonus, bestPower = members, config, bonus, power
		}
	}
	plan := &EventPlan{Team: make([]string, teamSize), AreaItems: bestConfig.equipped(), BandPower: float64(bestPower) / powerScale}
	for i, member := range bestMembers {
		plan.Team[i] = strconv.Itoa(member.id)
		plan.BasePower += member.stats.Performance + member.stats.Technique + member.stats.Visual
	}
	return plan, nil
}
