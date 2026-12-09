package config

import (
	"encoding/json"
	"testing"
)

func TestMergeAudioOverridesPreservesExisting(t *testing.T) {
	existing := []byte(`{"screenWidth": 1000, "uiVolume": 1.0}`)
	out, err := mergeAudioOverrides(existing, 0.5, 0.25, 0, true, false)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("result not valid JSON: %v", err)
	}
	// Unrelated local override is preserved.
	if got["screenWidth"] != float64(1000) {
		t.Fatalf("screenWidth = %v, want 1000 (preserved)", got["screenWidth"])
	}
	// Volumes overwritten (including 0 = muted).
	if got["uiVolume"] != 0.5 || got["gameVolume"] != 0.25 || got["musicVolume"] != float64(0) {
		t.Fatalf("volumes = %v/%v/%v, want 0.5/0.25/0",
			got["uiVolume"], got["gameVolume"], got["musicVolume"])
	}
	// Footstep toggles written.
	if got["friendlyFootsteps"] != true || got["enemyFootsteps"] != false {
		t.Fatalf("footsteps = %v/%v, want true/false",
			got["friendlyFootsteps"], got["enemyFootsteps"])
	}
}

func TestMergeAudioOverridesFromEmpty(t *testing.T) {
	out, err := mergeAudioOverrides(nil, 0.8, 0.8, 0.8, false, true)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("result not valid JSON: %v", err)
	}
	if len(got) != 5 || got["uiVolume"] != 0.8 || got["enemyFootsteps"] != true {
		t.Fatalf("unexpected merged result: %v", got)
	}
}

func TestMergeSmoothMovementPreservesExisting(t *testing.T) {
	out, err := mergeSmoothMovementOverride([]byte(`{"uiVolume": 0.3}`), false)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("result not valid JSON: %v", err)
	}
	if got["uiVolume"] != 0.3 || got["smoothMovement"] != false || len(got) != 2 {
		t.Fatalf("unexpected merged result: %v", got)
	}
}

func TestSmoothMovementOnByDefault(t *testing.T) {
	cfg, err := LoadConfig("../../data/config.json")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.SmoothMovement {
		t.Fatal("data/config.json: smoothMovement is off; the shipped default is on")
	}
}
