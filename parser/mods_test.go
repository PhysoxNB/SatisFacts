package parser

import "testing"

func TestHeaderMods(t *testing.T) {
	// Shortened copy of the header JSON from a real modded save.
	h := &SaveHeader{RawModMetadataString: `{"Version":1,"Mods":[` +
		`{"Reference":"NoZFighting","Name":"No Z-Fighting","Version":"1.8.0"},` +
		`{"Reference":"FicsItCam","Name":"FicsIt-Cam","Version":"1.4.0"},` +
		`{"Reference":"MarcioCommonLibs","Name":"","Version":"1.3.11"}],` +
		`"FullMapName":"/Game/FactoryGame/Map/GameLevel01/Persistent_Level.Persistent_Level"}`}

	mods := h.Mods()
	if len(mods) != 3 {
		t.Fatalf("got %d mods, want 3", len(mods))
	}
	want := []ModInfo{
		{Reference: "FicsItCam", Name: "FicsIt-Cam", Version: "1.4.0"},
		{Reference: "MarcioCommonLibs", Name: "MarcioCommonLibs", Version: "1.3.11"},
		{Reference: "NoZFighting", Name: "No Z-Fighting", Version: "1.8.0"},
	}
	for i := range want {
		if mods[i] != want[i] {
			t.Errorf("mod %d = %+v, want %+v", i, mods[i], want[i])
		}
	}
}

func TestHeaderModsVanillaAndBroken(t *testing.T) {
	for _, raw := range []string{"", "   ", "{not json", `{"Version":1}`} {
		h := &SaveHeader{RawModMetadataString: raw}
		if mods := h.Mods(); len(mods) != 0 {
			t.Errorf("%q: got %d mods, want none", raw, len(mods))
		}
	}
}
