package api

import (
	"encoding/json/v2"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestGetPostList(t *testing.T) {
	client := NewApi(nil)
	opts := PostListOptions{
		Following: false,
		Limit:     10,
		Offset:    10,
		Order:     "TIME_DESC",
	}
	result, err := client.GetPostList(t.Context(), &opts)
	if err != nil {
		t.Fatalf("Failed to fetch post list: %v", err)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal result: %v", err)
	}
	if err := os.WriteFile("post_list_response.json", data, 0644); err != nil {
		t.Fatalf("Failed to write response to file: %v", err)
	}
}

func TestGetPost(t *testing.T) {
	client := NewApi(nil)
	result, err := client.GetPost(t.Context(), 276891, QueryTypeDetails)
	if err != nil {
		t.Fatalf("Failed to fetch post: %v", err)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal result: %v", err)
	}
	if err := os.WriteFile("post_response.json", data, 0644); err != nil {
		t.Fatalf("Failed to write response to file: %v", err)
	}
}

func TestGetTags(t *testing.T) {
	client := NewApi(nil)
	result, err := client.GetTags(t.Context(), &TagQueryOptions{
		Type: "text",
	})
	if err != nil {
		t.Fatalf("Failed to fetch tags: %v", err)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal result: %v", err)
	}
	if err := os.WriteFile("tags_response.json", data, 0644); err != nil {
		t.Fatalf("Failed to write response to file: %v", err)
	}
}

func TestConvertToUserInfoUploadPayloadMarshalsEmptyValuesAsNull(t *testing.T) {
	userInfo := &UserQueryResult{
		Nickname: "libost",
		PosterCard: struct {
			Id         int     `json:"id"`
			Offset     float64 `json:"offset"`
			TrainedArt bool    `json:"trainedArt"`
		}{
			Id:         2309,
			Offset:     0.2,
			TrainedArt: false,
		},
	}
	payload := userInfo.ConvertToUserInfoUploadPayload()
	data, err := json.Marshal(payload, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatalf("Failed to marshal upload payload: %v", err)
	}

	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Failed to unmarshal upload payload: %v", err)
	}
	for _, name := range []string{
		"titles",
		"selfIntro",
		"socialMedia",
		"favCharacters",
		"favCards",
		"favBands",
		"favSongs",
		"favCostumes",
		"serverIds",
	} {
		value, ok := fields[name]
		if !ok || value != nil {
			t.Errorf("%s = %v, want null", name, value)
		}
	}

	posterCard, ok := fields["posterCard"].(map[string]any)
	if !ok {
		t.Fatalf("posterCard = %v, want object", fields["posterCard"])
	}
	if trainedArt, ok := posterCard["trainedArt"].(bool); !ok || trainedArt {
		t.Errorf("posterCard.trainedArt = %v, want false", posterCard["trainedArt"])
	}

	emptyPayload := (&UserQueryResult{}).ConvertToUserInfoUploadPayload()
	if emptyPayload.PosterCard != nil {
		t.Errorf("posterCard = %v, want nil when no card is set", emptyPayload.PosterCard)
	}
}

// This test requires a valid Bestdori account and will modify the self introduction of the account. It is skipped by default unless BESTDORI_API_USERINFO_GRIEFING=1 is set in the environment.
func TestUserInfo(t *testing.T) {
	if os.Getenv("BESTDORI_API_USERINFO_GRIEFING") != "1" {
		t.Skip("Skipping user info test because BESTDORI_API_USERINFO_GRIEFING is not set to 1")
	}
	if os.Getenv("BESTDORI_API_USER") == "" || os.Getenv("BESTDORI_API_PSK") == "" {
		t.Skip("Skipping user info test because BESTDORI_API_USER or BESTDORI_API_PSK is not set")
	}
	client, err := NewApiWithLogin(t.Context(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK"))
	if err != nil {
		t.Fatalf("Failed to create API client with login: %v", err)
	}
	userInfo, err := client.GetMyInfo(t.Context())
	if err != nil {
		t.Fatalf("Failed to fetch user info: %v", err)
	}
	data, err := json.Marshal(userInfo)
	if err != nil {
		t.Fatalf("Failed to marshal result: %v", err)
	}
	if err := os.WriteFile("user_info_response.json", data, 0644); err != nil {
		t.Fatalf("Failed to write response to file: %v", err)
	}
	userInfoPayload := userInfo.ConvertToUserInfoUploadPayload()
	selfIntro := "Updated self introduction for testing.\nIf you see this, it means the upload was successful from an unofficial library(https://github.com/libost/bestdori-api-go).\nLast Time: " + strconv.FormatInt(time.Now().Unix(), 10)
	userInfoPayload.SelfIntro = &selfIntro
	data, err = json.Marshal(userInfoPayload, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatalf("Failed to marshal upload payload: %v", err)
	}
	if err := os.WriteFile("user_info_upload_payload.json", data, 0644); err != nil {
		t.Fatalf("Failed to write upload payload to file: %v", err)
	}
	if err := client.UploadUserInfo(t.Context(), userInfoPayload); err != nil {
		t.Fatalf("Failed to upload user info: %v", err)
	}
}

func TestEmojiList(t *testing.T) {
	if hasDuplicates(EmojiList[:]) {
		t.Fatalf("emojiList contains duplicates")
	}
	client := NewApi(nil)
	for _, emoji := range EmojiList {
		if client.GetCustomEmojiUrl(t.Context(), emoji) == "" {
			t.Errorf("GetCustomEmojiUrl(%s) returned empty string", emoji)
		}
	}
}

func TestCommunityPost(t *testing.T) {
	if os.Getenv("BESTDORI_API_COMMUNITY_POST") != "1" {
		t.Skip("Skipping community post test because BESTDORI_API_COMMUNITY_POST is not set to 1")
	}
	if os.Getenv("BESTDORI_API_USER") == "" || os.Getenv("BESTDORI_API_PSK") == "" {
		t.Skip("Skipping community post test because BESTDORI_API_USER or BESTDORI_API_PSK is not set")
	}
	client, err := NewApiWithLogin(t.Context(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK"))
	if err != nil {
		t.Fatalf("Failed to create API client with login: %v", err)
	}
	_ = client
	// TODO: not finished yet, need more research
}
