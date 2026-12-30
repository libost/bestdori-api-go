package api

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Songs struct {
	id   string
	api  *Api
	etag string
	// `normal` for og, `anime` for covers and `tie-up` for extras
	Tag         SongTag                        `json:"tag"`
	BandID      int                            `json:"bandId"`
	JacketImage []string                       `json:"jacketImage"`
	MusicTitle  []string                       `json:"musicTitle"`
	PublishedAt []Timestamp                    `json:"publishedAt"`
	ClosedAt    []Timestamp                    `json:"closedAt"`
	Difficulty  map[string]SongsDifficultyData `json:"difficulty"`
}

type SongsDifficultyData struct {
	PlayLevel   int         `json:"playLevel"`
	PublishedAt []Timestamp `json:"publishedAt"`
}

type SongsMap map[string]Songs

type Song struct {
	id           string
	api          *Api
	BgmID        string                    `json:"bgmId"`
	BgmFile      string                    `json:"bgmFile"`
	Tag          SongTag                   `json:"tag"`
	BandID       int                       `json:"bandId"`
	Achievements []SongAchievementsData    `json:"achievements"`
	JacketImage  []string                  `json:"jacketImage"`
	Seq          int                       `json:"seq"`
	MusicTitle   []string                  `json:"musicTitle"`
	Ruby         []string                  `json:"ruby"`
	Phonetic     []string                  `json:"phonetic"`
	Lyricist     []string                  `json:"lyricist"`
	Composer     []string                  `json:"composer"`
	Arranger     []string                  `json:"arranger"`
	HowToGet     []string                  `json:"howToGet"`
	PublishedAt  []Timestamp               `json:"publishedAt"`
	ClosedAt     []Timestamp               `json:"closedAt"`
	Description  []string                  `json:"description"`
	Difficulty   map[string]SongDifficulty `json:"difficulty"`
	Length       Timeduration              `json:"length"`
	Notes        map[string]int            `json:"notes"`
	Bpm          map[string]SongBpm        `json:"bpm"`
}

type SongAchievementsData struct {
	MusicID         int    `json:"musicId"`
	AchievementType string `json:"achievementType"`
	RewardType      string `json:"rewardType"`
	Quantity        int    `json:"quantity"`
}

type SongDifficulty struct {
	PlayLevel         int                                        `json:"playLevel"`
	MultiLiveScoreMap map[string]SongDifficultyMultiLiveScoreMap `json:"multiLiveScoreMap"`
	NotesQuantity     int                                        `json:"notesQuantity"`
	ScoreC            int                                        `json:"scoreC"`
	ScoreB            int                                        `json:"scoreB"`
	ScoreA            int                                        `json:"scoreA"`
	ScoreS            int                                        `json:"scoreS"`
	ScoreSS           int                                        `json:"scoreSS"`
	PublishedAt       []Timestamp                                `json:"publishedAt"`
}

type SongDifficultyMultiLiveScoreMap struct {
	MusicID                 int    `json:"musicId"`
	MusicDifficulty         string `json:"musicDifficulty"`
	MusicLiveDifficultyID   int    `json:"musicLiveDifficultyId"`
	ScoreS                  int    `json:"scoreS"`
	ScoreA                  int    `json:"scoreA"`
	ScoreB                  int    `json:"scoreB"`
	ScoreC                  int    `json:"scoreC"`
	MultiLiveDifficultyType string `json:"multiLiveDifficultyType"`
	ScoreSS                 int    `json:"scoreSS"`
	ScoreSSS                int    `json:"scoreSSS"`
}

type SongBpm []struct {
	Bpm   int     `json:"bpm"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type SongTag string

const (
	SongTagNormal SongTag = "normal" // original songs
	SongTagAnime  SongTag = "anime"  // cover songs
	SongTagTieUp  SongTag = "tie_up" // extra songs
)

func (s SongTag) String() string {
	return string(s)
}

func (s *SongTag) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	str = strings.ToLower(str)
	switch str {
	case "normal", "anime", "tie_up":
		*s = SongTag(str)
	default:
		return fmt.Errorf("invalid SongTag value: %s", str)
	}
	return nil
}

func (s SongTag) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// InitSongs initializes the SongsMap by fetching the song data from the API. It returns a pointer to the SongsMap and an error if any occurs during the API request or JSON unmarshalling.
func (a *Api) InitSongs(ctx context.Context) (*SongsMap, error) {
	resp, err := a.do(ctx, http.MethodGet, songsURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var songs SongsMap
	if err = json.UnmarshalRead(resp.Body, &songs); err != nil {
		return nil, err
	}
	for id, song := range songs {
		song.id = id
		song.api = a
		song.etag = resp.Header.Get("ETag")
		songs[id] = song
	}
	return &songs, nil
}

// UpdateSongs updates the SongsMap with the latest data from the API. It uses the ETag header to check if the data has changed since the last update. If the data has not changed, it does nothing. If the data has changed, it updates the SongsMap with the new data and initializes the api field for each song in the map.
func (s *SongsMap) UpdateSongs(ctx context.Context) error {
	var etag string
	var api *Api
	for _, song := range *s {
		etag = song.etag
		if etag == "" {
			continue
		}
		api = song.api
		if api == nil {
			continue
		}
		break
	}
	resp, err := api.do(ctx, http.MethodGet, songsURL, etag, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil
	}
	var songs SongsMap
	if err = json.UnmarshalRead(resp.Body, &songs); err != nil {
		return err
	}
	for id, song := range songs {
		song.id = id
		song.api = api
		song.etag = resp.Header.Get("ETag")
		songs[id] = song
	}
	maps.Copy(*s, songs)
	return nil
}

type SongTitleMap struct {
	Id     string
	Titles []string
}

// GetSongTitleMap retrieves the song titles for all songs in the SongsMap. It returns a slice of SongTitleMap, where each element contains the song ID and its corresponding titles.
func (s *SongsMap) GetSongTitleMap() []SongTitleMap {
	titles := make([]SongTitleMap, 0, len(*s))
	for id, song := range *s {
		titles = append(titles, SongTitleMap{
			Id:     id,
			Titles: song.MusicTitle,
		})
	}
	return titles
}

// GetSongs retrieves the Song struct for the SongsMap struct. It returns an error if the song ID is not found in the SongsMap.
func (r *RecentSongs) GetSong(ctx context.Context) (*Song, error) {
	return r.api.GetSong(ctx, r.id)
}

// GetSongs retrieves the Song struct for the given song ID. It returns an error if the song ID is not found in the SongsMap.
//
// Be aware that the Songs struct that is returned is a summary of the song data, and does not include all the details that can be found in the Song struct.
func (s *SongsMap) GetSong(songId string) (*Songs, error) {
	song, ok := (*s)[songId]
	if !ok {
		return nil, fmt.Errorf("song %q not found", songId)
	}
	song.api = (*s)[songId].api
	song.id = songId
	return &song, nil
}

// GetSongs retrieves the Song struct for the given song ID. It returns an error if the song ID is not found in the SongsMap.
func (a *Api) GetSong(ctx context.Context, songId string) (*Song, error) {
	url := "https://bestdori.com/api/songs/" + songId + ".json"
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var song Song
	if err = json.UnmarshalRead(resp.Body, &song); err != nil {
		return nil, err
	}
	song.id = songId
	song.api = a
	return &song, nil
}

// GetSongs retrieves the Song struct for the Songs struct. It returns an error if any error occurs.
func (s *Songs) GetSong(ctx context.Context) (*Song, error) {
	return s.api.GetSong(ctx, s.id)
}

// GetType returns the type of the song, which can be "normal" for original songs, "anime" for cover songs, or "tie-up" for extra songs.
func (s *Songs) GetType() SongTag {
	return s.Tag
}

// GetType returns the type of the song, which can be "normal" for original songs, "anime" for cover songs, or "tie-up" for extra songs.
func (s *Song) GetType() SongTag {
	return s.Tag
}

// IsAvailable checks if the song is available in the given region. It returns true if the song has been published in the specified region.
//
// Be aware that even if a song is available, it may not be playable due to being closed in that region. Use IsPlayable to check if the song is both available and playable.
//
// This function is useful for determining if a song can be accessed in a specific region, but it does not guarantee that the song can be played. For checking playability, refer to the IsPlayable method.
func (s *Songs) IsAvailable(region Region) bool {
	return !s.PublishedAt[region.Idx()].IsZero()
}

// IsAvailable checks if the song is available in the given region. It returns true if the song has been published in the specified region.
//
// Be aware that even if a song is available, it may not be playable due to being closed in that region. Use IsPlayable to check if the song is both available and playable.
//
// This function is useful for determining if a song can be accessed in a specific region, but it does not guarantee that the song can be played. For checking playability, refer to the IsPlayable method.
func (s *Song) IsAvailable(region Region) bool {
	return !s.PublishedAt[region.Idx()].IsZero()
}

// IsPlayable checks if the song is playable in the given region. It returns true if the song is available and has not been closed in that region.
func (s *Songs) IsPlayable(region Region) bool {
	if !s.IsAvailable(region) {
		return false
	}
	now := time.Now()
	if !s.ClosedAt[region.Idx()].IsZero() && s.ClosedAt[region.Idx()].Before(now) {
		return false
	}
	return true
}

// IsPlayable checks if the song is playable in the given region. It returns true if the song is available and has not been closed in that region.
func (s *Song) IsPlayable(region Region) bool {
	if !s.IsAvailable(region) {
		return false
	}
	now := time.Now()
	if !s.ClosedAt[region.Idx()].IsZero() && s.ClosedAt[region.Idx()].Before(now) {
		return false
	}
	return true
}

// GetTitle returns the title of the song for the given region.
func (s *Songs) GetTitle(region Region) string {
	return s.MusicTitle[region.Idx()]
}

// GetTitle returns the title of the song for the given region.
func (s *Song) GetTitle(region Region) string {
	return s.MusicTitle[region.Idx()]
}

// GetPublishTime returns the publish time of the song for the given region.
func (s *Songs) GetPublishTime(region Region) time.Time {
	return s.PublishedAt[region.Idx()].Time
}

// GetPublishTime returns the publish time of the song for the given region.
func (s *Song) GetPublishTime(region Region) time.Time {
	return s.PublishedAt[region.Idx()].Time
}

// GetCloseTime returns the close time of the song for the given region.
//
// It is not recommended to show the CloseTime to the user if the time is bigger than common sense.
func (s *Songs) GetCloseTime(region Region) time.Time {
	return s.ClosedAt[region.Idx()].Time
}

// GetCloseTime returns the close time of the song for the given region.
//
// It is not recommended to show the CloseTime to the user if the time is bigger than common sense.
func (s *Song) GetCloseTime(region Region) time.Time {
	return s.ClosedAt[region.Idx()].Time
}

// GetCoverImageURL returns the URL of the song cover images for the specified region.
func (s *Songs) GetCoverImageURL(region Region, thumbnailType SongThumbnailType) string {
	return getJacket(s.id, s.JacketImage[0], region.String(), thumbnailType)
}

// GetCoverImageURL returns the URL of the song cover images for the specified region.
func (s *Song) GetCoverImageURL(region Region, thumbnailType SongThumbnailType) string {
	return getJacket(s.id, s.JacketImage[0], region.String(), thumbnailType)
}

// GetCoverImageFile retrieves the song cover image file for the specified region and thumbnail type. It returns the image data as a byte slice and an error if any occurs during the API request or reading the response body.
//
// The format of the song cover image is PNG.
func (s *Songs) GetCoverImageFile(ctx context.Context, region Region, thumbnailType SongThumbnailType) ([]byte, error) {
	url := s.GetCoverImageURL(region, thumbnailType)
	if url == "" {
		return nil, fmt.Errorf("invalid cover image URL for song %q in region %q", s.id, region.String())
	}
	resp, err := s.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetCoverImageFile retrieves the song cover image file for the specified region and thumbnail type. It returns the image data as a byte slice and an error if any occurs during the API request or reading the response body.
//
// The format of the song cover image is PNG.
func (s *Song) GetCoverImageFile(ctx context.Context, region Region, thumbnailType SongThumbnailType) ([]byte, error) {
	url := s.GetCoverImageURL(region, thumbnailType)
	if url == "" {
		return nil, fmt.Errorf("invalid cover image URL for song %q in region %q", s.id, region.String())
	}
	resp, err := s.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func getJacket(songId, musicJacket, region string, thumbnailType SongThumbnailType) string {
	songIdInt, err := strconv.Atoi(songId)
	if err != nil {
		return ""
	}
	musicJacketPack := ceilTo10(songIdInt)
	jacketURL := fmt.Sprintf("https://bestdori.com/assets/%s/musicjacket/musicjacket%d_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket%d-%s-jacket.png", region, musicJacketPack, musicJacketPack, musicJacket)
	thumbURL := fmt.Sprintf("https://bestdori.com/assets/%s/musicjacket/musicjacket%d_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket%d-%s-thumb.png", region, musicJacketPack, musicJacketPack, musicJacket)
	if thumbnailType == SongThumbnailTypeJacket {
		return jacketURL
	}
	if thumbnailType == SongThumbnailTypeBanner {
		return thumbURL
	}
	return ""
}

func ceilTo10(n int) int {
	return (n + 9) / 10 * 10
}

// HasSpecialDifficulty checks if the song has a special difficulty (difficulty 4) available in the given region.
func (s *Songs) HasSpecialDifficulty(region Region) bool {
	if len(s.Difficulty) < 5 {
		return false
	}
	if s.Difficulty["4"].PublishedAt[region.Idx()].IsZero() {
		return false
	}
	return true
}

// HasSpecialDifficulty checks if the song has a special difficulty (difficulty 4) available in the given region.
func (s *Song) HasSpecialDifficulty(region Region) bool {
	if len(s.Difficulty) < 5 {
		return false
	}
	if s.Difficulty["4"].PublishedAt[region.Idx()].IsZero() {
		return false
	}
	return true
}

// GetDifficulties retrieves the play levels of the available difficulties for the song in the given region. It returns a slice of integers representing the play levels of the difficulties.
func (s *Songs) GetDifficulties(region Region) []int {
	var difficulties []int
	idx := []string{"0", "1", "2", "3"}
	if s.HasSpecialDifficulty(region) {
		idx = append(idx, "4")
	}
	for _, i := range idx {
		difficulty, ok := s.Difficulty[i]
		if !ok {
			return nil
		}
		difficulties = append(difficulties, difficulty.PlayLevel)
	}
	return difficulties
}

// GetDifficulties retrieves the play levels of the available difficulties for the song in the given region. It returns a slice of integers representing the play levels of the difficulties.
func (s *Song) GetDifficulties(region Region) []int {
	var difficulties []int
	idx := []string{"0", "1", "2", "3"}
	if s.HasSpecialDifficulty(region) {
		idx = append(idx, "4")
	}
	for _, i := range idx {
		difficulty, ok := s.Difficulty[i]
		if !ok {
			return nil
		}
		difficulties = append(difficulties, difficulty.PlayLevel)
	}
	return difficulties
}

// GetDuration returns the duration of the song as a time.Duration value.
func (s *Song) GetDuration() time.Duration {
	return s.Length.Duration
}

// GetSongURL returns the URL of the song's audio file for the specified region. The URL points to the MP3 file of the song.
func (s *Song) GetSongURL(region Region) string {
	return fmt.Sprintf("https://bestdori.com/assets/%s/sound/bgm%s_rip/bgm%s.mp3", region.String(), s.id, s.id)
}

// GetSongURL returns the URL of the song's audio file for the specified region. The URL points to the MP3 file of the song.
func (s *Songs) GetSongURL(region Region) string {
	return fmt.Sprintf("https://bestdori.com/assets/%s/sound/bgm%s_rip/bgm%s.mp3", region.String(), s.id, s.id)
}

// GetSongFile retrieves the song's audio file for the specified region. It returns the audio data as a byte slice and an error if any occurs during the API request or reading the response body.
//
// The format of the song's audio file is MP3.
func (s *Song) GetSongFile(ctx context.Context, region Region) ([]byte, error) {
	url := s.GetSongURL(region)
	return getSongFile(ctx, s.api, url)
}

// GetSongFile retrieves the song's audio file for the specified region. It returns the audio data as a byte slice and an error if any occurs during the API request or reading the response body.
//
// The format of the song's audio file is MP3.
func (s *Songs) GetSongFile(ctx context.Context, region Region) ([]byte, error) {
	url := s.GetSongURL(region)
	return getSongFile(ctx, s.api, url)
}

func getSongFile(ctx context.Context, api *Api, url string) ([]byte, error) {
	resp, err := api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// GetNotesCounts retrieves the counts of notes for each difficulty level of the song in the given region. It returns a slice of integers representing the counts of notes for each difficulty level.
func (s *Song) GetNotesCounts(region Region) []int {
	idx := []string{"0", "1", "2", "3"}
	if s.HasSpecialDifficulty(region) {
		idx = append(idx, "4")
	}
	counts := make([]int, 0, len(idx))
	for _, i := range idx {
		counts = append(counts, s.Notes[i])
	}
	return counts
}

// GetLyricist returns the lyricist's name localized for the given region.
func (s *Song) GetLyricist(region Region) string {
	return s.Lyricist[region.Idx()]
}

// GetComposer returns the composer's name localized for the given region.
func (s *Song) GetComposer(region Region) string {
	return s.Composer[region.Idx()]
}

// GetArranger returns the arranger's name localized for the given region.
func (s *Song) GetArranger(region Region) string {
	return s.Arranger[region.Idx()]
}

// GetHowToGet returns the information on how to obtain the song localized for the given region.
func (s *Song) GetHowToGet(region Region) string {
	return s.HowToGet[region.Idx()]
}

// GetDescription returns the description of the song localized for the given region.
func (s *Song) GetDescription(region Region) string {
	if len(s.Description) <= region.Idx() {
		return ""
	}
	if s.Description[region.Idx()] == "" {
		return ""
	}
	return s.Description[region.Idx()]
}

// GetBPM retrieves the BPM (Beats Per Minute) of the song. It returns the first non-zero BPM value found in the song's BPM data. If no non-zero BPM is found, it returns 0.
func (s *Song) GetBPM() int {
	for _, bpm := range s.Bpm {
		if bpm[0].Bpm != 0 {
			return bpm[0].Bpm
		}
	}
	return 0
}

type SongChart []SongChartSingle

type SongChartSingle struct {
	// Type can be "BPM", "System", "Long", "Single", "Directional", or "Slide".
	Type string `json:"type"`
	// Bpm is the song's BPM, only present if Type is "BPM"
	Bpm int `json:"bpm,omitempty"`
	// Data is the song's file or fever sound effect, only present if Type is "System"
	Data string `json:"data,omitempty"`
	// Lane is the lane of the note, only present if Type is "Single" or "Directional".
	Lane float64 `json:"lane"`
	// Direction is the direction of the note, only present if Type is "Directional".
	Direction string `json:"direction,omitempty"`
	// Connections is how the long note or slide note is connected, only present if Type is "Long" or "Slide"
	Connections []SongChartConnection `json:"connections,omitzero"`
	// Beat is the beat of the note, only present if Type is "Single" or "Directional".
	Beat float64 `json:"beat,omitempty"`
	// Flick is whether the note is a flick note, only present if Type is "Single"
	Flick bool `json:"flick,omitempty"`
	// Skill is whether the note is a skill note, only present if Type is "Single"
	Skill bool `json:"skill,omitempty"`
}

type SongChartConnection struct {
	// Lane is the lane of the note
	Lane float64 `json:"lane"`
	// Beat is the beat of the note
	Beat float64 `json:"beat"`
	// Flick is whether the note is a flick note, it is only present if true, and is omitted if false
	Flick bool `json:"flick,omitempty"`
	// Skill is whether the note is a skill note, it is only present if true, and is omitted if false
	Skill bool `json:"skill,omitempty"`
	// Hidden is whether the note is hidden, it is only present if true, and is omitted if false
	Hidden bool `json:"hidden,omitempty"`
}

// GetChart retrieves the chart data for the song at the specified difficulty level. It returns a SongChart, which is a slice of SongChartSingle, and an error if any occurs during the API request or JSON unmarshalling.
//
// Always check if the song has special difficulty before calling this function with DifficultySpecial, as it may not be available for all songs.
func (s *Song) GetChart(ctx context.Context, difficulty Difficulty) (SongChart, error) {
	return getChart(ctx, s.api, s.id, difficulty)
}

// GetChart retrieves the chart data for the songs at the specified difficulty level. It returns a SongChart, which is a slice of SongChartSingle, and an error if any occurs during the API request or JSON unmarshalling.
//
// Always check if the songs have special difficulty before calling this function with DifficultySpecial, as it may not be available for all songs.
func (s *Songs) GetChart(ctx context.Context, difficulty Difficulty) (SongChart, error) {
	return getChart(ctx, s.api, s.id, difficulty)
}

func getChart(ctx context.Context, api *Api, songId string, difficulty Difficulty) (SongChart, error) {
	url := fmt.Sprintf("https://bestdori.com/api/charts/%s/%s.json", songId, difficulty.String())
	resp, err := api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var chart SongChart
	if err = json.UnmarshalRead(resp.Body, &chart); err != nil {
		return nil, err
	}
	slices.SortStableFunc(chart, func(a, b SongChartSingle) int {
		if a.Type == "BPM" {
			if b.Type == "Single" {
				if a.Beat == b.Beat {
					return -1
				}
				return cmp.Compare(a.Beat, b.Beat)
			}
			if b.Type == "Slide" || b.Type == "Long" {
				if a.Beat == b.Connections[0].Beat {
					return -1
				}
				return cmp.Compare(a.Beat, b.Connections[0].Beat)
			}
		}
		if b.Type == "BPM" {
			if a.Type == "Single" {
				if a.Beat == b.Beat {
					return 1
				}
				return cmp.Compare(a.Beat, b.Beat)
			}
			if a.Type == "Slide" || a.Type == "Long" {
				if a.Connections[0].Beat == b.Beat {
					return 1
				}
				return cmp.Compare(a.Connections[0].Beat, b.Beat)
			}
		}
		if a.Type == "System" {
			if b.Type == "Single" {
				if a.Beat == b.Beat {
					return -1
				}
				return cmp.Compare(a.Beat, b.Beat)
			}
			if b.Type == "Slide" || b.Type == "Long" {
				if a.Beat == b.Connections[0].Beat {
					return -1
				}
				return cmp.Compare(a.Beat, b.Connections[0].Beat)
			}
		}
		if b.Type == "System" {
			if a.Type == "Single" {
				if a.Beat == b.Beat {
					return 1
				}
				return cmp.Compare(a.Beat, b.Beat)
			}
			if a.Type == "Slide" || a.Type == "Long" {
				if a.Connections[0].Beat == b.Beat {
					return 1
				}
				return cmp.Compare(a.Connections[0].Beat, b.Beat)
			}
		}
		if a.Type == "Single" {
			if b.Type == "Slide" || b.Type == "Long" {
				return cmp.Compare(a.Beat, b.Connections[0].Beat)
			}
			if b.Type == "Single" {
				return cmp.Compare(a.Beat, b.Beat)
			}
		}
		if b.Type == "Single" {
			if a.Type == "Slide" || a.Type == "Long" {
				return cmp.Compare(a.Connections[0].Beat, b.Beat)
			}
			if a.Type == "Single" {
				return cmp.Compare(a.Beat, b.Beat)
			}
		}
		return cmp.Compare(a.Beat, b.Beat)
	})
	return chart, nil
}

type TimedChart []TimedChartSingle

type TimedChartSingle struct {
	// Type can be "Single" or "Slide" or "Fever_Start" or "Fever_End"
	Type string `json:"type"`
	// Lane is the lane of the note
	Lane float64 `json:"lane"`
	// Time is the time of the note in milliseconds
	Time int64 `json:"time"`
	// Connections is how the long note or slide note is connected, only present if Type is "Slide"
	Connections []TimedChartConnection `json:"connections,omitempty"`
	// Flick is whether the note is a flick note, only present if Type is "Single"
	Flick bool `json:"flick,omitempty"`
	// Skill is whether the note is a skill note, only present if Type is "Single"
	Skill bool `json:"skill,omitempty"`
}

type TimedChartConnection struct {
	// Lane is the lane of the note
	Lane float64 `json:"lane"`
	// Time is the time of the note in milliseconds
	Time int64 `json:"time"`
	// Flick is whether the note is a flick note, it is only present if true, and is omitted if false
	Flick bool `json:"flick,omitempty"`
	// Skill is whether the note is a skill note, it is only present if true, and is omitted if false
	Skill bool `json:"skill,omitempty"`
	// Hidden is whether the note is hidden, it is only present if true, and is omitted if false
	Hidden bool `json:"hidden,omitempty"`
}

// ConvertToTimedChart converts the SongChart to a TimedChart by calculating the time of each note based on the BPM and beat information. It returns a TimedChart, which is a slice of TimedChartSingle, representing the notes with their corresponding times in milliseconds.
//
// Be aware that the type "Slide" and "Long" are unified into "Slide" in the TimedChart, and the connections of the notes are preserved. The "Fever_Start" and "Fever_End" events are also included in the TimedChart, under the "Fever_Start" and "Fever_End" types.
func (s *SongChart) ConvertToTimedChart() *TimedChart {
	type tempo struct {
		beat, milliseconds float64
		bpm                int
	}
	var tempos []tempo
	for _, note := range *s {
		if note.Type == "BPM" && note.Bpm > 0 {
			tempos = append(tempos, tempo{beat: note.Beat, bpm: note.Bpm})
		}
	}
	if len(tempos) == 0 {
		return nil
	}
	slices.SortStableFunc(tempos, func(a, b tempo) int {
		return cmp.Compare(a.beat, b.beat)
	})
	// Integrate elapsed time across tempo changes before converting individual notes.
	tempos[0].milliseconds = tempos[0].beat * 60000 / float64(tempos[0].bpm)
	for i := 1; i < len(tempos); i++ {
		prev := tempos[i-1]
		tempos[i].milliseconds = prev.milliseconds + (tempos[i].beat-prev.beat)*60000/float64(prev.bpm)
	}
	timeAt := func(beat float64) int64 {
		i, _ := slices.BinarySearchFunc(tempos, tempo{beat: beat}, func(a, b tempo) int {
			return cmp.Compare(a.beat, b.beat)
		})
		t := tempos[max(0, i-1)]
		return int64(t.milliseconds + (beat-t.beat)*60000/float64(t.bpm))
	}
	var timedChart TimedChart
	for _, note := range *s {
		if note.Type == "Single" {
			timedChart = append(timedChart, TimedChartSingle{
				Type:  "Single",
				Lane:  note.Lane,
				Time:  timeAt(note.Beat),
				Flick: note.Flick,
				Skill: note.Skill,
			})
		}
		if note.Type == "Slide" || note.Type == "Long" {
			var connections []TimedChartConnection
			for _, conn := range note.Connections {
				connections = append(connections, TimedChartConnection{
					Lane:   conn.Lane,
					Time:   timeAt(conn.Beat),
					Flick:  conn.Flick,
					Skill:  conn.Skill,
					Hidden: conn.Hidden,
				})
			}
			timedChart = append(timedChart, TimedChartSingle{
				Type:        "Slide",
				Connections: connections,
			})
		}
		if note.Type == "System" {
			if note.Data == "cmd_fever_start.wav" {
				timedChart = append(timedChart, TimedChartSingle{
					Type: "Fever_Start",
					Time: timeAt(note.Beat),
				})
			}
			if note.Data == "cmd_fever_end.wav" {
				timedChart = append(timedChart, TimedChartSingle{
					Type: "Fever_End",
					Time: timeAt(note.Beat),
				})
			}
		}
	}
	// Sort the timedChart slice based on the time of the notes, with special handling for Slide notes and Fever events.
	slices.SortFunc(timedChart, func(a, b TimedChartSingle) int {
		if a.Type == "Slide" && b.Type != "Slide" {
			return cmp.Compare(a.Connections[0].Time, b.Time)
		}
		if a.Type != "Slide" && b.Type == "Slide" {
			return cmp.Compare(a.Time, b.Connections[0].Time)
		}
		if a.Type == "Slide" && b.Type == "Slide" {
			return cmp.Compare(a.Connections[0].Time, b.Connections[0].Time)
		}
		if a.Type == "Fever_Start" {
			if b.Type == "Slide" {
				// Fever_Start should come before Slide if they have the same time, so we return -1 in that case.
				if b.Connections[0].Time == a.Time {
					return -1
				}
				return cmp.Compare(a.Time, b.Connections[0].Time)
			}
			// Fever_Start should come before other note types if they have the same time, so we return -1 in that case.
			if b.Time == a.Time {
				return -1
			}
		}
		if b.Type == "Fever_Start" {
			if a.Type == "Slide" {
				// Fever_Start should come before Slide if they have the same time, so we return 1 in that case.
				if a.Connections[0].Time == b.Time {
					return 1
				}
				return cmp.Compare(a.Connections[0].Time, b.Time)
			}
			// Fever_Start should come before other note types if they have the same time, so we return 1 in that case.
			if a.Time == b.Time {
				return 1
			}
		}
		if a.Type == "Fever_End" {
			if b.Type == "Slide" {
				// Fever_End should come after Slide if they have the same time, so we return 1 in that case.
				if b.Connections[0].Time == a.Time {
					return 1
				}
				return cmp.Compare(a.Time, b.Connections[0].Time)
			}
			// Fever_End should come after other note types if they have the same time, so we return 1 in that case.
			if b.Time == a.Time {
				return 1
			}
		}
		if b.Type == "Fever_End" {
			if a.Type == "Slide" {
				// Fever_End should come after Slide if they have the same time, so we return -1 in that case.
				if a.Connections[0].Time == b.Time {
					return -1
				}
				return cmp.Compare(a.Connections[0].Time, b.Time)
			}
			// Fever_End should come after other note types if they have the same time, so we return -1 in that case.
			if a.Time == b.Time {
				return -1
			}
		}
		if a.Skill {
			if b.Type == "Slide" {
				// Skill notes should come before Slide notes if they have the same time, so we return -1 in that case.
				if b.Connections[0].Time == a.Time {
					return -1
				}
				return cmp.Compare(a.Time, b.Connections[0].Time)
			}
			// Skill notes should come before other note types if they have the same time, so we return -1 in that case.
			if b.Time == a.Time {
				return -1
			}
		}
		if b.Skill {
			if a.Type == "Slide" {
				// Skill notes should come before Slide notes if they have the same time, so we return 1 in that case.
				if a.Connections[0].Time == b.Time {
					return 1
				}
				return cmp.Compare(a.Connections[0].Time, b.Time)
			}
			// Skill notes should come before other note types if they have the same time, so we return 1 in that case.
			if a.Time == b.Time {
				return 1
			}
		}
		return cmp.Compare(a.Time, b.Time)
	})
	return &timedChart
}

// GetSkillCoveredNotes calculates the number of notes covered by a skill activation in a TimedChart. It takes the skill count and skill duration as input parameters and returns the number of covered notes and the number of notes before the skill activation.
func (t *TimedChart) GetSkillCoveredNotes(skillcount int, skillDuration time.Duration) (int, int) {
	if skillcount <= 0 || skillcount > 6 {
		return 0, 0
	}
	skillCountNow := 0
	skillStartTime := int64(-1)
	for _, note := range *t {
		if note.Skill {
			skillCountNow++
		}
		if note.Type == "Slide" {
			for _, conn := range note.Connections {
				if conn.Skill {
					skillCountNow++
				}
			}
		}
		if skillCountNow == skillcount {
			skillStartTime = note.Time
			break
		}
	}
	if skillStartTime == -1 {
		return 0, 0
	}
	skillEndTime := skillStartTime + skillDuration.Milliseconds()
	coveredNotes := 0
	noteBeforeSkill := 0
	for _, note := range *t {
		if note.Type == "Fever_Start" || note.Type == "Fever_End" {
			continue
		}
		if note.Time >= skillStartTime && note.Time <= skillEndTime {
			coveredNotes++
		}
		if note.Type == "Slide" {
			for _, conn := range note.Connections {
				if conn.Hidden {
					continue
				}
				if conn.Time >= skillStartTime && conn.Time <= skillEndTime {
					coveredNotes++
				}
			}
		}
		if note.Time > skillEndTime {
			break
		}
		if note.Time < skillStartTime {
			noteBeforeSkill++
		}
	}
	return coveredNotes, noteBeforeSkill
}

func comboMod(note int) float64 {
	switch true {
	case note <= 20:
		return 1.0
	case note <= 50:
		return 1.01
	case note <= 100:
		return 1.02
	case note <= 150:
		return 1.03
	case note <= 200:
		return 1.04
	case note <= 250:
		return 1.05
	case note <= 300:
		return 1.06
	case note <= 400:
		return 1.07
	case note <= 500:
		return 1.08
	case note <= 600:
		return 1.09
	case note <= 700:
		return 1.10
	default:
		return 1.11
	}
}

func songModifier(playLevel, notes int) float64 {
	return (3.0 + (float64(playLevel)-5)*0.03) / float64(notes)
}
