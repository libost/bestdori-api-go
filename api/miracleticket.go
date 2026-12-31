package api

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"time"
)

var (
	ErrMiracleTicketNotFound = errors.New("miracle ticket not found") // ErrMiracleTicketNotFound is returned when a miracle ticket with the specified ID does not exist in the MiracleTicketMap.
)

type MiracleTicket struct {
	Name            []string     `json:"name"`
	Ids             [][]int      `json:"ids"`
	ExchangeStartAt []*Timestamp `json:"exchangeStartAt"`
	ExchangeEndAt   []*Timestamp `json:"exchangeEndAt"`
}

type MiracleTicketMap map[string]MiracleTicket

// InitMiracleTicket fetches the miracle ticket data from the API and returns a map of miracle tickets.
//
// This function returns an error if the API request fails or if the response cannot be parsed.
func (a *Api) InitMiracleTicket(ctx context.Context) (*MiracleTicketMap, error) {
	resp, err := a.do(ctx, http.MethodGet, miracleExchangeURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var miracleTicketMap MiracleTicketMap
	if err := json.UnmarshalRead(resp.Body, &miracleTicketMap); err != nil {
		return nil, err
	}
	return &miracleTicketMap, nil
}

// GetMiracleTicket retrieves a miracle ticket by its ID from the MiracleTicketMap.
//
// This function returns an error if the miracle ticket with the specified ID does not exist in the map.
//
// The id parameter must be a string representing an integer.
func (m *MiracleTicketMap) GetMiracleTicket(id string) (*MiracleTicket, error) {
	if miracleTicket, ok := (*m)[id]; ok {
		return &miracleTicket, nil
	}
	return nil, ErrMiracleTicketNotFound
}

// IsAvailable checks if the miracle ticket is available for exchange in the specified region.
//
// This function returns true if the miracle ticket has a non-empty name for the region and the exchange start time is not zero and is after the current time.
//
// Be aware that this function does not check the exchange end time, so a ticket may be considered available even if it has already expired. Use IsExpired to check for expiration.
func (m *MiracleTicket) IsAvailable(r Region) bool {
	now := time.Now()
	if m.Name[r.Idx()] == "" {
		return false
	}
	if !m.ExchangeStartAt[r.Idx()].IsZero() && m.ExchangeStartAt[r.Idx()].Before(now) {
		return true
	}
	return false
}

// IsExpired checks if the miracle ticket has expired for the specified region.
//
// This function returns true if the miracle ticket is not available for exchange in the region or if the exchange end time is not zero and is before the current time.
//
// If the miracle ticket is unavailable for the region, it is considered expired. Use IsAvailable to check for availability.
func (m *MiracleTicket) IsExpired(r Region) bool {
	if !m.IsAvailable(r) || (!m.ExchangeEndAt[r.Idx()].IsZero() && m.ExchangeEndAt[r.Idx()].Before(time.Now())) {
		return true
	}
	return false
}

// GetCardIds returns the card IDs associated with the miracle ticket for the specified region.
//
// These ids are used to identify the cards that can be exchanged using the miracle ticket in the given region.
func (m *MiracleTicket) GetCardIds(r Region) []int {
	return m.Ids[r.Idx()]
}

// GetName returns the name of the miracle ticket for the specified region.
//
// For a miracle ticket to be considered available in a region, it must have a non-empty name for that region.
func (m *MiracleTicket) GetName(r Region) string {
	return m.Name[r.Idx()]
}

// GetExchangeStartTime returns the exchange start time of the miracle ticket for the specified region.
//
// This time indicates when the miracle ticket becomes available for exchange in the given region.
//
// Be aware that if the exchange start time is zero, it means that the miracle ticket does not have a defined start time for that region(i.e., it may be a permanent ticket or not available in that region).
func (m *MiracleTicket) GetExchangeStartTime(r Region) time.Time {
	return m.ExchangeStartAt[r.Idx()].Time
}

// GetExchangeEndTime returns the exchange end time of the miracle ticket for the specified region.
//
// This time indicates when the miracle ticket is no longer available for exchange in the given region.
//
// Be aware that if the exchange end time is zero, it means that the miracle ticket does not have a defined end time for that region(i.e., it may be a permanent ticket or not available in that region).
func (m *MiracleTicket) GetExchangeEndTime(r Region) time.Time {
	return m.ExchangeEndAt[r.Idx()].Time
}

type MiracleTicketNameMap struct {
	Id    string   `json:"id"`
	Names []string `json:"names"`
}

// GetMiracleTicketNameMap returns a slice of MiracleTicketNameMap, which contains the ID and names of each miracle ticket.
func (m *MiracleTicketMap) GetMiracleTicketNameMap() []MiracleTicketNameMap {
	var nameMaps []MiracleTicketNameMap
	for id, ticket := range *m {
		nameMaps = append(nameMaps, MiracleTicketNameMap{
			Id:    id,
			Names: ticket.Name,
		})
	}
	return nameMaps
}
