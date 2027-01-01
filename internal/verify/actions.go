package verify

import "strings"

// Action only describes keys consumed before the first verified state.
// Text, search patterns and unrecognized input never appear in the labels.
type Action struct {
	Keys  []string `json:"keys"` // Public contributions for one repetition.
	Key   string   `json:"key"`
	Label string   `json:"label"`
	Count int      `json:"count"`
	Cost  int      `json:"cost"`
}

var normalActions = map[string]string{
	"h": "Move left", "j": "Move down", "k": "Move up", "l": "Move right",
	"w": "Next word", "W": "Next WORD", "e": "End of word", "b": "Previous word",
	"0": "Line start", "^": "First nonblank", "$": "Line end", "G": "Go to line",
	"%": "Match delimiter", "}": "Next paragraph", "{": "Previous paragraph",
	")": "Next sentence", "(": "Previous sentence", ";": "Repeat find", ",": "Reverse find",
	"n": "Repeat search", "N": "Reverse search", "~": "Toggle case", "x": "Delete character",
	"X": "Delete previous character", "p": "Put after", "P": "Put before", ".": "Repeat change",
	"u": "Undo", "i": "Insert", "I": "Insert at line start", "a": "Append", "A": "Append at line end",
	"o": "Open line below", "O": "Open line above", "D": "Delete to line end", "C": "Change to line end",
	"s": "Substitute", "J": "Join lines", "R": "Enter Replace mode",
}
var operators = map[string]string{"c": "Change", "d": "Delete", "y": "Copy"}
var objects = map[string]string{"w": "word", "W": "WORD", "(": "parentheses", ")": "parentheses", "\"": "quotes", "'": "single quotes", "[": "brackets", "{": "braces"}
var specialKeys = map[string]string{
	"<Esc>": "Esc", "\x1b": "Esc", "<CR>": "Enter", "\r": "Enter", "<BS>": "Backspace", "\b": "Backspace",
	"<Tab>": "Tab", "\t": "Tab", "<Left>": "Left", "<Right>": "Right", "<Up>": "Up", "<Down>": "Down",
	"<Home>": "Home", "<End>": "End", "<Del>": "Delete",
}

func describeActions(keys, modes []string) []Action {
	var actions []Action
	add := func(key, label string, cost int, raw []string) {
		var parts []string
		repetitions := 1
		switch key {
		case "Text", "Other", "Search":
			parts = []string{label}
			repetitions = cost
		default:
			for j, k := range raw {
				if name := specialKeys[k]; name != "" {
					k = name
				}
				if j == cost-1 && cost > 1 && len(raw[cost-2]) == 1 && strings.Contains("fFtTr", raw[cost-2]) {
					k = "Argument"
				}
				parts = append(parts, k)
			}
		}
		if n := len(actions); n > 0 {
			last := &actions[n-1]
			if last.Key == key && last.Label == label {
				last.Count += repetitions
				last.Cost += cost
				return
			}
		}
		actions = append(actions, Action{Key: key, Label: label, Count: repetitions, Cost: cost, Keys: parts})
	}
	if len(modes) != len(keys) {
		add("Other", "Other input", len(keys), nil)
		return actions
	}
	for i := 0; i < len(keys); {
		key, label, cost := readAction(keys[i:], modes[i:])
		add(key, label, cost, keys[i:i+cost])
		i += cost
	}
	return actions
}

// Use mode observations from the clean replay, never the lesson's solution.
// Only emit literal normal-mode names after matching the entire command.
func readAction(keys, modes []string) (string, string, int) {
	k, m := keys[0], modes[0]
	if name := specialKeys[k]; name != "" {
		return name, name, 1
	}
	if m == "c" {
		return "Search", "Search input", 1
	}
	if m == "i" || m == "R" {
		return "Text", "Typed text", 1
	}
	if m == "v" || m == "V" {
		if label := map[string]string{"h": "Extend left", "l": "Extend right", "j": "Extend down", "k": "Extend up", "w": "Extend by word", "d": "Delete selection", "c": "Change selection", "y": "Copy selection", "x": "Delete selection", "$": "Extend to line end"}[k]; label != "" {
			return k, label, 1
		}
	}
	if m != "n" {
		return "Other", "Other input", 1
	}
	i := 0
	for i < len(keys) && modes[i] == "n" && len(keys[i]) == 1 && keys[i] >= "0" && keys[i] <= "9" && (i > 0 || keys[i] != "0") {
		i++
	}
	if i == len(keys) || modes[i] != "n" {
		return "Other", "Other input", i
	}
	k = keys[i]
	i++
	if name := specialKeys[k]; name != "" {
		return strings.Join(keys[:i-1], "") + name, name, i
	}
	if k == "v" || k == "V" {
		if k == "v" {
			return strings.Join(keys[:i], ""), "Select characters", i
		}
		return strings.Join(keys[:i], ""), "Select lines", i
	}
	if label := normalActions[k]; label != "" {
		return strings.Join(keys[:i], ""), label, i
	}
	if k == "/" || k == "?" {
		label := "Search forward"
		if k == "?" {
			label = "Search backward"
		}
		return strings.Join(keys[:i], ""), label, i
	}
	if i < len(keys) {
		arg := keys[i]
		if verb := operators[k]; verb != "" && modes[i] == "no" {
			if arg == k {
				return strings.Join(keys[:i+1], ""), verb + " line", i + 1
			}
			if (arg == "i" || arg == "a") && i+1 < len(keys) && modes[i+1] == "no" {
				if obj := objects[keys[i+1]]; obj != "" {
					kind := " inside "
					if arg == "a" {
						kind = " around "
					}
					return strings.Join(keys[:i+2], ""), verb + kind + obj, i + 2
				}
			}
			if motion := map[string]string{"w": "word", "e": "to word end", "$": "to line end", "0": "to line start"}[arg]; motion != "" {
				return strings.Join(keys[:i+1], ""), verb + " " + motion, i + 1
			}
		}
		if k == "r" && modes[i] == "R" && specialKeys[arg] == "" {
			return strings.Join(keys[:i], ""), "Replace character", i + 1
		}
		if modes[i] == "n" {
			if k == "g" && arg == "g" {
				return strings.Join(keys[:i+1], ""), "Go to line", i + 1
			}
			if k == "\"" && len(arg) == 1 && arg >= "a" && arg <= "z" {
				return strings.Join(keys[:i+1], ""), "Select register", i + 1
			}
			if label := map[string]string{"f": "Find forward", "F": "Find backward", "t": "Before match", "T": "After match"}[k]; label != "" && specialKeys[arg] == "" {
				return strings.Join(keys[:i], ""), label, i + 1
			}
			// A prefix takes an argument that is not a separate motion.
			if strings.ContainsAny(k, "gzZ[']\"m@`") {
				i++
			}
		}
	}
	return "Other", "Other input", i
}
