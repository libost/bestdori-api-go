package api

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"math"
	"net/http"
	"slices"
)

const areaItemsURL = "https://bestdori.com/api/areaItems/main.5.json"

// UnownedAreaItem represents a null level in a Bestdori profile. A stored level of 0 means Lv.1.
const UnownedAreaItem = -1

// AreaItemLevels is a Bestdori run-length encoded area-item group (count, level pairs).
type AreaItemLevels []int

func (levels *AreaItemLevels) UnmarshalJSON(data []byte) error {
	var values []*int
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	*levels = nil
	for i, value := range values {
		if value != nil {
			*levels = append(*levels, *value)
		} else if i%2 == 1 {
			*levels = append(*levels, UnownedAreaItem)
		} else {
			return fmt.Errorf("null count in area item data")
		}
	}
	return nil
}

func (levels AreaItemLevels) MarshalJSON() ([]byte, error) {
	values := make([]*int, len(levels))
	for i, value := range levels {
		if i%2 == 0 || value != UnownedAreaItem {
			values[i] = &value
		}
	}
	return json.Marshal(values)
}

// EquippedAreaItem identifies a Bestdori area item and its effective in-game level (one-based).
type EquippedAreaItem struct {
	ID    int `json:"id"`
	Level int `json:"level"`
}

type areaItemMaster struct {
	Level            []*int             `json:"level"`
	TargetBands      []int              `json:"targetBandIds"`
	TargetAttributes []string           `json:"targetAttributes"`
	Performance      map[int][]*float64 `json:"performance"`
	Technique        map[int][]*float64 `json:"technique"`
	Visual           map[int][]*float64 `json:"visual"`
}

type areaItemEffect struct {
	EquippedAreaItem
	bands      []int
	attributes []string
	rates      [3]int64
}

type areaItemConfig struct {
	band, attribute, magazine []areaItemEffect
}

func (c areaItemConfig) effects() [3][]areaItemEffect {
	return [3][]areaItemEffect{c.band, c.attribute, c.magazine}
}

func (c areaItemConfig) equipped() []EquippedAreaItem {
	var items []EquippedAreaItem
	for _, group := range c.effects() {
		for _, item := range group {
			items = append(items, item.EquippedAreaItem)
		}
	}
	return items
}

const powerScale = 10_000

// Keep fractional power through the team comparison; Bestdori stacks matching stat rates additively.
func (c areaItemConfig) cardPower(stats Attribute, band int, attribute string) int64 {
	rates := [3]int64{powerScale, powerScale, powerScale}
	for _, group := range c.effects() {
		for _, item := range group {
			if slices.Contains(item.bands, band) && slices.Contains(item.attributes, attribute) {
				for i, rate := range item.rates {
					rates[i] += rate
				}
			}
		}
	}
	return int64(stats.Performance)*rates[0] + int64(stats.Technique)*rates[1] + int64(stats.Visual)*rates[2]
}

// The profile stores one level per item in Bestdori's group order, not sorted by item ID.
func (items *ItemInfo) areaItemGroups() (band, attr, magazine [][]int) {
	return [][]int{items.PoppinParty[:], items.Afterglow[:], items.HelloHappyWorld[:], items.PastelPalettes[:],
			items.Roselia[:], items.RaiseASuilen[:], items.Morfonica[:], items.MyGO[:], items.Everyone[:]},
		[][]int{items.Plaza[:], items.Menu[:]}, [][]int{items.Magazine[:]}
}

func (items *ItemInfo) areaItemLevelMap() map[int]int {
	band, attr, magazine := items.areaItemGroups()
	levels := make(map[int]int)
	for _, groups := range []struct {
		ids    [][]int
		levels [][]int
	}{
		{areaBandIDs, band}, {areaAttributeIDs, attr}, {areaMagazineIDs, magazine},
	} {
		for i, row := range groups.ids {
			for j, id := range row {
				if level := groups.levels[i][j]; level >= 0 {
					levels[id] = level
				}
			}
		}
	}
	return levels
}

var (
	areaBandIDs = [][]int{
		{1, 6, 11, 16, 21, 26, 31}, {2, 7, 12, 17, 22, 27, 32}, {5, 10, 15, 20, 25, 30, 35},
		{3, 8, 13, 18, 23, 28, 33}, {4, 9, 14, 19, 24, 29, 34}, {90, 91, 92, 93, 94, 95, 96},
		{83, 84, 85, 86, 87, 88, 89}, {97, 98, 99, 100, 101, 102, 103}, {73, 74, 75, 76, 77, 78, 79},
	}
	areaAttributeIDs = [][]int{{70, 66, 67, 69}, {56, 57, 58, 60}}
	areaMagazineIDs  = [][]int{{80, 81, 82}}
)

func (a *Api) areaItemMaster(ctx context.Context) (map[int]areaItemMaster, error) {
	resp, err := a.do(ctx, http.MethodGet, areaItemsURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch area items: HTTP %d", resp.StatusCode)
	}
	var master map[int]areaItemMaster
	if err := json.UnmarshalRead(resp.Body, &master); err != nil {
		return nil, err
	}
	return master, nil
}

func buildAreaItemConfigs(levels map[int]int, master map[int]areaItemMaster, region Region) ([]areaItemConfig, error) {
	server := region.Idx()
	if server < 0 || regionHelper(server) != region {
		return nil, fmt.Errorf("invalid area item region %q", region)
	}
	effects := make(map[int]areaItemEffect, len(levels))
	for id, stored := range levels {
		item, ok := master[id]
		if !ok {
			return nil, fmt.Errorf("area item %d not found", id)
		}
		if server >= len(item.Level) || item.Level[server] == nil || *item.Level[server] < 1 {
			continue
		}
		level := min(stored, *item.Level[server]-1) + 1
		effect := areaItemEffect{EquippedAreaItem: EquippedAreaItem{ID: id, Level: level}, bands: item.TargetBands, attributes: item.TargetAttributes}
		for i, table := range [...]map[int][]*float64{item.Performance, item.Technique, item.Visual} {
			row := table[level]
			if server >= len(row) || row[server] == nil || *row[server] < 0 {
				return nil, fmt.Errorf("area item %d has no valid rates for %s at level %d", id, region, level)
			}
			effect.rates[i] = int64(math.Round(*row[server] * 100))
		}
		effects[id] = effect
	}

	choices := func(groups [][]int) [][]areaItemEffect {
		var result [][]areaItemEffect
		for _, ids := range groups {
			var group []areaItemEffect
			for _, id := range ids {
				if effect, ok := effects[id]; ok {
					group = append(group, effect)
				}
			}
			if len(group) > 0 {
				result = append(result, group)
			}
		}
		if len(result) == 0 {
			return [][]areaItemEffect{nil}
		}
		return result
	}
	var configs []areaItemConfig
	bands := choices(areaBandIDs)
	attrs := choices([][]int{{70, 56}, {66, 57}, {67, 58}, {69, 60}})
	magazines := choices([][]int{{80}, {81}, {82}})
	for _, band := range bands {
		for _, attr := range attrs {
			for _, magazine := range magazines {
				configs = append(configs, areaItemConfig{band: band, attribute: attr, magazine: magazine})
			}
		}
	}
	return configs, nil
}
