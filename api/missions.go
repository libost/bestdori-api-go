package api

import (
	"context"
	"encoding/json/v2"
	"errors"
	"maps"
	"net/http"
)

var (
	// ErrNotFound is returned when a requested mission is not found.
	ErrMissionNotFound = errors.New("mission not found")
)

type Missions struct {
	api     *Api
	id      string
	etag    string
	Type    string      `json:"type"`
	StartAt []Timestamp `json:"startAt"` // StartAt contains the mission start time for each region.
	EndAt   []Timestamp `json:"endAt"`   // EndAt contains the mission end time for each region.
	Title   []string    `json:"title"`
}

type MissionsMap map[string]Missions

type Mission struct {
	api     *Api
	id      string
	Type    string             `json:"type"`
	StartAt []Timestamp        `json:"startAt"` // StartAt contains the mission start time for each region.
	EndAt   []Timestamp        `json:"endAt"`   // EndAt contains the mission end time for each region.
	Title   []string           `json:"title"`
	Details [][]MissionDetails `json:"details"` // Details contains the mission details for each region.
}

type MissionDetails struct {
	Seq         int    `json:"seq"`
	Title       string `json:"title"`
	MaxProgress int    `json:"maxProgress"`
	Reward      struct {
		ResourceType string `json:"resourceType"`
		ResourceId   int    `json:"resourceId"`
		Quantity     int    `json:"quantity"`
	} `json:"reward"`
	ReleaseCondition struct {
		Hint                        string `json:"hint"`
		ReleaseConditionDescription string `json:"releaseConditionDescription"`
		ReleaseRank                 int    `json:"releaseRank"`
	} `json:"releaseCondition"`
}

// InitMissions initializes the missions map by fetching mission data from the Bestdori API.
func (a *Api) InitMissions(ctx context.Context) (*MissionsMap, error) {
	resp, err := a.do(ctx, http.MethodGet, missionsURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var missionsMap MissionsMap
	if err := json.UnmarshalRead(resp.Body, &missionsMap); err != nil {
		return nil, err
	}
	for id, mission := range missionsMap {
		mission.api = a
		mission.id = id
		mission.etag = resp.Header.Get("ETag")
		missionsMap[id] = mission
	}
	return &missionsMap, nil
}

// UpdateMissions updates the missions map by fetching the latest mission data from the Bestdori API.
func (m *MissionsMap) UpdateMissions(ctx context.Context) error {
	var etag string
	var api *Api
	for _, mission := range *m {
		if mission.api != nil {
			api = mission.api
		}
		if mission.etag != "" {
			etag = mission.etag
		}
		if api != nil && etag != "" {
			break
		}
	}
	if api == nil || etag == "" {
		return errors.New("api client or etag not found in missions map")
	}
	resp, err := api.do(ctx, http.MethodGet, missionsURL, etag, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil // No update needed
	}
	var updatedMissionsMap MissionsMap
	if err := json.UnmarshalRead(resp.Body, &updatedMissionsMap); err != nil {
		return err
	}
	for id, mission := range updatedMissionsMap {
		mission.api = api
		mission.id = id
		mission.etag = resp.Header.Get("ETag")
		(*m)[id] = mission
	}
	maps.Copy(*m, updatedMissionsMap)
	return nil
}

// GetMission retrieves a specific mission by its ID from the MissionsMap. If the mission is not found, it returns an error.
func (m *MissionsMap) GetMission(id string) (*Missions, error) {
	if mission, ok := (*m)[id]; ok {
		return &mission, nil
	}
	return nil, ErrMissionNotFound
}

// GetMission retrieves a specific mission by its ID from the Bestdori API. If the mission is not found, it returns an error.
func (a *Api) GetMission(ctx context.Context, id string) (*Mission, error) {
	url := "https://bestdori.com/api/missions/" + id + ".json"
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var mission Mission
	if err := json.UnmarshalRead(resp.Body, &mission); err != nil {
		return nil, err
	}
	mission.api = a
	mission.id = id
	return &mission, nil
}

// GetType returns the type of the mission.
func (m *Missions) GetType() string {
	return m.Type
}

// GetType returns the type of the mission.
func (m *Mission) GetType() string {
	return m.Type
}

// IsAvailable checks if the mission is available in the specified region.
//
// It is recommended to use this method before calling GetStartTime or GetEndTime to ensure that the mission is available in the specified region.
func (m *Missions) IsAvailable(region Region) bool {
	if len(m.StartAt) <= region.Idx() || len(m.EndAt) <= region.Idx() {
		return false
	}
	if m.StartAt[region.Idx()].IsZero() || m.EndAt[region.Idx()].IsZero() {
		return false
	}
	return true
}

// GetStartTime returns the start time of the mission for the specified region.
func (m *Missions) GetStartTime(region Region) Timestamp {
	return m.StartAt[region.Idx()]
}

// GetEndTime returns the end time of the mission for the specified region.
func (m *Missions) GetEndTime(region Region) Timestamp {
	return m.EndAt[region.Idx()]
}

// IsAvailable checks if the mission is available in the specified region.
//
// It is recommended to use this method before calling GetStartTime or GetEndTime to ensure that the mission is available in the specified region.
func (m *Mission) IsAvailable(region Region) bool {
	if len(m.StartAt) <= region.Idx() || len(m.EndAt) <= region.Idx() {
		return false
	}
	if m.StartAt[region.Idx()].IsZero() || m.EndAt[region.Idx()].IsZero() {
		return false
	}
	return true
}

// GetStartTime returns the start time of the mission for the specified region.
func (m *Mission) GetStartTime(region Region) Timestamp {
	return m.StartAt[region.Idx()]
}

// GetEndTime returns the end time of the mission for the specified region.
func (m *Mission) GetEndTime(region Region) Timestamp {
	return m.EndAt[region.Idx()]
}

// GetDetails returns the mission details for the specified region.
func (m *Mission) GetDetails(region Region) []MissionDetails {
	return m.Details[region.Idx()]
}

// GetTitle returns the title of the mission for the specified region.
func (m *Mission) GetTitle(region Region) string {
	return m.Title[region.Idx()]
}

// GetTitle returns the title of the mission for the specified region.
func (m *Missions) GetTitle(region Region) string {
	return m.Title[region.Idx()]
}
