package verify

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestVerifiedActions(t *testing.T) {
	for _, tc := range []struct {
		id, input, want string
		cost            int
	}{
		{"grid_rush", "jllllllh", "j l", 7},
		{"grid_rush", "j6l", "j 6l", 3},
		{"grid_rush", "jllh5l", "j l h 5l", 6},
		{"change_word_hunter", "ciwbar\x1b", "ciw Text Esc", 7},
		{"change_word_hunter", "ciwsecret\x1buciwbar\x1b", "ciw Text Esc u ciw Text Esc", 18},
		{"slash_hunter", "/z\r", "/ Search Enter", 3},
		{"trial_setup_order", "jjddkP", "j dd k P", 6},
		{"trial_config_value", "ci\"prod\x1b", "ci\" Text Esc", 8},
	} {
		r, err := Run(tc.id, Input{Keys: strings.Split(tc.input, "")})
		var names []string
		cost := 0
		for _, a := range r.Actions {
			names = append(names, a.Key)
			cost += a.Cost
		}
		if err != nil || !r.Verified || strings.Join(names, " ") != tc.want || cost != tc.cost || cost != r.Keys {
			t.Errorf("%s: %+v, %v", tc.id, r.Actions, err)
		}
		data, _ := json.Marshal(r.Actions)
		for _, private := range []string{"secret", "bar", "prod", "\"z\""} {
			if strings.Contains(string(data), private) {
				t.Errorf("%s leaked private input", tc.id)
			}
		}
	}
}

func TestUnknownActionIsOpaque(t *testing.T) {
	for _, modes := range [][]string{nil, {"unknown", "unknown"}} {
		a := describeActions([]string{"j", "x"}, modes)
		if len(a) != 1 || a[0].Key != "Other" || a[0].Cost != 2 {
			t.Fatal(a)
		}
	}
}

func TestCountedActions(t *testing.T) {
	actions := describeActions([]string{"6", "<Right>", "2", "v", "h", "<Esc>", "f", "z"}, []string{"n", "n", "n", "n", "v", "v", "n", "n"})
	if len(actions) != 5 || actions[0].Key != "6Right" || actions[0].Keys[1] != "Right" || actions[1].Key != "2v" || actions[1].Cost != 2 || actions[2].Label != "Extend left" || actions[4].Keys[1] != "Argument" {
		t.Fatal(actions)
	}
}
