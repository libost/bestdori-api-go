package api

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNilCtx               = errors.New("context is nil")                         // ErrNilCtx is returned when a nil context is passed to an API method.
	ErrNoUsernameOrPassword = errors.New("username and password must be provided") // ErrNoUsernameOrPassword is returned when a username or password is not provided for login.
	ErrLoginRequired        = errors.New("login required for this operation")      // ErrLoginRequired is returned when an operation requires the user to be logged in, but the API client is not logged in.
)

const (
	areaItemsURL       = "https://bestdori.com/api/areaItems/main.5.json"
	bandsURL           = "https://bestdori.com/api/bands/all.1.json"
	cardsURL           = "https://bestdori.com/api/cards/all.5.json"
	charactersURL      = "https://bestdori.com/api/characters/all.5.json"
	eventsURL          = "https://bestdori.com/api/events/all.5.json"
	newsURL            = "https://bestdori.com/api/news/dynamic/recent.json"
	skillsURL          = "https://bestdori.com/api/skills/all.10.json"
	gachaURL           = "https://bestdori.com/api/gacha/all.5.json"
	ratesURL           = "https://bestdori.com/api/tracker/rates.json"
	songsURL           = "https://bestdori.com/api/songs/all.5.json"
	comicsURL          = "https://bestdori.com/api/comics/all.5.json"
	songsMetaURL       = "https://bestdori.com/api/songs/meta/all.5.json"
	loginBonusURL      = "https://bestdori.com/api/loginCampaigns/all.5.json"
	missionsURL        = "https://bestdori.com/api/missions/all.5.json"
	costumesURL        = "https://bestdori.com/api/costumes/all.5.json"
	miracleExchangeURL = "https://bestdori.com/api/miracleTicketExchanges/all.5.json"
)

// Tiers for China
var CNTierList = [...]int{
	20, 30, 40, 50, 100, 200, 300, 400, 500, 1000, 1500, 2000, 3000, 4000, 5000, 10000, 15000, 20000, 30000, 40000, 50000, 100000, 150000, 200000, 300000,
}

// Tiers for Japan
var JPTierList = [...]int{
	20, 30, 40, 50, 100, 200, 300, 400, 500, 1000, 2000, 5000, 10000, 20000, 30000, 50000, 70000, 100000, 300000,
}

// Tiers for Taiwan
var TWTierList = [...]int{
	20, 30, 40, 50, 100, 500, 1000, 3000, 5000,
}

// Tiers for International(English)
var ENTierList = [...]int{
	20, 30, 40, 50, 100, 200, 300, 400, 500, 1000, 2000, 2500, 3000, 4000, 5000, 10000,
}

// Tiers for Korea
var KRTierList = [...]int{
	100,
}

type Tier interface {
	Region() Region
	Tiers() []int
}

type Difficulty string

const (
	DifficultyEasy    Difficulty = "easy"
	DifficultyNormal  Difficulty = "normal"
	DifficultyHard    Difficulty = "hard"
	DifficultyExpert  Difficulty = "expert"
	DifficultySpecial Difficulty = "special"
)

func (d Difficulty) String() string {
	return string(d)
}

// Color returns the color associated with the difficulty level.
//
// The color is represented as a hexadecimal string.
func (d Difficulty) Color() string {
	return difficultyColors[d.Idx()]
}

func (d Difficulty) Idx() int {
	return indexHelper(d.String())
}

func (d *Difficulty) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return nil
	}

	var diffStr string
	if err := json.Unmarshal(data, &diffStr); err == nil {
		*d = Difficulty(diffStr)
		return nil
	}
	var number jsontext.Value
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	if number.Kind() != jsontext.KindNumber {
		return fmt.Errorf("api.Difficulty: expected JSON string or number, got %s", number.Kind())
	}
	index, err := strconv.Atoi(number.String())
	if err != nil {
		return err
	}
	switch index {
	case 0:
		*d = DifficultyEasy
	case 1:
		*d = DifficultyNormal
	case 2:
		*d = DifficultyHard
	case 3:
		*d = DifficultyExpert
	case 4:
		*d = DifficultySpecial
	default:
		return fmt.Errorf("api.Difficulty: invalid index %d", index)
	}
	return nil
}

func (d Difficulty) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

var difficultyColors = [...]string{
	"#3076F8", // Easy
	"#188A28", // Normal
	"#D1861A", // Hard
	"#FD2A30", // Expert
	"#F12199", // Special
}

type CardStatus string

const (
	CardStatusNormal        CardStatus = "normal"
	CardStatusAfterTraining CardStatus = "after_training"
)

func (cs CardStatus) String() string {
	return string(cs)
}

type SongThumbnailType string

const (
	// SongThumbnailTypeJacket represents the jacket thumbnail type. It has a higher resolution.
	SongThumbnailTypeJacket SongThumbnailType = "jacket"
	// SongThumbnailTypeBanner represents the banner thumbnail type. It has a lower resolution.
	SongThumbnailTypeBanner SongThumbnailType = "banner"
)

func (stt SongThumbnailType) String() string {
	return string(stt)
}

// Tiers returns the supported ranking tiers for a region.
func (r Region) Tiers() []int {
	switch r {
	case RegionJP:
		return JPTierList[:]
	case RegionEN:
		return ENTierList[:]
	case RegionKR:
		return KRTierList[:]
	case RegionTW:
		return TWTierList[:]
	case RegionCN:
		return CNTierList[:]
	default:
		return nil
	}
}

// Region represents the region of the game.
//
// It can be unmarshaled from a JSON string or number. If the JSON value is a string, it will be converted to the corresponding Region value. If the JSON value is a number, it will be treated as an index into the list of regions.
// However, it can only be marshaled to a JSON string. If you need to marshal it to a number, you can use the Idx() method to get the index of the region.
type Region string

const (
	RegionJP      Region = "jp"      // Represents the Japanese region.
	RegionEN      Region = "en"      // Represents the English (International) region.
	RegionKR      Region = "kr"      // Represents the Korean region. Be aware that the Korean server has been shut down in 2024.
	RegionTW      Region = "tw"      // Represents the Taiwanese region.
	RegionCN      Region = "cn"      // Represents the Chinese region.
	RegionUnknown Region = "unknown" // Represents an unknown region. Only used for error handling and testing. You should NOT use this in production code.
)

func (r Region) String() string {
	return string(r)
}

func (r Region) Idx() int {
	return indexHelper(r.String())
}

func (r *Region) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		*r = ""
		return nil
	}

	var regionStr string
	if err := json.Unmarshal(data, &regionStr); err == nil {
		*r = regionHelper(indexHelper(regionStr))
		return nil
	}
	var number jsontext.Value
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	if number.Kind() != jsontext.KindNumber {
		return fmt.Errorf("api.Region: expected JSON string or number, got %s", number.Kind())
	}
	index, err := strconv.Atoi(number.String())
	if err != nil {
		return err
	}
	*r = regionHelper(index)
	return nil
}

func (r Region) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

// Any is a type that can hold any JSON value, including strings and numbers. It is used to handle fields that can have different types in the JSON data.
type Any string

func (a *Any) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		*a = ""
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*a = Any(str)
		return nil
	}

	var number jsontext.Value
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	if number.Kind() != jsontext.KindNumber {
		return fmt.Errorf("api.Any: expected JSON string or number, got %s", number.Kind())
	}
	*a = Any(number.String())
	return nil
}

// String returns the string representation of the Any value.
func (a Any) String() string {
	return string(a)
}

// Int attempts to convert the Any value to an int. It returns an error if the conversion fails.
func (a Any) Int() (int, error) {
	return strconv.Atoi(string(a))
}

type Timestamp struct {
	time.Time
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		t.Time = time.Time{}
		return nil
	}

	var ms int64
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		if s == "" {
			t.Time = time.Time{}
			return nil
		}
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		ms = v
	} else {
		if err := json.Unmarshal(data, &ms); err != nil {
			return err
		}
	}
	if ms == 0 {
		t.Time = time.Time{}
		return nil
	}
	t.Time = time.UnixMilli(ms).UTC()
	return nil
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return strconv.AppendInt(nil, t.UnixMilli(), 10), nil
}

type Timeduration struct {
	time.Duration
}

func (d *Timeduration) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		d.Duration = 0
		return nil
	}

	var seconds float64
	if err := json.Unmarshal(data, &seconds); err != nil {
		return err
	}
	d.Duration = time.Duration(seconds * float64(time.Second))
	return nil
}

func (d Timeduration) MarshalJSON() ([]byte, error) {
	if d.Duration == 0 {
		return []byte("null"), nil
	}
	seconds := d.Seconds()
	return fmt.Appendf(nil, "%.3f", seconds), nil
}

type BestdoriAPIError struct {
	StatusCode int    `json:"-"`
	Method     string `json:"-"`
	Login      bool   `json:"-"`
	Message    string `json:"message ,omitempty"`
	Err        error  `json:"-"`
}

func (e *BestdoriAPIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("Bestdori API error: status code %d, message: %s, error: %v", e.StatusCode, e.Message, e.Err)
	}
	return fmt.Sprintf("Bestdori API error: status code %d, message: %s", e.StatusCode, e.Message)
}

func (e *BestdoriAPIError) Unwrap() error {
	return e.Err
}

type Api struct {
	client *http.Client
}

// NewApi creates a Bestdori API client.
func NewApi(httpClient *http.Client) *Api {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	} else if httpClient.Timeout <= 1*time.Second {
		httpClient.Timeout = 10 * time.Second
	}
	return &Api{
		client: httpClient,
	}
}

// NewApiWithLogin creates a new Api instance and logs in with the provided username and password.
//
// If the username or password is empty, it returns a ErrNoUsernameOrPassword error. If the login request fails, it returns an error with the status code and response body.
//
// Any functions that require the user to be logged in will be marked as such in their documentation. If the client is not logged in, those functions will return an api.ErrLoginRequired error.
func NewApiWithLogin(ctx context.Context, httpClient *http.Client, username, password string) (*Api, error) {
	api := NewApi(httpClient)
	if username == "" || password == "" {
		return nil, ErrNoUsernameOrPassword
	}
	url := "https://bestdori.com/api/user/login"
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}
	api.client.Jar = jar

	reqBody := map[string]string{
		"username": username,
		"password": password,
	}
	reqBodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	resp, err := api.do(ctx, http.MethodPost, url, "", reqBodyJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("login failed: status code %d, response: %s", resp.StatusCode, string(bodyBytes))
	}
	return api, nil
}

var defaultApi = NewApi(nil)

// do sends an HTTP request with the specified method, URL, ETag, and body. It returns the HTTP response or an error if the request fails.
//
// Pass etag if you want to use the If-None-Match header for caching. Pass body if you want to send a request body (for POST, PUT, etc.).
func (a *Api) do(ctx context.Context, method, requestURL, etag string, body []byte) (*http.Response, error) {
	if a == nil || a.client == nil {
		a = defaultApi
	}
	if ctx == nil {
		return nil, ErrNilCtx
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return a.client.Do(req)
}

// IsLoggedIn checks if the API client is logged in.
//
// It returns nil if the client is logged in, ErrLoginRequired if the client is not logged in, or another error if there was an issue checking the login status.
func (a *Api) IsLoggedIn(ctx context.Context) error {
	if a.client.Jar == nil {
		return ErrLoginRequired
	}
	cookies := a.client.Jar.Cookies(&url.URL{Scheme: "https", Host: "bestdori.com"})
	if len(cookies) == 0 {
		return ErrLoginRequired
	}
	me, err := a.GetMe(ctx)
	if err != nil {
		return err
	}
	if !me.Result {
		if strings.EqualFold("LOGIN_REQUIRED", me.Code) {
			return ErrLoginRequired
		}
		return ErrUnknownLoginErrorCode
	}
	return nil
}

func isValidPNG(ctx context.Context, api *Api, url string) bool {
	resp, err := api.do(ctx, http.MethodHead, url, "", nil)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	return resp.Header.Get("Content-Type") == "image/png"
}

const (
	card1PowerfulFrame = "https://bestdori.com/res/image/card-1-powerful.png"
	card1CoolFrame     = "https://bestdori.com/res/image/card-1-cool.png"
	card1HappyFrame    = "https://bestdori.com/res/image/card-1-happy.png"
	card1PureFrame     = "https://bestdori.com/res/image/card-1-pure.png"
	card2Frame         = "https://bestdori.com/res/image/card-2.png"
	card3Frame         = "https://bestdori.com/res/image/card-3.png"
	card4Frame         = "https://bestdori.com/res/image/card-4.png"
	card5Frame         = "https://bestdori.com/res/image/card-5.png"
)

var cardFrame1 = []string{
	card1PowerfulFrame,
	card1CoolFrame,
	card1HappyFrame,
	card1PureFrame,
}

var cardFrame = []string{
	card2Frame,
	card3Frame,
	card4Frame,
	card5Frame,
}

var bandFrames = [...]string{
	"https://bestdori.com/res/icon/band_1.svg",
	"https://bestdori.com/res/icon/band_2.svg",
	"https://bestdori.com/res/icon/band_3.svg",
	"https://bestdori.com/res/icon/band_4.svg",
	"https://bestdori.com/res/icon/band_5.svg", // 250*250
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"https://bestdori.com/res/icon/band_18.svg", // 18 44*44
	"",
	"",
	"https://bestdori.com/res/icon/band_21.svg", // 21 44*44
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"",
	"https://bestdori.com/res/icon/band_45.svg", // 45
}

const (
	powerfulFrame = "https://bestdori.com/res/icon/powerful.svg"
	coolFrame     = "https://bestdori.com/res/icon/cool.svg"
	happyFrame    = "https://bestdori.com/res/icon/happy.svg"
	pureFrame     = "https://bestdori.com/res/icon/pure.svg"
)

var attributeFrames = [...]string{
	powerfulFrame,
	coolFrame,
	happyFrame,
	pureFrame,
}
