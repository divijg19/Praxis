package content

import (
	"github.com/divijg19/Praxis/internal/challenge"
)

type Metadata struct {
	Concept     string
	Context     string
	Stage       string
	DerivedFrom []string
}

const (
	stageMovement             = "Movement"
	stageSearch               = "Search"
	stageStructuralNavigation = "Structural Navigation"
	stageEditing              = "Editing"
	stageTextObjects          = "Text Objects"
	stageRegisters            = "Registers"
)

// stages is the single authoritative set used by validation and taxonomy.
var stages = []string{
	stageMovement,
	stageSearch,
	stageStructuralNavigation,
	stageEditing,
	stageTextObjects,
	stageRegisters,
}

var curriculum = map[string]Metadata{
	// Movement
	"grid_rush":          {"hjkl", "grid navigation", stageMovement, nil},
	"utf8_cursor_hunter": {"utf8", "multibyte navigation", stageMovement, nil},
	// Search
	"find_hunter":     {"f", "character search", stageSearch, nil},
	"word_hunter":     {"w", "word motion", stageSearch, nil},
	"line_hunter":     {"j", "line navigation", stageSearch, nil},
	"slash_hunter":    {"/", "forward search", stageSearch, nil},
	"question_hunter": {"?", "backward search", stageSearch, nil},
	"repeat_hunter":   {";", "repeat motion", stageSearch, nil},
	// Structural Navigation
	"paren_hunter":        {"%", "matching delimiters navigation", stageStructuralNavigation, nil},
	"sentence_hunter":     {")", "sentence navigation", stageStructuralNavigation, nil},
	"inner_paren_hunter":  {"i(", "select inside parentheses", stageStructuralNavigation, nil},
	"around_paren_hunter": {"a(", "select around parentheses", stageStructuralNavigation, nil},
	"inner_quote_hunter":  {"i\"", "select inside quotes", stageStructuralNavigation, nil},
	"around_quote_hunter": {"a\"", "select around quotes", stageStructuralNavigation, nil},
	"paragraph_hunter":    {"}", "paragraph navigation", stageStructuralNavigation, nil},
	// Editing
	"delete_character_hunter":  {"x", "delete character", stageEditing, nil},
	"replace_character_hunter": {"r", "replace character", stageEditing, nil},
	"toggle_case_hunter":       {"~", "toggle case", stageEditing, nil},
	"delete_word_hunter":       {"dw", "delete word", stageEditing, nil},
	"change_word_hunter":       {"ciw", "simple word replacement", stageEditing, nil},
	"delete_line_hunter":       {"dd", "delete line", stageEditing, nil},
	"delete_to_end_hunter":     {"d$", "delete to end of line", stageEditing, nil},
	"repeat_change_hunter":     {".", "repeat the last change", stageEditing, nil},
	// Text Objects
	"delete_inner_word_hunter":   {"diw", "delete inside word", stageTextObjects, nil},
	"delete_around_word_hunter":  {"daw", "delete around word", stageTextObjects, nil},
	"delete_inner_paren_hunter":  {"di(", "delete inside parentheses", stageTextObjects, nil},
	"delete_around_paren_hunter": {"da(", "delete around parentheses", stageTextObjects, nil},
	"delete_inner_quote_hunter":  {"di\"", "delete inside quotes", stageTextObjects, nil},
	"delete_around_quote_hunter": {"da\"", "delete around quotes", stageTextObjects, nil},
	"change_inner_paren_hunter":  {"ci(", "change inside parentheses", stageTextObjects, nil},
	"change_inner_quote_hunter":  {"ci\"", "change inside quotes", stageTextObjects, nil},
	"change_around_quote_hunter": {"ca\"", "change including quotes", stageTextObjects, nil},
	// Registers
	"yank_line_hunter":        {"yy", "yank line", stageRegisters, nil},
	"put_before_hunter":       {"P", "put line above", stageRegisters, nil},
	"word_register_hunter":    {"\"a", "store word in register", stageRegisters, nil},
	"register_replace_hunter": {"\"ap", "replace or duplicate content from named register", stageRegisters, nil},
	// Training
	"find_diw_combo":        {"diw", "deletion", stageTextObjects, nil},
	"find_daw_combo":        {"daw", "deletion around", stageTextObjects, nil},
	"find_di_paren_combo":   {"di(", "delete inside parens", stageTextObjects, nil},
	"find_ca_quote_combo":   {"ca\"", "change around quotes", stageTextObjects, nil},
	"find_ciw_combo":        {"ciw", "change word", stageEditing, nil},
	"dw_dot_combo":          {"dw", "delete with repeat", stageEditing, nil},
	"ciw_dot_combo":         {"ciw", "change with repeat", stageEditing, nil},
	"yank_paste_combo":      {"yy", "yank and paste", stageRegisters, nil},
	"dd_paste_combo":        {"dd", "cut and paste", stageRegisters, nil},
	"dd_paste_before_combo": {"dd", "cut and paste before", stageRegisters, nil},
	// Trial
	"trial_log_field":         {"diw", "Find the field, then clear its contents.", stageTextObjects, []string{"find_diw_combo"}},
	"trial_status":            {"ci\"", "Change the text inside the quotes.", stageTextObjects, []string{"find_ca_quote_combo"}},
	"trial_filename":          {"dw", "Repeat a word deletion with the dot command.", stageEditing, []string{"dw_dot_combo"}},
	"trial_title":             {"daw", "Remove a word with its adjacent space.", stageTextObjects, []string{"find_diw_combo", "find_daw_combo"}},
	"trial_jobs":              {"ciw", "Change one value and repeat the edit on each remaining line.", stageEditing, []string{"dw_dot_combo", "ciw_dot_combo"}},
	"trial_config_value":      {"ci\"", "Replace the value while keeping the quotes.", stageTextObjects, []string{"find_ca_quote_combo"}},
	"trial_csv_field":         {"diw", "Clear one field while preserving both commas.", stageTextObjects, []string{"find_diw_combo"}},
	"trial_argument_clear":    {"di(", "Clear the argument inside the parentheses.", stageTextObjects, []string{"find_di_paren_combo"}},
	"trial_heading_cleanup":   {"daw", "Remove the word and its following space.", stageTextObjects, []string{"find_daw_combo"}},
	"trial_services":          {"ciw", "Repeat the change only on matching lines.", stageEditing, []string{"ciw_dot_combo"}},
	"trial_setup_order":       {"dd", "Cut a line and put it below the next call.", stageRegisters, []string{"dd_paste_combo"}},
	"trial_mirror_timeout":    {"yy", "Copy a line and put it under the other header.", stageRegisters, []string{"yank_paste_combo"}},
	"trial_log_order":         {"dd", "Cut the early event and put it above the first line.", stageRegisters, []string{"dd_paste_before_combo"}},
	"trial_preserve_original": {"\"a", "Keep the original in a named register while deleting the local value.", stageRegisters, []string{"yank_paste_combo", "dd_paste_before_combo"}},
	"trial_pipeline_reorder":  {"dd", "Cut the build step and put it before the checks.", stageRegisters, []string{"dd_paste_combo"}},
}

// coreTutorials is the irreducible onboarding: the few exercises that must be
// completed before a learner can improve independently. Once these are done,
// Tutorial has fulfilled its contract and the learner is free to practice.
// Every other Tutorial challenge is optional material they may explore.
var coreTutorials = map[string]bool{
	"grid_rush":                true,
	"find_hunter":              true,
	"slash_hunter":             true,
	"word_hunter":              true,
	"line_hunter":              true,
	"delete_character_hunter":  true,
	"delete_word_hunter":       true,
	"replace_character_hunter": true,
	"change_word_hunter":       true,
	"delete_inner_word_hunter": true,
	"yank_line_hunter":         true,
}

// tutorialTier records the Core/Optional classification for Tutorial-layer
// challenges. Core is the mandatory onboarding; the rest are Optional. It is
// derived once at package load from coreTutorials and the challenge layers.
var tutorialTier = map[string]string{}

func init() {
	for _, id := range allIDs {
		if byID[id].Layer != challenge.LayerTutorial {
			continue
		}
		if coreTutorials[id] {
			tutorialTier[id] = "core"
		} else {
			tutorialTier[id] = "optional"
		}
	}
}

func metadataFor(id string) (Metadata, bool) {
	m, ok := curriculum[id]
	return m, ok
}

// isCoreTutorial reports whether id is part of the mandatory onboarding.
func isCoreTutorial(id string) bool {
	return coreTutorials[id]
}

// Tier returns "core", "optional", or "" for a challenge.
func Tier(id string) string {
	return tutorialTier[id]
}

// CoreTutorialIDs returns the mandatory onboarding challenge IDs.
func CoreTutorialIDs() []string {
	ids := make([]string, 0, len(coreTutorials))
	for _, id := range allIDs {
		if isCoreTutorial(id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// Authored compositions describe instructional coverage, never required learner input.
var operations = map[string][]string{
	"find_diw_combo":          {"f", "diw"},
	"find_daw_combo":          {"f", "daw"},
	"find_di_paren_combo":     {"f", "di("},
	"find_ca_quote_combo":     {"f", `ca"`},
	"find_ciw_combo":          {"f", "ciw"},
	"dw_dot_combo":            {"dw", "."},
	"ciw_dot_combo":           {"ciw", "w", "."},
	"yank_paste_combo":        {"yy", "j", "p"},
	"dd_paste_combo":          {"j", "dd", "p"},
	"dd_paste_before_combo":   {"j", "dd", "P"},
	"trial_log_field":         {"f", "diw"},
	"trial_status":            {`ci"`},
	"trial_filename":          {"dw", ".", "."},
	"trial_title":             {"w", "daw"},
	"trial_jobs":              {"$", "ciw", "j", "$", ".", "j", "$", "."},
	"trial_config_value":      {"ci\""},
	"trial_csv_field":         {"f", "diw"},
	"trial_argument_clear":    {"f", "di("},
	"trial_heading_cleanup":   {"w", "daw"},
	"trial_services":          {"$", "ciw", "j", "$", "."},
	"trial_setup_order":       {"j", "dd", "p"},
	"trial_mirror_timeout":    {"yy", "j", "p"},
	"trial_log_order":         {"dd", "k", "P"},
	"trial_preserve_original": {"\"a", "yy", "j", "dd", "\"a", "P"},
	"trial_pipeline_reorder":  {"dd", "p"},
}

func Prerequisites(id string) []string {
	var deps []string
	for _, op := range operations[id] {
		deps = append(deps, teachers[op])
	}
	return deps
}

var teachers = func() map[string]string {
	out := map[string]string{"p": "yank_line_hunter", "k": "put_before_hunter", "$": "delete_to_end_hunter"}
	for _, c := range exercises {
		if c.Layer == challenge.LayerTutorial {
			out[curriculum[c.ID].Concept] = c.ID
		}
	}
	return out
}()
