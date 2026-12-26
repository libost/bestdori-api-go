package api

import (
	"encoding/json/v2"
	"os"
	"testing"
)

func TestGetPostList(t *testing.T) {
	if os.Getenv("BESTDORI_API_USER") == "" || os.Getenv("BESTDORI_API_PSK") == "" {
		t.Skip("Environment variables BESTDORI_API_USER and BESTDORI_API_PSK are not set")
	}
	client, err := NewApiWithLogin(t.Context(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK"))
	if err != nil {
		t.Fatalf("Failed to create API client: %v", err)
	}
	opts := PostListOptions{
		Following: false,
		Limit:     10,
		Offset:    0,
		Order:     "TIME_DESC",
	}
	result, err := client.GetPostList(t.Context(), opts)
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
