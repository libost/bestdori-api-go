package api

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Skills struct {
	api               *Api
	SimpleDescription []string       `json:"simpleDescription"`
	Description       []string       `json:"description"`
	Duration          []Timeduration `json:"duration"`
	ActivationEffect  struct {
		// score up if meet the condition in `unificationActivateConditionType` or `unificationActivateConditionBandId` (the latter two are mutually exclusive)
		UnificationActivateEffectValue int `json:"unificationActivateEffectValue"`
		// condition for certain score up effect to be activated, only if the team contains no other than members belonging to the band id
		UnificationActivateConditionBandId int `json:"unificationActivateConditionBandId"`
		// condition for certain score up effect to be activated, only if the team contains no other than cards that belong to the attribute type
		UnificationActivateConditionType AttributeType `json:"unificationActivateConditionType"`
		// `score` for score up without any condition, `judge` for judgement up without any condition, `score_over_life` for score up only if life is above certain value, `score_under_life` for score up only if life is below certain value,
		//
		// `damage` for no damage will be taken during the skill activation, `score_continued_note_judge` for score up until encounter a note judge below certain standard, `score_only_perfect` for score up only when hit a perfect note,
		//
		// `never_die` for taken damage but life will never reach 0, `score_rate_up_with_perfect` for score bonus value increase with every perfect note(0.5% each, up to 150%), `score_under_great_half` for score halved if hit a great note or lower
		ActivateEffectTypes map[SkillEffectType]SkillActivationEffectTypesValue `json:"activateEffectTypes"`
	} `json:"activationEffect"`
	OnceEffect OnceEffect `json:"onceEffect"`
}

type SkillActivationEffectTypesValue struct {
	// value for score up.
	// This is a slice of pointers to int, allowing for nil values to represent missing data.
	ActivateEffectValue []*int `json:"activateEffectValue"`
	// `rate` for score up, `real_value` for judgement up
	ActivateEffectValueType string `json:"activateEffectValueType"`
	// certain judgement standard for score up
	ActivateCondition Judgement `json:"activateCondition"`
	// critical life value for score up, check if `score_over_life` or `score_under_life` to determine if the value is a minimum or maximum threshold
	ActivateConditionLife int `json:"activateConditionLife"`
}

type OnceEffect struct {
	// `life` for life up
	OnceEffectType string `json:"onceEffectType"`
	// `real_value` for give life up value straight forward
	OnceEffectValueType string `json:"onceEffectValueType"`
	// critical life value for life up
	OnceEffectConditionLife int `json:"onceEffectConditionLife"`
	// `under_life` for life up only if life is below certain value
	OnceEffectConditionLifeType string `json:"onceEffectConditionLifeType"`
	// life up value for each level
	OnceEffectValue []int `json:"onceEffectValue"`
}

type SkillsMap map[string]Skills

type Judgement string

func (j Judgement) String() string {
	return string(j)
}

const (
	JudgementPerfect Judgement = "perfect"
	JudgementGreat   Judgement = "great"
	JudgementGood    Judgement = "good"
	JudgementBad     Judgement = "bad"
	JudgementMiss    Judgement = "miss"
	// JudgementNone represents the absence of a judgement condition. It is common for `never_die` or `damage`.
	JudgementNone Judgement = "none"
)

func (j *Judgement) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	s = strings.ToLower(s)
	switch s {
	case "perfect", "great", "good", "bad", "miss", "none":
		*j = Judgement(s)
	default:
		return fmt.Errorf("invalid Judgement value: %s", s)
	}
	return nil
}

func (j Judgement) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(j))
}

type SkillEffectType string

const (
	SkillEffectTypeScoreUp                 SkillEffectType = "score"
	SkillEffectTypeJudgeUp                 SkillEffectType = "judge"
	SkillEffectTypeScoreOverLife           SkillEffectType = "score_over_life"
	SkillEffectTypeScoreUnderLife          SkillEffectType = "score_under_life"
	SkillEffectTypeDamage                  SkillEffectType = "damage"
	SkillEffectTypeScoreContinuedNoteJudge SkillEffectType = "score_continued_note_judge"
	SkillEffectTypeScoreOnlyPerfect        SkillEffectType = "score_only_perfect"
	SkillEffectTypeNeverDie                SkillEffectType = "never_die"
	SkillEffectTypeScoreRateUpWithPerfect  SkillEffectType = "score_rate_up_with_perfect"
	SkillEffectTypeScoreUnderGreatHalf     SkillEffectType = "score_under_great_half"
)

func (s SkillEffectType) String() string {
	return string(s)
}

func (s *SkillEffectType) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	str = strings.ToLower(str)
	switch str {
	case "score", "judge", "score_over_life", "score_under_life", "damage", "score_continued_note_judge", "score_only_perfect", "never_die", "score_rate_up_with_perfect", "score_under_great_half":
		*s = SkillEffectType(str)
	default:
		return fmt.Errorf("invalid SkillEffectType value: %s", str)
	}
	return nil
}

func (s SkillEffectType) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// GetSkill retrieves the Skills struct for the Cards struct. It returns an error if the skill ID is not found in the SkillsMap.
func (c *Cards) GetSkill(ctx context.Context) (*Skills, error) {
	return getSkill(ctx, c.api, strconv.Itoa(c.SkillID))
}

// GetSkill retrieves the Skills struct for the Card struct. It returns an error if the skill ID is not found in the SkillsMap.
func (c *Card) GetSkill(ctx context.Context) (*Skills, error) {
	return getSkill(ctx, c.api, strconv.Itoa(c.SkillID))
}

func (a *Api) fetchSkills(ctx context.Context) (SkillsMap, error) {
	resp, err := a.do(ctx, http.MethodGet, skillsURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch skills: HTTP %d", resp.StatusCode)
	}
	var skills SkillsMap
	if err := json.UnmarshalRead(resp.Body, &skills); err != nil {
		return nil, err
	}
	return skills, nil
}

func getSkill(ctx context.Context, api *Api, skillId string) (*Skills, error) {
	skills, err := api.fetchSkills(ctx)
	if err != nil {
		return nil, err
	}
	skill, ok := skills[skillId]
	if !ok {
		return nil, fmt.Errorf("skill %q not found", skillId)
	}
	skill.api = api
	return &skill, nil
}

// IsAvailable checks if the skill is available in the given region. It returns true if the skill has a non-empty description for the specified region, indicating that it is available.
//
// It is recommended to use this method before calling GetDescription or GetSimpleDescription to ensure that the skill is available in the desired region.
func (s *Skills) IsAvailable(region Region) bool {
	return s.GetDescription(region) != ""
}

// GetDescription returns the description of the skill for the given region. If the skill is not available in the specified region, it returns an empty string.
//
// Be aware that the string returned may contain placeholders (e.g., "{0}") that need to be replaced with actual values, such as the skill duration. Use GetDescriptionFull to get the full description with placeholders replaced.
func (s *Skills) GetDescription(region Region) string {
	return s.Description[region.Idx()]
}

// GetSimpleDescription returns the simple description of the skill for the given region. If the skill is not available in the specified region, it returns an empty string.
func (s *Skills) GetSimpleDescription(region Region) string {
	return s.SimpleDescription[region.Idx()]
}

// GetDuration returns the duration values of the skill for each level. The returned slice contains the duration values in seconds, corresponding to each level of the skill.
func (s *Skills) GetDuration() []time.Duration {
	durations := make([]time.Duration, len(s.Duration))
	for i, d := range s.Duration {
		durations[i] = d.Duration
	}
	return durations
}

// GetDescriptionFull returns the full description of the skill, replacing the {0} placeholder with the duration value for the given level.
//
// The level parameter should be between 1 and the length of the Duration slice. If the level is out of range, it will return the description without replacing the placeholder.
func (s *Skills) GetDescriptionFull(region Region, level int) string {
	desc := s.GetDescription(region)
	durations := s.GetDuration()
	duration := strings.TrimSuffix(fmt.Sprintf("%.1f", durations[level-1].Seconds()), ".0")
	onceEffect := s.GetOnceEffect()
	if onceEffect.OnceEffectValue != nil && len(onceEffect.OnceEffectValue) >= level {
		desc = strings.ReplaceAll(desc, "{0}", strconv.Itoa(onceEffect.OnceEffectValue[level-1]))
		desc = strings.ReplaceAll(desc, "{1}", duration)
	} else {
		desc = strings.ReplaceAll(desc, "{0}", duration)
	}
	return desc
}

// GetOnceEffect returns the OnceEffect struct for the skill, which contains information about the one-time effect of the skill, including its type, value type, and values.
//
// Be aware that the OnceEffect may not be applicable to all skills, and its values may vary depending on the skill's configuration.
func (s *Skills) GetOnceEffect() OnceEffect {
	return s.OnceEffect
}

// MaxLevel returns the maximum level of the skill, which is determined by the length of the Duration slice. It indicates how many levels the skill has, and can be used to validate level inputs when retrieving descriptions or durations.
//
// For most cases, the maximum level will be 5, but it may vary depending on the skill's configuration.
func (s *Skills) MaxLevel() int {
	return len(s.Duration)
}

// GetSkills retrieves the SkillsMap from the API, which contains all the skills available in the game. It returns an error if the request fails or if the response cannot be parsed.
func (a *Api) GetSkills(ctx context.Context) (SkillsMap, error) {
	return a.fetchSkills(ctx)
}

// GetSkill retrieves the Skills struct for the given skill ID from the SkillsMap. It returns an error if the skill ID is not found in the map.
func (s *SkillsMap) GetSkill(skillId string) (*Skills, error) {
	skill, ok := (*s)[skillId]
	if !ok {
		return nil, fmt.Errorf("skill %q not found", skillId)
	}
	return &skill, nil
}
