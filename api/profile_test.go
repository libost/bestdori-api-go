package api

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDecodeUserProfile(t *testing.T) {
	input := "FAAQAAwACAAEAGYAZwBlAGMAXwBbAFcAUwBPAEsARwBDAD8AOwA3ADMALwArACcAIwAfABsAFwATAA8ACwAHAAMAaQBoAGIAXgBaAFYAUgBOAEoARgBCAD4AOgA2ADIALgAqACYAIgAeABoAFgASAA4ACgAGAAIAYQBdAFkAVQBRAE0ASQBFAEEAPQA5ADUAMQAtACkAJQAhAB0AGQAVABEADQAJAAUAAQA="
	output, err := decodeUserProfile(input)
	if err != nil {
		t.Fatalf("decodeUserProfile returned an error: %v", err)
	}
	if len(output) == 0 {
		t.Fatal("decodeUserProfile returned an empty slice")
	}
	t.Logf("output length: %d \n", len(output))
	t.Logf("output: %+v", output)
}

func TestEncodeUserProfile(t *testing.T) {
	input := "bAVrBWoFaQVoBWQFYwViBV4FXQVcBVgFVwVWBVUFVAVTBU8FTgVKBUkFSAVEBUMFQgUyBTEFLQUsBSsFKgUpBSUFJAUjBR8FHgUdBRwFGwUXBRYFEgURBRAFDAULBQoFBgUFBQQFAAX/BPsE+gT5BNQE0wTPBM4EzQTJBMgExwTGBMIEwQTABLwEuwS6BLYEtQS0BLAErwSrBKoEpgSlBKQEowSiBJ4EnQScBJsElwSWBJIEkQSQBIwEiwSKBIkEhQSEBIMEggSBBIAEfgR9BHwEdgR1BGoEaQRlBGQEYARfBFsEWgRWBFUEUQRQBEwESwRKBEkERQREBEAEPwQ7BDoENgQ1BDEEMAQsBCsEJgQlBCEEIAQcBBsEGgQZBBUEFAQQBA8ECwQKBAIEAQQABPwD+wP3A/YD5gPlA+ED4APcA9sD1wPWA9ED0APMA8sDxwPGA70DvAO4A7cDswOyA7EDsAOsA6sDpwOmA6IDoQOdA5wDmwOaA5YDlQOUA5MDkgORA5ADZANjA18DXgNVA1QDUANPA0sDSgNGA0UDQQNAAz8DPgM9AzkDOAM0AzMDLwMuAy0DLAMoAycDIwMiAx4DHQMcAxsDFwMWAxIDEQMNAwwDAwMCA/4C/QL5AvgC9wL2AvIC8QLtAuwC6ALnAt4C3QLZAtgC1ALTAs8CzgLKAskCxQLEArQCswKvAq4CqgKpAqUCpAKgAp8CmwKaApYClQJzAnICcQJwAmwCawJnAmYCYgJhAl0CXAJYAlcCVgJVAlECUAJMAksCRwJGAkICQQI9AjwCOAI3Ai4CLQIpAigCJAIjAhACDwILAgoCBgIFAgQCAwL6AfkB9QH0AfAB7wHrAeoB5gHlAeEB4AHeAd0B2QHYAdQB0wHPAc4BygHJAcUBxAHAAb8BuwG6AbYBtQGxAbABrwGuAaoBqQGlAaQBoAGfAZsBmgGWAZUBlAGTAY8BjgGKAYkBgAF/AXsBegF2AXUBbAFrAU4BTQEzATIBLgEtASgBIwEeARkBFAEKAQUBAAHxAOwA4gC/ALUAqwCmAKEAnQCcAJgAlwCSAI0AiACDAH4AegB5AHYAbwBqAGYAFAAQAAwACAAEAG8FbQVnBWUFYQVgBV8FWwVZBVIFUAVNBUsFRwVFBTAFLgUoBSYFIgUhBSAFGgUYBRUFEwUNBQkFBwUDBQEF/gT8BNIE0ATMBMoExQTEBMMEvQS5BLgEtwSzBLEErgSsBKkEpwSfBJoEmASVBJMEjwSOBI0EhgR/BHsEegR5BHgEdwRrBGgEZgRjBGEEXgRdBFwEWQRXBFQEUgRPBE0ESARGBEEEPgQ9BDwEOQQ3BDQEMgQvBC0EKQQoBCcEIgQfBB4EHQQYBBYEEwQRBAwEBAQDBP8D/QP6A+QD4gPfA90D2gPYA9QD0wPSA80DygPJA8gDwAO+A7sDuQO2A7QDrwOuA60DqAOlA6MDoAOeA5kDmAOXA48DjgONA4wDiwNnA2UDYgNgA1gDUwNSA1EDTgNMA0kDRwNEA0IDPAM6AzcDNQMyAzADKwMpAyYDJQMkAyEDHwMaAxgDFQMTAxADDgMGAwQDAQP/AvwC+gL1AvMC8ALuAusC6QLhAt8C3ALaAtcC1QLSAtACzQLLAsgCxgKyArACrQKrAqgCpgKjAqECngKcApkClwJ2AnQCbwJuAm0CagJoAmUCYwJgAl4CWwJZAlQCUgJPAk0CSgJIAkUCQwJAAj4COwI5AjECLwIsAioCJwIlAhMCEQIMAgkCCAIHAv0B+wH2AfMB8gHxAe4B7AHpAecB5AHiAdwB2gHXAdYB1QHSAdABzQHLAcgBxwHGAcEBvgG8AbkBuAG3AbIBrQGsAasBpgGjAaEBngGcAZkBlwGSAZEBkAGNAYsBgwGBAX4BfAF5AXcBbwFtAVEBTwExAS8BKgEpASUBJAEgAR8BGwEaARYBFQEMAQsBBwEGAQIBAQHzAPIA7gDtAOQA4wDBAMAAtwC2AK0ArACoAKcAowCiAJ4AmQCUAJMAjwCOAIoAiQCFAIQAgAB/AHsAdQB0AHEAcABsAGsAZwBlAGMAXwBbAFcAUwBPAEsARwBDAD8AOwA3ADMALwArACcAIwAfABsAFwATAA8ACwAHAAMAbgVmBVoFUQVMBUYFLwUnBRkFFAUPBQ4FCAUCBf0E0QTLBL8EvgSyBK0EqAShBKAEmQSUBIgEhwRtBGwEZwRiBFgEUwROBEcEQwRCBDgEMwQuBCQEIwQXBBIEDgQNBP4D+QP4A+MD3gPZA88DzgPFA8QDwwPCA8EDvwO6A7UDqgOpA6QDnwNmA2EDVwNWA00DSANDAzsDNgMxAyoDIAMZAxQDDwMFAwAD+wL0Au8C6gLgAtsC1gLRAswCxwKxAqwCpwKiAp0CmAJ1AmkCZAJfAloCUwJOAkkCRAI/AjoCMAIrAiYCEgIOAg0CAgIBAgAC/wH+AfwB+AH3Ae0B6AHjAdsB0QHMAcMBwgG9AbQBswGoAacBogGdAZgBjAGCAX0BeAFuAWoBaQFoAWcBZgFlAWQBYwFiAWEBYAFfAV4BXQFcAVsBWgFZAVgBVwFWAVUBVAFTAVIBUAEwASwBKwEnASYBIgEhAR0BHAEYARcBDgENAQkBCAEEAQMB9QD0APAA7wDmAOUAwwDCALkAuACvAK4AqgCpAKUApACgAJ8AmwCaAJYAlQCRAJAAjACLAIcAhgCCAIEAfQB4AHcAcwByAG4AbQBpAGgAYgBeAFoAVgBSAE4ASgBGAEIAPgA6ADYAMgAuACoAJgAiAB4AGgAWABIADgAKAAYAAgB0BHMEcgRxBHAEbwRuBIUDhAODA4IDgQOAA38DfgN9A3wDewN6A3kDeAN3A3YDdQN0A3MDcgNxA3ADbwNuA20DbANrA2oDaQNoA10DXANbA1oDWQOUApMCkgKRApACjwKOAo0CjAKLAooCiQKIAocChgKFAoQCgwKCAoECgAJ/An4CfQJ8AjYCNQI0AjMCMgKIAYcBhgGFAYQB/wD+AP0A/AD7AOsA6gDpAOgA5wC0ALMAsgCxALAACQQIBAcEBgQFBIoDiQOIA4cDhgNhAF0AWQBVAFEATQBJAEUAQQA9ADkANQAxAC0AKQAlACEAHQAZABUAEQANAAkABQABAA=="
	output, err := decodeUserProfile(input)
	if err != nil {
		t.Fatalf("decodeUserProfile returned an error: %v", err)
	}
	encoded := encodeUserProfile(output)
	if encoded != input {
		t.Fatalf("encodeUserProfile did not return the original input. Expected: %s, Got: %s", input, encoded)
	}
}

func TestDecodeProfileRLE(t *testing.T) {
	got, err := decodeProfileRLE([]int{2, 7, 1, 3}, 3)
	if err != nil {
		t.Fatalf("decodeProfileRLE returned an error: %v", err)
	}
	if want := []int{7, 7, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("decodeProfileRLE = %v, want %v", got, want)
	}

	if _, err := decodeProfileRLE([]int{2, 7}, 3); err == nil {
		t.Fatal("decodeProfileRLE accepted RLE data shorter than the expected size")
	}
	if _, err := decodeProfileRLE([]int{2, 7, 2, 3}, 3); err == nil {
		t.Fatal("decodeProfileRLE accepted RLE data longer than the expected size")
	}
	if got, err := decodeProfileRLE(nil, 2); err != nil || !reflect.DeepEqual(got, []int{0, 0}) {
		t.Fatalf("decodeProfileRLE(nil, 2) = %v, %v; want [0 0], nil", got, err)
	}
}

func TestProfileSanitize(t *testing.T) {
	var profile Profile
	profile.Name = "test"
	profile.Server = 1
	profile.Data.Cards.Ids = encodeUserProfile([]uint16{1001, 1002, 1003})
	profile.Data.Cards.Eps = []int{2, 1, 1, 0}
	profile.Data.Cards.Arts = []int{3, 1}
	profile.Data.Cards.Levels = []int{1, 30, 2, 1}
	profile.Data.Cards.Skills = []int{3, 2}
	profile.Data.Cards.Trains = []int{1, 1, 2, 0}
	profile.Data.Cards.Masters = []int{2, 5, 1, 0}

	got, err := profile.Sanitize()
	if err != nil {
		t.Fatalf("Sanitize returned an error: %v", err)
	}
	want := []CardInfo{
		{ID: 1001, Eps: 1, Arts: 1, Level: 30, Skill: 2, Trained: true, Master: 5},
		{ID: 1002, Eps: 1, Arts: 1, Level: 1, Skill: 2, Master: 5},
		{ID: 1003, Arts: 1, Level: 1, Skill: 2, Master: 0},
	}
	if !reflect.DeepEqual(got.Cards, want) {
		t.Fatalf("Sanitize cards = %+v, want %+v", got.Cards, want)
	}

	desanitized, err := got.Desanitize()
	if err != nil {
		t.Fatalf("Desanitize returned an error: %v", err)
	}
	roundTrip, err := desanitized.Sanitize()
	if err != nil {
		t.Fatalf("Sanitize after Desanitize returned an error: %v", err)
	}
	if !reflect.DeepEqual(roundTrip, got) {
		t.Fatalf("Sanitize(Desanitize(profile)) = %+v, want %+v", roundTrip, got)
	}
}

func TestSanitizedProfileDesanitizeRejectsInvalidCardID(t *testing.T) {
	profile := &SanitizedUserProfile{
		Server: RegionJP,
		Cards:  []CardInfo{{ID: 65536}},
	}
	if _, err := profile.Desanitize(); err == nil {
		t.Fatal("Desanitize accepted a card ID outside the uint16 range")
	}
}

// Before running this test, make sure to set the environment variables BESTDORI_API_USER and BESTDORI_API_PSK with valid credentials.
func TestProfileSanitizeFull(t *testing.T) {
	if os.Getenv("BESTDORI_API_USER") == "" || os.Getenv("BESTDORI_API_PSK") == "" {
		t.Skip("Environment variables BESTDORI_API_USER and BESTDORI_API_PSK are not set")
	}
	client, err := NewApiWithLogin(t.Context(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK"))
	if err != nil {
		t.Fatalf("NewApiWithLogin returned an error: %v", err)
	}
	profile, err := client.GetUserProfile(t.Context())
	if err != nil {
		t.Fatalf("GetUserProfile returned an error: %v", err)
	}
	if len(profile.Profiles) == 0 {
		t.Skip("GetUserProfile returned no profiles")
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
	for _, profile := range profile.Profiles {
		if profile.Data.Cards.Ids != "" {
			sanitized, err := profile.Sanitize()
			if err != nil {
				t.Fatalf("Sanitize returned an error: %v", err)
			}
			err = saveToFile(sanitized, "sanitized_profile.json")
			if err != nil {
				t.Fatalf("saveToFile returned an error: %v", err)
			}
			return
		}
	}
	t.Skip("No profile with card data found to sanitize")
}

// Before running this test, make sure to set the environment variables BESTDORI_API_USER and BESTDORI_API_PSK with valid credentials.
func TestDesanitizeProfile(t *testing.T) {
	if os.Getenv("BESTDORI_API_USER") == "" || os.Getenv("BESTDORI_API_PSK") == "" {
		t.Skip("Environment variables BESTDORI_API_USER and BESTDORI_API_PSK are not set")
	}
	client, err := NewApiWithLogin(t.Context(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK"))
	if err != nil {
		t.Fatalf("NewApiWithLogin returned an error: %v", err)
	}
	profile, err := client.GetUserProfile(t.Context())
	if err != nil {
		t.Fatalf("GetUserProfile returned an error: %v", err)
	}
	if len(profile.Profiles) == 0 {
		t.Skip("GetUserProfile returned no profiles")
	}
	for _, profile := range profile.Profiles {
		if profile.Data.Cards.Ids != "" {
			sanitized, err := profile.Sanitize()
			if err != nil {
				t.Fatalf("Sanitize returned an error: %v", err)
			}
			desanitized, err := sanitized.Desanitize()
			if err != nil {
				t.Fatalf("Desanitize returned an error: %v", err)
			}
			if desanitized.Data.Cards.Ids != profile.Data.Cards.Ids {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Ids, desanitized.Data.Cards.Ids)
			}
			if desanitized.Data.Cards.Eps != nil && !reflect.DeepEqual(desanitized.Data.Cards.Eps, profile.Data.Cards.Eps) {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Eps, desanitized.Data.Cards.Eps)
			}
			if desanitized.Data.Cards.Arts != nil && !reflect.DeepEqual(desanitized.Data.Cards.Arts, profile.Data.Cards.Arts) {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Arts, desanitized.Data.Cards.Arts)
			}
			if desanitized.Data.Cards.Levels != nil && !reflect.DeepEqual(desanitized.Data.Cards.Levels, profile.Data.Cards.Levels) {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Levels, desanitized.Data.Cards.Levels)
			}
			if desanitized.Data.Cards.Skills != nil && !reflect.DeepEqual(desanitized.Data.Cards.Skills, profile.Data.Cards.Skills) {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Skills, desanitized.Data.Cards.Skills)
			}
			if desanitized.Data.Cards.Trains != nil && !reflect.DeepEqual(desanitized.Data.Cards.Trains, profile.Data.Cards.Trains) {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Trains, desanitized.Data.Cards.Trains)
			}
			if desanitized.Data.Cards.Masters != nil && !reflect.DeepEqual(desanitized.Data.Cards.Masters, profile.Data.Cards.Masters) {
				t.Fatalf("Desanitize did not return the original profile. Expected: %+v, Got: %+v", profile.Data.Cards.Masters, desanitized.Data.Cards.Masters)
			}
			return
		}
	}
	t.Skip("No profile with card data found to desanitize")
}

// Before running this test, make sure to set the environment variables BESTDORI_API_USER and BESTDORI_API_PSK with valid credentials.
//
// Due to the time-consuming nature of this test, this test will be skipped unless the environment variable BESTDORI_TEST_EVENTPLAN is set to 1.
//
// A typical run of this test takes about 150 seconds(at the size of 538 cards), depending on the number of cards in the selected profile. The test will be skipped if the account has no profiles with card data.
func TestEventPlanWithProfile(t *testing.T) {
	if os.Getenv("BESTDORI_TEST_EVENTPLAN") != "1" {
		t.Skip("BESTDORI_TEST_EVENTPLAN is not set to 1, skipping test")
	}
	if os.Getenv("BESTDORI_API_USER") == "" || os.Getenv("BESTDORI_API_PSK") == "" {
		t.Skip("Environment variables BESTDORI_API_USER and BESTDORI_API_PSK are not set")
	}
	client, err := NewApiWithLogin(t.Context(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK"))
	if err != nil {
		t.Fatalf("NewApiWithLogin returned an error: %v", err)
	}
	profile, err := client.GetUserProfile(t.Context())
	if err != nil {
		t.Fatalf("GetUserProfile returned an error: %v", err)
	}
	if len(profile.Profiles) == 0 {
		t.Skip("GetUserProfile returned no profiles")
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
	for _, profile := range profile.Profiles {
		if profile.Data.Cards.Ids != "" {
			sanitized, err := profile.Sanitize()
			if err != nil {
				t.Fatalf("Sanitize returned an error: %v", err)
			}
			eventPlan, err := sanitized.GetEventPlan(t.Context(), "311", "306", EventLiveOpts{})
			if err != nil {
				t.Fatalf("GetEventPlan returned an error: %v", err)
			}
			if eventPlan.EventID != "311" {
				t.Fatalf("GetEventPlan returned the wrong event ID. Expected: 311, Got: %s", eventPlan.EventID)
			}
			if len(eventPlan.Team) != 5 {
				t.Fatalf("GetEventPlan returned the wrong team size. Expected: 5, Got: %d", len(eventPlan.Team))
			}
			t.Log(eventPlan)

			if err := saveToFile(eventPlan, "event_plan.json"); err != nil {
				t.Fatalf("saveToFile returned an error: %v", err)
			}
			return
		}
	}
	t.Skip("No profile with card data found to test GetEventPlan")
}

func TestProfileAreaItemOwnershipRoundTrip(t *testing.T) {
	var profile Profile
	if err := json.Unmarshal([]byte(`{"data":{"items":{"Magazine":[1,0,2,null]}}}`), &profile); err != nil {
		t.Fatal(err)
	}
	got, err := profile.Sanitize()
	if err != nil {
		t.Fatal(err)
	}
	if levels := got.Items.areaItemLevelMap(); !reflect.DeepEqual(levels, map[int]int{80: 0}) {
		t.Fatalf("owned items = %v, want only level-one Movie Magazine", levels)
	}
	raw, err := got.Desanitize()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(raw.Data.Items.Magazine)
	if err != nil || string(encoded) != `[1,0,2,null]` {
		t.Fatalf("encoded magazine = %s, %v; want [1,0,2,null]", encoded, err)
	}
}

type eventPlanTransport func(*http.Request) (*http.Response, error)

func (f eventPlanTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestGetEventPlanWithAreaItems(t *testing.T) {
	cards := make(map[string]any)
	for i, card := range []struct {
		character int
		attribute string
		p, t      int
	}{
		{1, "cool", 0, 100}, {1, "cool", 99, 0}, {2, "cool", 30, 0}, {3, "cool", 30, 0},
		{4, "cool", 28, 0}, {5, "cool", 10, 0}, {6, "cool", 20, 0}, {7, "pure", 9999, 0},
	} {
		cards[fmt.Sprint(i+1)] = map[string]any{
			"characterId": card.character, "attribute": card.attribute,
			"stat": map[string]Attribute{"1": {Performance: card.p, Technique: card.t}},
		}
	}
	cardJSON, err := json.Marshal(cards)
	if err != nil {
		t.Fatal(err)
	}
	// References from the public Bestdori master: JP Lv.1 Foot Bath and Acai Bowl each grant 2%;
	// Everyone's Mic grants 1%, and Movie Magazine grants 8% Performance.
	// Reduced level caps and an unavailable item exercise the regional lookup.
	master := `{
		"2":{"level":[1],"targetAttributes":["cool","pure"],"targetBandIds":[2],"performance":{"1":[2]},"technique":{"1":[2]},"visual":{"1":[2]}},
		"66":{"level":[1],"targetAttributes":["cool"],"targetBandIds":[1,2],"performance":{"1":[2]},"technique":{"1":[2]},"visual":{"1":[2]}},
		"57":{"level":[1],"targetAttributes":["cool"],"targetBandIds":[1,2],"performance":{"1":[2]},"technique":{"1":[2]},"visual":{"1":[2]}},
		"73":{"level":[1],"targetAttributes":["cool","pure"],"targetBandIds":[1,2],"performance":{"1":[1]},"technique":{"1":[1]},"visual":{"1":[1]}},
		"80":{"level":[1],"targetAttributes":["cool","pure"],"targetBandIds":[1,2],"performance":{"1":[8]},"technique":{"1":[0]},"visual":{"1":[0]}},
		"81":{"level":[1],"targetAttributes":["cool","pure"],"targetBandIds":[1,2],"performance":{"1":[0]},"technique":{"1":[8]},"visual":{"1":[0]}},
		"97":{"level":[null]}
	}`
	responses := map[string]string{
		"https://bestdori.com/api/events/123.json": `{"attributes":[{"attribute":"cool","percent":10}],"characters":[{"characterId":5,"percent":20}]}`,
		cardsURL: string(cardJSON), areaItemsURL: master,
		charactersURL: `{"1":{"bandId":1},"2":{"bandId":2},"3":{"bandId":2},"4":{"bandId":2},"5":{"bandId":2},"6":{"bandId":2}}`,
	}
	calls := make(map[string]int)
	var profile Profile
	if err := json.Unmarshal([]byte(`{"data":{"items":{"Afterglow":[1,0,6,null],"Everyone":[1,0,6,null],"Plaza":[1,null,1,0,2,null],"Menu":[1,null,1,7,2,null],"Magazine":[2,0,1,null],"MyGO":[1,0,6,null]}}}`), &profile); err != nil {
		t.Fatal(err)
	}
	ids := []uint16{1, 2, 3, 4, 5, 6, 7, 8}
	profile.Data.Cards.Ids = encodeUserProfile(ids)
	profile.Data.Cards.Levels = []int{len(ids), 1}
	profile.api = NewApi(&http.Client{Transport: eventPlanTransport(func(req *http.Request) (*http.Response, error) {
		url := req.URL.String()
		calls[url]++
		body, ok := responses[url]
		if !ok {
			return nil, fmt.Errorf("unexpected request: %s", url)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})})
	sanitized, err := profile.Sanitize()
	if err != nil {
		t.Fatal(err)
	}
	got, err := sanitized.GetEventPlan(t.Context(), "123", "", EventLiveOpts{})
	if err != nil {
		t.Fatal(err)
	}
	// Movie Magazine makes card 2 beat card 1; the event bonus keeps card 6 over card 7.
	if want := []string{"6", "2", "3", "4", "5"}; !reflect.DeepEqual(got.Team, want) {
		t.Errorf("team = %v, want %v", got.Team, want)
	}
	// Everyone beats Afterglow by 0.01 power even though the Afterglow config is evaluated first.
	if want := []EquippedAreaItem{{73, 1}, {66, 1}, {57, 1}, {80, 1}}; !reflect.DeepEqual(got.AreaItems, want) {
		t.Errorf("items = %v, want %v", got.AreaItems, want)
	}
	if got.BasePower != 197 || got.BandPower != 222.61 {
		t.Errorf("base/boosted power = %d/%v, want 197/222.61", got.BasePower, got.BandPower)
	}
	for url := range responses {
		if calls[url] != 1 {
			t.Errorf("%s fetched %d times, want once", url, calls[url])
		}
	}

	profile.Data.Items = ItemsProfile{}
	sanitized, err = profile.Sanitize()
	if err != nil {
		t.Fatal(err)
	}
	got, err = sanitized.GetEventPlan(t.Context(), "123", "", EventLiveOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"6", "1", "3", "4", "5"}; !reflect.DeepEqual(got.Team, want) {
		t.Errorf("team without items = %v, want %v", got.Team, want)
	}
	if len(got.AreaItems) != 0 || got.BasePower != 198 || got.BandPower != 198 {
		t.Errorf("unexpected plan without items: %+v", got)
	}
	if calls[areaItemsURL] != 1 || calls[charactersURL] != 1 {
		t.Error("plan without items made extra area item or character requests")
	}
	if len(got.Ranking) != 0 {
		t.Fatal("plan without a song returned a song ranking")
	}
}

func TestGetEventPlanSongRanking(t *testing.T) {
	cards := make(map[string]any)
	var ids []uint16
	for id := 1; id <= 56; id++ {
		character, power, skillID, attr := max(1, id-51), 10_000-id, 1, "cool"
		if id >= 52 && id <= 55 {
			character, power = id-50, 30_000
		}
		if id >= 49 && id <= 51 {
			skillID = id - 47
		}
		if id == 56 {
			attr = "pure"
		}
		cards[fmt.Sprint(id)] = map[string]any{"characterId": character, "attribute": attr, "skillId": skillID,
			"stat": map[string]Attribute{"1": {Performance: power}}}
		ids = append(ids, uint16(id))
	}
	cardJSON, err := json.Marshal(cards)
	if err != nil {
		t.Fatal(err)
	}
	chart := `[{"type":"BPM","beat":0,"bpm":60},{"type":"System","beat":20,"data":"cmd_fever_start.wav"},
		{"type":"Single","beat":0,"skill":true},{"type":"Single","beat":10,"skill":true},
		{"type":"Single","beat":20,"skill":true},{"type":"Single","beat":30,"skill":true},
		{"type":"Single","beat":40,"skill":true},{"type":"Single","beat":50,"skill":true},
		{"type":"Single","beat":52},{"type":"System","beat":51,"data":"cmd_fever_end.wav"}]`
	responses := map[string]string{
		"https://bestdori.com/api/events/123.json": `{"attributes":[{"attribute":"cool","percent":10}]}`,
		cardsURL:                                string(cardJSON),
		"https://bestdori.com/api/songs/1.json": `{"difficulty":{"3":{"playLevel":26}}}`,
		"https://bestdori.com/api/charts/1/expert.json": chart,
		skillsURL: `{
			"1":{"duration":[1,3]},
			"2":{"duration":[1,3],"activationEffect":{"activateEffectTypes":{"score":{"activateEffectValue":[300,100],"activateCondition":"perfect"}}}},
			"3":{"duration":[1,3],"activationEffect":{"unificationActivateEffectValue":200,"unificationActivateConditionType":"COOL","activateEffectTypes":{
				"score":{"activateEffectValue":[50,50],"activateCondition":"perfect"},"score_rate_up_with_perfect":{}}}},
			"4":{"duration":[1,3],"activationEffect":{"activateEffectTypes":{"score":{"activateEffectValue":[900,900],"activateCondition":"good"}}}}
		}`,
	}
	calls := make(map[string]int)
	profile := Profile{}
	profile.Data.Cards.Ids = encodeUserProfile(ids)
	profile.Data.Cards.Levels = []int{len(ids), 1}
	profile.Data.Cards.Skills = []int{len(ids), 1}
	profile.api = NewApi(&http.Client{Transport: eventPlanTransport(func(req *http.Request) (*http.Response, error) {
		url := req.URL.String()
		calls[url]++
		body, ok := responses[url]
		if !ok {
			return nil, fmt.Errorf("unexpected request: %s", url)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})})
	sanitized, err := profile.Sanitize()
	if err != nil {
		t.Fatal(err)
	}
	var source SongChart
	if err := json.Unmarshal([]byte(chart), &source); err != nil {
		t.Fatal(err)
	}
	perf := 0.8
	peer := SongScoreSkill{Duration: 3 * time.Second, Bonus: 0.25}
	for _, mode := range []Live{LiveFreelance, LiveCoop} {
		t.Run(mode.String(), func(t *testing.T) {
			clear(calls)
			coop := mode == LiveCoop
			opts := EventLiveOpts{LiveType: mode, PerfectRate: &perf, AvgPower: 1_000_000, LastSkill: 2,
				Team: [4]EventLiveTeam{{Skill: "1", Level: 2}, {ResolvedSkill: &peer}, {Skill: "1", Level: 2}, {Skill: "1", Level: 2}}}
			plan, err := sanitized.GetEventPlan(t.Context(), "123", "1", opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(plan.Ranking) != 10 || !slices.Equal(plan.Team, []string{"49", "52", "53", "54", "55"}) {
				t.Fatalf("unexpected winner/ranking: %+v", plan)
			}
			if plan.Ranking[1].Team[0] != "50" || !slices.Equal(plan.Ranking[1].UnmodeledSkillEffects, []string{"score_rate_up_with_perfect"}) {
				t.Fatalf("unexpected second place: %+v", plan.Ranking[1])
			}
			for i, row := range plan.Ranking {
				if slices.Contains(row.Team, "51") || slices.Contains(row.Team, "56") || (i > 0 && plan.Ranking[i-1].AverageScore < row.AverageScore) {
					t.Fatalf("unexpected rank %d: %+v", i+1, row)
				}
			}
			scorer, err := NewSongScorer(*source.ConvertToTimedChart(), 26, SongScoringOptions{PerfectRate: perf, Fever: coop})
			if err != nil {
				t.Fatal(err)
			}
			wantTeam := SongScoreTeam{BandPower: 129951}
			for i := range wantTeam.Skills {
				wantTeam.Skills[i].Duration = 3 * time.Second
			}
			wantTeam.Skills[0].Bonus, wantTeam.Skills[0].PerfectOnly = 3, true
			if coop {
				wantTeam.Skills[2], wantTeam.Encore = peer, 2
			}
			want, err := scorer.ExactScore(wantTeam)
			if err != nil {
				t.Fatal(err)
			}
			winner := plan.Ranking[0]
			if plan.BandPower != wantTeam.BandPower || winner.AverageScore != want.Average || winner.MaxAPScore != want.MaxAP {
				t.Fatalf("winner: %+v, want scores %+v at power %v", winner, want, wantTeam.BandPower)
			}
			for url := range responses {
				if calls[url] != 1 {
					t.Errorf("%s fetched %d times, want once", url, calls[url])
				}
			}
		})
	}
}

func TestEventSongRankingReordersAfterRounding(t *testing.T) {
	var chart TimedChart
	for i := range 6 {
		chart = append(chart, TimedChartSingle{Type: "Single", Time: int64(i) * 1000, Skill: true})
	}
	scorer, err := NewSongScorer(chart, 26, SongScoringOptions{PerfectRate: 1})
	if err != nil {
		t.Fatal(err)
	}
	var skills SkillsMap
	if err := json.Unmarshal([]byte(`{"1":{"duration":[1],"activationEffect":{"activateEffectTypes":{"score":{"activateEffectValue":[90],"activateCondition":"good"}}}},"2":{"duration":[1]}}`), &skills); err != nil {
		t.Fatal(err)
	}
	cards := make(map[int]eventCandidate)
	for id := 1; id <= 10; id++ {
		cards[id] = eventCandidate{skillID: 1 + (id-1)/5, skillLevel: 1}
	}
	// Lineup A estimates higher, but each of its 90% bonuses rounds to zero.
	a := eventLineup{ids: [5]int{1, 2, 3, 4, 5}, power: 3 * powerScale}
	b := eventLineup{ids: [5]int{6, 7, 8, 9, 10}, power: 4 * powerScale}
	ranking, err := scoreEventLineups(t.Context(), defaultApi, []eventLineup{a, b}, []areaItemConfig{{}}, cards, scorer, EventLiveOpts{}, 0, skills, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranking) != 2 || ranking[0].Team[0] != "6" || ranking[0].MaxAPScore != 12 || ranking[1].MaxAPScore != 6 {
		t.Fatalf("unexpected exact ranking: %+v", ranking)
	}
}

func TestShortlistEventLineupsChoosesBestItems(t *testing.T) {
	var candidates []eventCandidate
	for id := 1; id <= 60; id++ {
		candidates = append(candidates, eventCandidate{id: id, character: 1, attribute: "cool", band: 1, stats: Attribute{Performance: 100}})
	}
	for id := 61; id <= 64; id++ {
		candidates = append(candidates, eventCandidate{id: id, character: id, stats: Attribute{Technique: 100}})
	}
	boost := areaItemEffect{bands: []int{1}, attributes: []string{"cool"}, rates: [3]int64{powerScale}}
	got, err := shortlistEventLineups(t.Context(), candidates, []areaItemConfig{{}, {magazine: []areaItemEffect{boost}}, {}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 50 {
		t.Fatalf("got %d distinct lineups, want 50", len(got))
	}
	for i, lineup := range got {
		if lineup.ids != [5]int{i + 1, 61, 62, 63, 64} || lineup.config != 1 || lineup.power != 600*powerScale {
			t.Fatalf("rank %d: %+v", i+1, lineup)
		}
	}
}
