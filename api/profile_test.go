package api

import (
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGetEventPlan(t *testing.T) {
	files := fstest.MapFS{
		"api/events/1.json": {Data: []byte(`{"characters":[{"characterId":1,"percent":10},{"characterId":"2","percent":30}],"attributes":[{"attribute":"cool","percent":15}],"eventAttributeAndCharacterBonus":{"pointPercent":10}}`)},
		"api/events/2.json": {Data: []byte(`{}`)},
	}
	profile := SanitizedUserProfile{Server: RegionEN, api: NewApi(&http.Client{Transport: http.NewFileTransportFS(files)})}
	for i, c := range []struct {
		char, power int
		attr        string
	}{
		{1, 1, "cool"}, {1, 999, "happy"}, {2, 20, "happy"}, {3, 5, "cool"},
		{4, 100, "happy"}, {5, 10, "happy"}, {6, 10, "happy"},
	} {
		id := i + 1
		files[fmt.Sprintf("api/cards/%d.json", id)] = &fstest.MapFile{Data: fmt.Appendf(nil, `{"characterId":%d,"attribute":%q,"stat":{"7":{"visual":%d}}}`, c.char, c.attr, c.power)}
		profile.Cards = append(profile.Cards, CardInfo{ID: id, Level: 7})
	}
	for event, team := range map[string][]string{"1": {"1", "3", "4", "5", "6"}, "2": {"2", "5", "3", "6", "7"}} {
		got, err := profile.getEventPlan(t.Context(), event, "", EventLiveOpts{})
		want := &EventPlan{EventID: event, Region: RegionEN, Team: team}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("event %s: got %+v, %v; want %+v", event, got, err, want)
		}
	}
	profile.Cards = profile.Cards[:5] // Five cards but only four characters.
	if _, err := profile.getEventPlan(t.Context(), "1", "", EventLiveOpts{}); err == nil || !strings.Contains(err.Error(), "distinct characters") {
		t.Fatalf("expected insufficient characters error, got %v", err)
	}
	profile.Cards[0].Level++
	if _, err := profile.getEventPlan(t.Context(), "1", "", EventLiveOpts{}); err == nil || !strings.Contains(err.Error(), "level 8") {
		t.Fatalf("expected missing level error, got %v", err)
	}
}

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
	for _, profile := range profile.Profiles {
		if profile.Data.Cards.Ids != "" {
			sanitized, err := profile.Sanitize()
			if err != nil {
				t.Fatalf("Sanitize returned an error: %v", err)
			}
			eventPlan, err := sanitized.getEventPlan(t.Context(), "311", "", EventLiveOpts{})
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
			return
		}
	}
	t.Skip("No profile with card data found to test GetEventPlan")
}
