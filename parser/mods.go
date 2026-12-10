package parser

import (
	"encoding/json"
	"sort"
	"strings"
)

// ModInfo is one entry of the mod list that SML writes into the save header.
type ModInfo struct {
	Reference string `json:"reference"`
	Name      string `json:"name"`
	Version   string `json:"version"`
}

// Mods returns the mods that were loaded when the save was written, sorted by
// name. SML stores them as JSON in the header, e.g.
//
//	{"Version":1,"Mods":[{"Reference":"FicsItCam","Name":"FicsIt-Cam","Version":"1.4.0"}],...}
//
// SML itself isn't in that list. Vanilla saves have an empty string here, and
// we just return nil for those (or if the JSON is broken - not worth failing
// the whole analysis over it).
func (h *SaveHeader) Mods() []ModInfo {
	raw := strings.TrimSpace(h.RawModMetadataString)
	if raw == "" {
		return nil
	}
	var meta struct {
		Mods []struct {
			Reference string `json:"Reference"`
			Name      string `json:"Name"`
			Version   string `json:"Version"`
		} `json:"Mods"`
	}
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		return nil
	}
	mods := make([]ModInfo, 0, len(meta.Mods))
	for _, m := range meta.Mods {
		if m.Name == "" {
			m.Name = m.Reference
		}
		mods = append(mods, ModInfo{Reference: m.Reference, Name: m.Name, Version: m.Version})
	}
	sort.SliceStable(mods, func(i, j int) bool {
		return strings.ToLower(mods[i].Name) < strings.ToLower(mods[j].Name)
	})
	return mods
}
