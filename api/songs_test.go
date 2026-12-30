package api

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

func TestGetSongById(t *testing.T) {
	client := NewApi(nil)
	// Initialize songs first
	songs, err := client.InitSongs(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize songs: %v", err)
	}
	if songs == nil {
		t.Fatal("Expected songs, got nil")
	}
	if err = songs.UpdateSongs(t.Context()); err != nil {
		t.Fatalf("Failed to update songs: %v", err)
	}
	sos, err := songs.GetSong("306")
	if err != nil {
		t.Fatalf("Failed to get song by ID: %v", err)
	}
	if sos == nil {
		t.Fatal("Expected song, got nil")
	}
	if !sos.IsAvailable(RegionCN) {
		t.Fatal("Expected song to be available in CN region")
	}
	if !sos.IsPlayable(RegionCN) {
		t.Fatal("Expected song to be playable in CN region")
	}
	if bandlogo, err := sos.GetBandLogoFile(t.Context()); err == nil || bandlogo != nil {
		t.Fatalf("Expected no band logo file for song, got bandlogo: %v, error: %v", bandlogo, err)
	}
	if sos.GetBandLogoURL() != "" {
		t.Fatalf("Expected no band logo URL for song, got '%s'", sos.GetBandLogoURL())
	}
	if bandname, err := sos.GetBandName(t.Context(), RegionCN); bandname != "RAISE A SUILEN×友希那" || err != nil {
		t.Fatalf("Expected band name 'RAISE A SUILEN×友希那' or error is nil, got '%s', error: %v", bandname, err)
	}
	if sos.GetCloseTime(RegionCN).UnixMilli() != 4133908800000 {
		t.Fatalf("Expected close time 4133908800000 for song, got %d", sos.GetCloseTime(RegionCN).UnixMilli())
	}
	if bannerfile, err := sos.GetCoverImageFile(t.Context(), RegionCN, SongThumbnailTypeJacket); err != nil || bannerfile == nil {
		t.Fatalf("Expected cover image file for song, got bannerfile: %v, error: %v", bannerfile, err)
	}
	if sos.GetCoverImageURL(RegionCN, SongThumbnailTypeJacket) != "https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-jacket.png" {
		t.Fatalf("Expected cover image URL 'https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-jacket.png', got '%s'", sos.GetCoverImageURL(RegionCN, SongThumbnailTypeJacket))
	}
	if lowresfile, err := sos.GetCoverImageFile(t.Context(), RegionCN, SongThumbnailTypeBanner); err != nil || lowresfile == nil {
		t.Fatalf("Expected cover image file for song, got lowresfile: %v, error: %v", lowresfile, err)
	}
	if sos.GetCoverImageURL(RegionCN, SongThumbnailTypeBanner) != "https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-thumb.png" {
		t.Fatalf("Expected cover image URL 'https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-thumb.png', got '%s'", sos.GetCoverImageURL(RegionCN, SongThumbnailTypeBanner))
	}
	if !sos.HasSpecialDifficulty(RegionCN) {
		t.Fatal("Expected song to have special difficulty in CN region")
	}
	if len(sos.GetDifficulties(RegionCN)) != 5 {
		t.Fatalf("Expected 5 difficulties for song, got %d", len(sos.GetDifficulties(RegionCN)))
	}
	var expectedDifficulties = []int{9, 14, 20, 28, 27}
	for i, difficulty := range sos.GetDifficulties(RegionCN) {
		if difficulty != expectedDifficulties[i] {
			t.Fatalf("Expected difficulty %d for song, got %d", expectedDifficulties[i], difficulty)
		}
	}
	if sos.GetPublishTime(RegionCN).UnixMilli() != 1622178000000 {
		t.Fatalf("Expected publish time 1622178000000 for song, got %d", sos.GetPublishTime(RegionCN).UnixMilli())
	}
	if songFile, err := sos.GetSongFile(t.Context(), RegionCN); err != nil || songFile == nil {
		t.Fatalf("Expected song file for song, got songFile: %v, error: %v", songFile, err)
	}
	if sos.GetSongURL(RegionCN) != "https://bestdori.com/assets/cn/sound/bgm306_rip/bgm306.mp3" {
		t.Fatalf("Expected song URL 'https://bestdori.com/assets/cn/sound/bgm306_rip/bgm306.mp3', got '%s'", sos.GetSongURL(RegionCN))
	}
	if sos.GetTitle(RegionCN) != "SAVIOR OF SONG" {
		t.Fatalf("Expected song title 'SAVIOR OF SONG', got '%s'", sos.GetTitle(RegionCN))
	}
	if sos.GetType() != "anime" {
		t.Fatalf("Expected song type 'anime', got '%s'", sos.GetType())
	}
	if _, err := sos.GetPostList(t.Context(), nil); err != nil {
		t.Fatalf("Expected to get post list for song, got error: %v", err)
	}
	if chart, err := sos.GetChart(t.Context(), DifficultyExpert); err != nil || chart == nil {
		t.Fatalf("Expected chart for song, got chart: %v, error: %v", chart, err)
	}
	m1, err := sos.GetSongMetaFactors(t.Context(), DifficultyExpert, "7")
	if err != nil {
		t.Fatalf("Failed to get song meta factors: %v", err)
	}
	if m1 == nil {
		t.Fatal("Expected song meta factors, got nil")
	}
	meta, err := client.InitSongMeta(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize song meta: %v", err)
	}
	if meta == nil {
		t.Fatal("Expected song meta, got nil")
	}
	m, err := meta.GetSongMetaFactors("306", "7", DifficultyExpert)
	if err != nil {
		t.Fatalf("Failed to get song meta factors: %v", err)
	}
	if m == nil {
		t.Fatal("Expected song meta factors, got nil")
	}
	if m.FeverIn() != 2.9675 {
		t.Fatalf("Expected fever in 2.9675, got %f", m.FeverIn())
	}
	if m.FeverOut() != 1.9689 {
		t.Fatalf("Expected fever out 1.9689, got %f", m.FeverOut())
	}
	if m.NoFeverIn() != 2.2602 {
		t.Fatalf("Expected no fever in 2.2602, got %f", m.NoFeverIn())
	}
	if m.NoFeverOut() != 1.6794 {
		t.Fatalf("Expected no fever out 1.6794, got %f", m.NoFeverOut())
	}
	if math.Round(m.ScoreFactor(true, 1.0, 1.1)*100) != 869 {
		t.Fatalf("Expected score factor 869, got %f", m.ScoreFactor(true, 1.0, 1.1))
	}
	if math.Round(m.SkillReliance(true)*100) != 60 {
		t.Fatalf("Expected skill reliance 60, got %f", m.SkillReliance(true))
	}
	sosd, err := sos.GetSong(t.Context())
	if err != nil {
		t.Fatalf("Failed to get song details: %v", err)
	}
	if sosd == nil {
		t.Fatal("Expected song details, got nil")
	}
	if !sosd.IsAvailable(RegionCN) {
		t.Fatal("Expected song details to be available in CN region")
	}
	if !sosd.IsPlayable(RegionCN) {
		t.Fatal("Expected song details to be playable in CN region")
	}
	duration := sosd.GetDuration().Seconds()
	if duration != 90.048 {
		t.Fatalf("Expected duration 90.048, got %f", duration)
	}
	if math.Round(m.Efficiency(true, 1.0, 1.1, duration)*100) != 435 {
		t.Fatalf("Expected efficiency 435, got %f", m.Efficiency(true, 1.0, 1.1, duration))
	}
	if sosd.GetArranger(RegionCN) != "菊田大介（Elements Garden）" {
		t.Fatalf("Expected arranger '菊田大介（Elements Garden）', got '%s'", sosd.GetArranger(RegionCN))
	}
	if bandlogo, err := sosd.GetBandLogoFile(t.Context()); err == nil || bandlogo != nil {
		t.Fatalf("Expected no band logo file for song details, got bandlogo: %v, error: %v", bandlogo, err)
	}
	if sosd.GetBandLogoURL() != "" {
		t.Fatalf("Expected no band logo URL for song details, got '%s'", sosd.GetBandLogoURL())
	}
	if bandname, err := sosd.GetBandName(t.Context(), RegionCN); bandname != "RAISE A SUILEN×友希那" || err != nil {
		t.Fatalf("Expected band name 'RAISE A SUILEN×友希那' or error is nil, got '%s', error: %v", bandname, err)
	}
	if sosd.GetCloseTime(RegionCN).UnixMilli() != 4133908800000 {
		t.Fatalf("Expected close time 4133908800000 for song details, got %d", sosd.GetCloseTime(RegionCN).UnixMilli())
	}
	if sosd.GetCoverImageURL(RegionCN, SongThumbnailTypeJacket) != "https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-jacket.png" {
		t.Fatalf("Expected cover image URL 'https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-jacket.png', got '%s'", sosd.GetCoverImageURL(RegionCN, SongThumbnailTypeJacket))
	}
	if bannerfile, err := sosd.GetCoverImageFile(t.Context(), RegionCN, SongThumbnailTypeBanner); err != nil || bannerfile == nil {
		t.Fatalf("Expected cover image file for song details, got bannerfile: %v, error: %v", bannerfile, err)
	}
	if sosd.GetCoverImageURL(RegionCN, SongThumbnailTypeBanner) != "https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-thumb.png" {
		t.Fatalf("Expected cover image URL 'https://bestdori.com/assets/cn/musicjacket/musicjacket310_rip/assets-star-forassetbundle-startapp-musicjacket-musicjacket310-306_savior_of_song-thumb.png', got '%s'", sosd.GetCoverImageURL(RegionCN, SongThumbnailTypeBanner))
	}
	if lowresfile, err := sosd.GetCoverImageFile(t.Context(), RegionCN, SongThumbnailTypeBanner); err != nil || lowresfile == nil {
		t.Fatalf("Expected cover image file for song details, got lowresfile: %v, error: %v", lowresfile, err)
	}
	if sosd.GetPublishTime(RegionCN).UnixMilli() != 1622178000000 {
		t.Fatalf("Expected publish time 1622178000000 for song details, got %d", sosd.GetPublishTime(RegionCN).UnixMilli())
	}
	if songFile, err := sosd.GetSongFile(t.Context(), RegionCN); err != nil || songFile == nil {
		t.Fatalf("Expected song file for song details, got songFile: %v, error: %v", songFile, err)
	}
	if sosd.GetSongURL(RegionCN) != "https://bestdori.com/assets/cn/sound/bgm306_rip/bgm306.mp3" {
		t.Fatalf("Expected song URL 'https://bestdori.com/assets/cn/sound/bgm306_rip/bgm306.mp3', got '%s'", sosd.GetSongURL(RegionCN))
	}
	if sosd.GetTitle(RegionCN) != "SAVIOR OF SONG" {
		t.Fatalf("Expected song title 'SAVIOR OF SONG', got '%s'", sosd.GetTitle(RegionCN))
	}
	if sosd.GetDescription(RegionCN) != "" {
		t.Fatalf("Expected song description to be empty, got '%s'", sosd.GetDescription(RegionCN))
	}
	if !sosd.HasSpecialDifficulty(RegionCN) {
		t.Fatal("Expected song details to have special difficulty in CN region")
	}
	for i, difficulty := range sosd.GetDifficulties(RegionCN) {
		if difficulty != expectedDifficulties[i] {
			t.Fatalf("Expected difficulty %d for song details, got %d", expectedDifficulties[i], difficulty)
		}
	}
	if sosd.GetDuration().Seconds() != 90.048 {
		t.Fatalf("Expected duration 90.048 for song details, got %f", sosd.GetDuration().Seconds())
	}
	if sosd.GetHowToGet(RegionCN) != "在CiRCLE的乐曲商店中交换" {
		t.Fatalf("Expected how to get '在CiRCLE的乐曲商店中交换', got '%s'", sosd.GetHowToGet(RegionCN))
	}
	if sosd.GetLyricist(RegionCN) != "ナノ" {
		t.Fatalf("Expected lyricist 'ナノ', got '%s'", sosd.GetLyricist(RegionCN))
	}
	if len(sosd.GetNotesCounts(RegionCN)) != 5 {
		t.Fatalf("Expected 5 notes counts for song details, got %d", len(sosd.GetNotesCounts(RegionCN)))
	}
	var expectedNotesCounts = []int{133, 246, 401, 772, 727}
	for i, notesCount := range sosd.GetNotesCounts(RegionCN) {
		if notesCount != expectedNotesCounts[i] {
			t.Fatalf("Expected notes count %d for song details, got %d", expectedNotesCounts[i], notesCount)
		}
	}
	if sosd.GetPublishTime(RegionCN).UnixMilli() != 1622178000000 {
		t.Fatalf("Expected publish time 1622178000000 for song details, got %d", sosd.GetPublishTime(RegionCN).UnixMilli())
	}
	if songFile, err := sosd.GetSongFile(t.Context(), RegionCN); err != nil || songFile == nil {
		t.Fatalf("Expected song file for song details, got songFile: %v, error: %v", songFile, err)
	}
	if sosd.GetSongURL(RegionCN) != "https://bestdori.com/assets/cn/sound/bgm306_rip/bgm306.mp3" {
		t.Fatalf("Expected song URL 'https://bestdori.com/assets/cn/sound/bgm306_rip/bgm306.mp3', got '%s'", sosd.GetSongURL(RegionCN))
	}
	if m, err := sosd.GetSongMetaFactors(t.Context(), DifficultyExpert, "7"); err != nil || m == nil {
		t.Fatalf("Expected song meta factors for song details, got metaFactors: %v, error: %v", m, err)
	}
	if sosd.GetTitle(RegionCN) != "SAVIOR OF SONG" {
		t.Fatalf("Expected song title 'SAVIOR OF SONG', got '%s'", sosd.GetTitle(RegionCN))
	}
	if sosd.GetType() != "anime" {
		t.Fatalf("Expected song type 'anime', got '%s'", sosd.GetType())
	}
	if sosd.GetComposer(RegionCN) != "MY FIRST STORY" {
		t.Fatalf("Expected composer 'MY FIRST STORY', got '%s'", sosd.GetComposer(RegionCN))
	}
	if chart, err := sosd.GetChart(t.Context(), DifficultyExpert); err != nil || chart == nil {
		t.Fatalf("Expected chart for song details, got chart: %v, error: %v", chart, err)
	}
	if _, err := sosd.GetPostList(t.Context(), nil); err != nil {
		t.Fatalf("Expected to get post list for song, got error: %v", err)
	}
	sia, err := client.GetSong(t.Context(), "245")
	if err != nil {
		t.Fatalf("Failed to get song by ID: %v", err)
	}
	if sia == nil {
		t.Fatal("Expected song, got nil")
	}
	if sia.GetDescription(RegionCN) != "「Noble・Rose -歌至顶点-」活动追加歌曲" {
		t.Fatalf("Expected song description '「Noble・Rose -歌至顶点-」活动追加歌曲', got '%s'", sia.GetDescription(RegionCN))
	}
}

func TestGetSongTitles(t *testing.T) {
	client := NewApi(nil)
	songs, err := client.InitSongs(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize songs: %v", err)
	}
	titles := songs.GetSongTitleMap()
	if len(titles) == 0 {
		t.Fatal("Expected song titles to be non-empty")
	}
	for i := range titles {
		if titles[i].Id == "" {
			t.Fatal("Expected song ID to be non-empty")
		}
	}
	for i := range titles {
		if titles[i].Id == "306" {
			if slices.Contains(titles[i].Titles, "SAVIOR OF SONG") {
				return
			}
			t.Fatal("Expected to find song title 'SAVIOR OF SONG' for ID '306', but did not")
		}
	}
}

func TestSongChartConversion(t *testing.T) {
	client := NewApi(nil)
	sos, err := client.GetSong(t.Context(), "431")
	if err != nil {
		t.Fatalf("Failed to get song by ID: %v", err)
	}
	if sos == nil {
		t.Fatal("Expected song, got nil")
	}
	chart, err := sos.GetChart(t.Context(), DifficultyExpert)
	if err != nil {
		t.Fatalf("Failed to get chart for song: %v", err)
	}
	if chart == nil {
		t.Fatal("Expected chart, got nil")
	}
	convertedChart := chart.ConvertToTimedChart()
	if convertedChart == nil {
		t.Fatal("Expected converted chart, got nil")
	}
	var saveToFile = func(profile any, filename string) error {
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
	if err := saveToFile(*convertedChart, "converted_chart.json"); err != nil {
		t.Fatalf("Failed to save chart to file: %v", err)
	}
	var hasFeverStart, hasFeverEnd bool
	var skillCount int
	for _, note := range *convertedChart {
		if note.Type == "Fever_Start" {
			hasFeverStart = true
		}
		if note.Type == "Fever_End" {
			hasFeverEnd = true
		}
		if note.Skill {
			skillCount++
		}
	}
	if !hasFeverStart {
		t.Fatal("Expected converted chart to contain a Fever_Start note, but did not find one")
	}
	if !hasFeverEnd {
		t.Fatal("Expected converted chart to contain a Fever_End note, but did not find one")
	}
	if skillCount != 6 {
		t.Fatalf("Expected converted chart to contain 6 skill notes, but found %d", skillCount)
	}
}

func TestSongScoring(t *testing.T) {
	chart := TimedChart{
		{Type: "Single", Time: 5000, Skill: true},
		{Type: "Slide", Connections: []TimedChartConnection{{Time: 500}, {Time: 1000, Skill: true}, {Time: 1500}}},
		{Type: "Single", Time: 0, Skill: true},
		{Type: "Single", Time: 2000, Skill: true},
		{Type: "Single", Time: 3000, Skill: true},
		{Type: "Single", Time: 4000, Skill: true},
		{Type: "Fever_Start", Time: 500},
		{Type: "Fever_End", Time: 1500},
	}
	scorer, err := NewSongScorer(chart, 5, SongScoringOptions{PerfectRate: 1, Fever: true})
	if err != nil {
		t.Fatal(err)
	}
	team := SongScoreTeam{BandPower: 28, Encore: 2}
	team.Skills[2] = SongScoreSkill{Duration: 1500 * time.Millisecond, Bonus: 0.5}

	// The first two windows each gain 16 AP points; the other three gain 5.
	// Encore adds 5 to the unboosted 112, independent of the first-five order.
	exact, err := scorer.ExactScore(team)
	if err != nil || exact.MaxAP != 133 || math.Abs(exact.Average-126.4) > 1e-9 {
		t.Fatalf("ExactScore = %+v, %v; want average 126.4, max AP 133", exact, err)
	}
	rough, err := scorer.EstimateScore(team)
	if err != nil || math.Abs(rough.Average-131.67) > 1e-9 || math.Abs(rough.MaxAP-138.6) > 1e-9 {
		t.Fatalf("EstimateScore = %+v, %v; want average 131.67, max AP 138.6", rough, err)
	}
}

func TestSongScoringJudgementConditions(t *testing.T) {
	var chart TimedChart
	for i := range 6 {
		chart = append(chart, TimedChartSingle{Type: "Single", Time: int64(i * 1000), Skill: true})
	}
	chart = append(chart, TimedChartSingle{Type: "Single", Time: 5001}, TimedChartSingle{Type: "Single", Time: 5002})
	scorer, err := NewSongScorer(chart, 5, SongScoringOptions{PerfectRate: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	low := 0.5
	for _, tt := range []struct {
		name          string
		lock          bool
		mean          float64
		estimatedMean float64
	}{
		{"streak drops on Great", false, 113, 118.78125},
		{"lock converts Great", true, 163.5, 171.675},
	} {
		t.Run(tt.name, func(t *testing.T) {
			team := SongScoreTeam{BandPower: 28}
			for i := range team.Skills {
				team.Skills[i] = SongScoreSkill{Duration: 2 * time.Millisecond, Bonus: 1, PerfectOnly: true, PerfectLock: tt.lock, AfterGreatBonus: &low}
			}
			// The final hit sits exactly at the exclusive end of Encore.
			got, err := scorer.ExactScore(team)
			if err != nil || math.Abs(got.Average-tt.mean) > 1e-9 || got.MaxAP != 165 {
				t.Fatalf("ExactScore = %+v, %v; want average %v, max AP 165", got, err, tt.mean)
			}
			rough, err := scorer.EstimateScore(team)
			if err != nil || math.Abs(rough.Average-tt.estimatedMean) > 1e-9 {
				t.Fatalf("EstimateScore = %+v, %v; want average %v", rough, err, tt.estimatedMean)
			}
		})
	}
}

func TestSongChartConversionWithTempoChanges(t *testing.T) {
	chart := SongChart{
		{Type: "BPM", Beat: 0, Bpm: 120},
		{Type: "Single", Beat: 2, Skill: true},
		{Type: "BPM", Beat: 4, Bpm: 60},
		{Type: "System", Beat: 4, Data: "cmd_fever_start.wav"},
		{Type: "Long", Connections: []SongChartConnection{{Beat: 3}, {Beat: 5}}},
		{Type: "System", Beat: 6, Data: "cmd_fever_end.wav"},
	}
	got := chart.ConvertToTimedChart()
	if got == nil || len(*got) != 4 {
		t.Fatalf("ConvertToTimedChart = %v, want four entries", got)
	}
	entries := *got
	times := []int64{entries[0].Time, entries[2].Time, entries[1].Connections[0].Time, entries[1].Connections[1].Time, entries[3].Time}
	if want := []int64{1000, 2000, 1500, 3000, 4000}; !slices.Equal(times, want) {
		t.Fatalf("times = %v, want %v", times, want)
	}
}

func TestSongChartSort(t *testing.T) {
	client := NewApi(nil)
	sos, err := client.GetSong(t.Context(), "306")
	if err != nil {
		t.Fatalf("Failed to get song by ID: %v", err)
	}
	chart, err := sos.GetChart(t.Context(), DifficultySpecial)
	if err != nil {
		t.Fatalf("Failed to get chart for song: %v", err)
	}
	if chart == nil {
		t.Fatal("Expected chart, got nil")
	}
	data, err := json.Marshal(chart, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatalf("Failed to marshal chart: %v", err)
	}
	if err := os.WriteFile("chart.json", data, 0644); err != nil {
		t.Fatalf("Failed to write chart to file: %v", err)
	}
}
