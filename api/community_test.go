package api

import (
	"encoding/json/v2"
	"os"
	"testing"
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
