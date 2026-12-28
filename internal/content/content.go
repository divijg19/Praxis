package content

import (
	"bytes"
	"crypto/sha256"
	"sort"

	"github.com/divijg19/Praxis/internal/challenge"
)

func All() []challenge.Challenge {
	return []challenge.Challenge{
		{
			ID:     "grid_rush",
			Name:   "Grid Rush",
			Verify: challenge.VerifyCursor,
			Target: "★",
			Content: []string{
				"Move to the star ★: h left, j down, k up, l right.",
				". . . . .",
				". . . ★ .",
				". . . . .",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "find_hunter",
			Name:   "Find Hunter",
			Verify: challenge.VerifyCursor,
			Target: "z",
			Content: []string{
				"Press f then z to find the next z on this line.",
				"",
				"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaz",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "word_hunter",
			Name:   "Word Hunter",
			Verify: challenge.VerifyCursor,
			Target: "★",
			Content: []string{
				"Press w to jump to the next word. Repeat until you reach the star.",
				"",
				"alpha beta gamma delta epsilon ★",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "line_hunter",
			Name:   "Line Hunter",
			Verify: challenge.VerifyCursor,
			Target: "★",
			Content: []string{
				"Move down with j or up with k until the cursor is on the star.",
				"",
				"line one",
				"line two",
				"line three",
				"line four",
				"line five",
				"★ line six",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "paren_hunter",
			Name:   "Paren Hunter",
			Verify: challenge.VerifyCursor,
			Target: ")",
			Content: []string{
				"Press % on the opening parenthesis to jump to its closing partner.",
				"",
				"(                         )",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "sentence_hunter",
			Name:   "Sentence Hunter",
			Verify: challenge.VerifyCursor,
			Target: "S",
			Content: []string{
				"Press ) to jump to the start of the next sentence, Second.",
				"",
				"First! Second. Third.",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "slash_hunter",
			Name:   "Slash Hunter",
			Verify: challenge.VerifyCursor,
			Target: "z",
			Content: []string{
				"Press / to search forward, type z, then press Enter to land on z.",
				"",
				"alpha  bravo  charlie  delta  echo  foxtrot  golf  z",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "question_hunter",
			Name:   "Question Hunter",
			Verify: challenge.VerifyCursor,
			Target: "z",
			Content: []string{
				"Press ? to search backward, type z, then press Enter to land on z.",
				"",
				"alpha  bravo  z",
				"charlie  delta",
				"echo  foxtrot",
				"start here",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "repeat_hunter",
			Name:   "Repeat Hunter",
			Verify: challenge.VerifyCursor,
			Target: "★",
			Content: []string{
				"Find x with fx, repeat with ;, then move right to the star.",
				"",
				"start ---- x -------- x★",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "inner_paren_hunter",
			Name:   "Inner Paren Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use di( to delete the contents and keep the parentheses.",
				"",
				"func(remove)",
			},
			Result: []string{
				"Use di( to delete the contents and keep the parentheses.",
				"",
				"func()",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "around_paren_hunter",
			Name:   "Around Paren Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use da( to remove both parentheses and everything inside them.",
				"",
				"func(remove)",
			},
			Result: []string{
				"Use da( to remove both parentheses and everything inside them.",
				"",
				"func",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "inner_quote_hunter",
			Name:   "Inner Quote Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use di\" to clear the text and keep both quotes.",
				"",
				"\"remove\"",
			},
			Result: []string{
				"Use di\" to clear the text and keep both quotes.",
				"",
				"\"\"",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "around_quote_hunter",
			Name:   "Around Quote Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use da\" to remove the text and both quotes, leaving an empty line.",
				"",
				"\"remove\"",
			},
			Result: []string{
				"Use da\" to remove the text and both quotes, leaving an empty line.",
				"",
				"",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "paragraph_hunter",
			Name:   "Paragraph Hunter",
			Verify: challenge.VerifyCursor,
			Target: "★",
			Content: []string{
				"Use } to jump to the blank line, then j to reach the star.",
				"",
				"The first paragraph",
				"continues across",
				"several lines.",
				"",
				"★ The next paragraph starts here.",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_character_hunter",
			Name:   "Delete Character Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move onto an extra l and press x to delete it. Leave hello.",
				"",
				"helllo",
			},
			Result: []string{
				"Move onto an extra l and press x to delete it. Leave hello.",
				"",
				"hello",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "replace_character_hunter",
			Name:   "Replace Character Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move onto a, press r, then type e to turn hallo into hello.",
				"",
				"hallo",
			},
			Result: []string{
				"Move onto a, press r, then type e to turn hallo into hello.",
				"",
				"hello",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "toggle_case_hunter",
			Name:   "Toggle Case Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Press ~ on each letter to change HELLO to lowercase.",
				"",
				"HELLO",
			},
			Result: []string{
				"Press ~ on each letter to change HELLO to lowercase.",
				"",
				"hello",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_word_hunter",
			Name:   "Delete Word Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move to the start of bravo. Use dw to delete it and its trailing space.",
				"",
				"alpha bravo charlie",
			},
			Result: []string{
				"Move to the start of bravo. Use dw to delete it and its trailing space.",
				"",
				"alpha charlie",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "change_word_hunter",
			Name:   "Change Word Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use ciw to change foo. Type bar in Insert mode, then press Esc.",
				"",
				"foo",
			},
			Result: []string{
				"Use ciw to change foo. Type bar in Insert mode, then press Esc.",
				"",
				"bar",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "utf8_cursor_hunter",
			Name:   "UTF-8 Cursor Hunter",
			Verify: challenge.VerifyCursor,
			Target: "★",
			Content: []string{
				"Use l to move past multi-byte characters to the star ★.",
				"",
				"α β γ ★",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_line_hunter",
			Name:   "Delete Line Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move down to the middle line and use dd to delete that line.",
				"",
				"keep",
				"remove",
				"keep",
			},
			Result: []string{
				"Move down to the middle line and use dd to delete that line.",
				"",
				"keep",
				"keep",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_to_end_hunter",
			Name:   "Delete To End Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move to the space after text. Use d$ to delete through the line end.",
				"",
				"keep this text remove_this_part",
			},
			Result: []string{
				"Move to the space after text. Use d$ to delete through the line end.",
				"",
				"keep this text",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_inner_word_hunter",
			Name:   "Delete Inner Word Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move into the middle word. Use diw to delete it and keep both spaces.",
				"",
				"keep remove keep",
			},
			Result: []string{
				"Move into the middle word. Use diw to delete it and keep both spaces.",
				"",
				"keep  keep",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_around_word_hunter",
			Name:   "Delete Around Word Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move into the middle word. Use daw to remove it and one space.",
				"",
				"keep remove keep",
			},
			Result: []string{
				"Move into the middle word. Use daw to remove it and one space.",
				"",
				"keep keep",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_inner_paren_hunter",
			Name:   "Delete Inner Paren Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move inside the call. Use di( to clear its arguments but keep ().",
				"",
				"draw(x, y)",
			},
			Result: []string{
				"Move inside the call. Use di( to clear its arguments but keep ().",
				"",
				"draw()",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_around_paren_hunter",
			Name:   "Delete Around Paren Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move inside the call. Use da( to leave only the function name.",
				"",
				"func(remove)",
			},
			Result: []string{
				"Move inside the call. Use da( to leave only the function name.",
				"",
				"func",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_inner_quote_hunter",
			Name:   "Delete Inner Quote Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move into the string. Use di\" to leave the quotes empty.",
				"",
				"\"remove\"",
			},
			Result: []string{
				"Move into the string. Use di\" to leave the quotes empty.",
				"",
				"\"\"",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "delete_around_quote_hunter",
			Name:   "Delete Around Quote Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move into the string. Use da\" to remove it, including the quotes.",
				"",
				"\"remove\"",
			},
			Result: []string{
				"Move into the string. Use da\" to remove it, including the quotes.",
				"",
				"",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "change_inner_paren_hunter",
			Name:   "Change Inner Paren Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Move inside the parentheses. Use ci(, type hello, then press Esc.",
				"",
				"func(remove)",
			},
			Result: []string{
				"Move inside the parentheses. Use ci(, type hello, then press Esc.",
				"",
				"func(hello)",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "change_inner_quote_hunter",
			Name:   "Change Inner Quote Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use ci\" to change the quoted text. Type hello, then press Esc.",
				"",
				"\"remove\"",
			},
			Result: []string{
				"Use ci\" to change the quoted text. Type hello, then press Esc.",
				"",
				"\"hello\"",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "yank_line_hunter",
			Name:   "Yank Line Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Use yy to copy this line, then p to paste a copy below it.",
				"",
				"copy me",
			},
			Result: []string{
				"Use yy to copy this line, then p to paste a copy below it.",
				"",
				"copy me",
				"copy me",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "word_register_hunter",
			Name:   "Word Register Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Copy alpha with \"ayiw. Use $ to reach the line end and paste with \"ap.",
				"",
				"alpha-beta-",
			},
			Result: []string{
				"Copy alpha with \"ayiw. Use $ to reach the line end and paste with \"ap.",
				"",
				"alpha-beta-alpha",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "register_replace_hunter",
			Name:   "Register Replace Hunter",
			Verify: challenge.VerifyBuffer,
			Target: "",
			Content: []string{
				"Copy line one with \"ayy. Delete line two with dd, then paste with \"ap.",
				"",
				"correct",
				"wrong",
			},
			Result: []string{
				"Copy line one with \"ayy. Delete line two with dd, then paste with \"ap.",
				"",
				"correct",
				"correct",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "find_diw_combo",
			Name:   "Find + Delete Word",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use f to find d, then diw to remove 'delete' and keep both spaces.",
				"",
				"keep delete keep",
			},
			Result: []string{
				"Use f to find d, then diw to remove 'delete' and keep both spaces.",
				"",
				"keep  keep",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "A word can be selected from inside without touching its edges.", Cost: 1},
				{Text: "Move to a word before acting on what is inside it.", Cost: 2},
			},
		},
		{
			ID:     "find_daw_combo",
			Name:   "Find + Delete Around",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use f to find d, then daw to remove 'delete' and leave one space.",
				"",
				"keep delete keep",
			},
			Result: []string{
				"Use f to find d, then daw to remove 'delete' and leave one space.",
				"",
				"keep keep",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "A word can be removed together with the space around it.", Cost: 1},
				{Text: "Land on the word before choosing the surrounding variant.", Cost: 2},
			},
		},
		{
			ID:     "find_di_paren_combo",
			Name:   "Find + Delete Inside",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use f to find the opening parenthesis, then di( to clear the argument.",
				"",
				"func(remove)",
			},
			Result: []string{
				"Use f to find the opening parenthesis, then di( to clear the argument.",
				"",
				"func()",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "Parentheses define an inside region you can act on.", Cost: 1},
				{Text: "Move to the parentheses before selecting the region inside.", Cost: 2},
			},
		},
		{
			ID:     "find_ca_quote_combo",
			Name:   "Find + Change Around",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use f to find the first quote, then ca\" to replace \"remove\" with hello.",
				"",
				"label=\"remove\"",
			},
			Result: []string{
				"Use f to find the first quote, then ca\" to replace \"remove\" with hello.",
				"",
				"label=hello",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "Quotes define a region you can change around.", Cost: 1},
				{Text: "Include both delimiters in the change and finish in Normal mode.", Cost: 2},
			},
		},
		{
			ID:     "find_ciw_combo",
			Name:   "Find + Change Word",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use f to find d, then ciw to replace the middle word with hello.",
				"",
				"keep delete keep",
			},
			Result: []string{
				"Use f to find d, then ciw to replace the middle word with hello.",
				"",
				"keep hello keep",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "A word can be changed without selecting it first.", Cost: 1},
				{Text: "Move to the word before changing it.", Cost: 2},
			},
		},
		{
			ID:     "dw_dot_combo",
			Name:   "Delete + Repeat",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use dw then . to remove two and three, leaving one and four.",
				"",
				"one two three four",
			},
			Result: []string{
				"Use dw then . to remove two and three, leaving one and four.",
				"",
				"one four",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "One deletion can be repeated for the next word.", Cost: 1},
				{Text: "Repeat the same change instead of retyping it.", Cost: 2},
			},
		},
		{
			ID:     "ciw_dot_combo",
			Name:   "Change + Repeat",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use ciw to change 'one' to 'hello'. Move to 'two' and press . to repeat.",
				"",
				"one two three",
			},
			Result: []string{
				"Use ciw to change 'one' to 'hello'. Move to 'two' and press . to repeat.",
				"",
				"hello hello three",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "A change can be repeated on another word.", Cost: 1},
				{Text: "Repeat the change rather than starting a new one.", Cost: 2},
			},
		},
		{
			ID:     "yank_paste_combo",
			Name:   "Yank + Paste",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use yy on the first line, move down, then p to paste below.",
				"",
				"alpha",
				"beta",
			},
			Result: []string{
				"Use yy on the first line, move down, then p to paste below.",
				"",
				"alpha",
				"beta",
				"alpha",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "Copying a line and placing it below duplicates it.", Cost: 1},
				{Text: "Place the copy after the original line.", Cost: 2},
			},
		},
		{
			ID:     "dd_paste_combo",
			Name:   "Cut + Paste",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use dd on TWO, then p to move it below three.",
				"",
				"one",
				"TWO",
				"three",
			},
			Result: []string{
				"Use dd on TWO, then p to move it below three.",
				"",
				"one",
				"three",
				"TWO",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "Removing a line keeps it available for placement.", Cost: 1},
				{Text: "Place the removed line after the last remaining line.", Cost: 2},
			},
		},
		{
			ID:     "dd_paste_before_combo",
			Name:   "Cut + Paste Before",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Use dd on the second line, then P to paste it before the first.",
				"",
				"first",
				"second",
			},
			Result: []string{
				"Use dd on the second line, then P to paste it before the first.",
				"",
				"second",
				"first",
			},
			Layer: challenge.LayerTraining,
			Hints: []challenge.Hint{
				{Text: "Removing a line keeps it available for placement.", Cost: 1},
				{Text: "Place it before the remaining line instead of after.", Cost: 2},
			},
		},
		// Trial
		{
			ID:     "trial_find_delete",
			Name:   "Find + Delete Trial",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Clear the third field, debug. Keep every comma in place.",
				"",
				"input,log,debug,output",
			},
			Result: []string{
				"Clear the third field, debug. Keep every comma in place.",
				"",
				"input,log,,output",
			},
			Layer: challenge.LayerTrial,
			Hints: []challenge.Hint{
				{Text: "The row still has four fields.", Cost: 1},
				{Text: "The first letter of the unwanted value is unique on this line.", Cost: 2},
				{Text: "An inner word excludes the commas on both sides.", Cost: 3},
			},
		},
		{
			ID:     "trial_find_change",
			Name:   "Find + Change Trial",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Set status to DONE, keeping the quotes and spacing intact.",
				"",
				`status = "pending"`,
			},
			Result: []string{
				"Set status to DONE, keeping the quotes and spacing intact.",
				"",
				`status = "DONE"`,
			},
			Layer: challenge.LayerTrial,
			Hints: []challenge.Hint{
				{Text: "The value is on the right of the equals sign.", Cost: 1},
				{Text: "The two quotes mark the boundaries of one text object.", Cost: 2},
				{Text: "Changing the inner region preserves both delimiters.", Cost: 3},
			},
		},
		{
			ID:     "trial_dot_repeat",
			Name:   "Dot Repeat Trial",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Remove all three draft labels and their spaces. Keep the filename.",
				"",
				"draft draft draft notes.md",
			},
			Result: []string{
				"Remove all three draft labels and their spaces. Keep the filename.",
				"",
				"notes.md",
			},
			Layer: challenge.LayerTrial,
			Hints: []challenge.Hint{
				{Text: "The filename begins after the third space.", Cost: 1},
				{Text: "Each label occupies the same position after the previous deletion.", Cost: 2},
				{Text: "A deletion extending to the next word can be repeated in place.", Cost: 3},
			},
		},
		{
			ID:     "trial_delete_choice",
			Name:   "Delete Choice Trial",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Remove temporary from the title, leaving one space between words.",
				"",
				"Review temporary access rules",
			},
			Result: []string{
				"Remove temporary from the title, leaving one space between words.",
				"",
				"Review access rules",
			},
			Layer: challenge.LayerTrial,
			Hints: []challenge.Hint{
				{Text: "The title should have three words.", Cost: 1},
				{Text: "Removing only the letters leaves a double space.", Cost: 2},
				{Text: "A word with its trailing space forms a single removable region.", Cost: 3},
			},
		},
		{
			ID:     "trial_repeat_choice",
			Name:   "Repeat Choice Trial",
			Verify: challenge.VerifyComposite,
			Content: []string{
				"Set every value to done. Preserve the field names and spacing.",
				"",
				"build = queued",
				"test = running",
				"publish = waiting",
			},
			Result: []string{
				"Set every value to done. Preserve the field names and spacing.",
				"",
				"build = done",
				"test = done",
				"publish = done",
			},
			Layer: challenge.LayerTrial,
			Hints: []challenge.Hint{
				{Text: "Each line has the same separator in a different column.", Cost: 1},
				{Text: "Each value is one word, regardless of its length.", Cost: 2},
				{Text: "The same word change works at the end of each line.", Cost: 3},
			},
		},
		// Additional lessons are appended to preserve published catalog order.
		{
			ID:     "repeat_change_hunter",
			Name:   "Repeat the Last Change",
			Verify: challenge.VerifyBuffer,
			Content: []string{
				"Delete the first ! with x. Press . to repeat that change on the next !.",
				"",
				"!!ready",
			},
			Result: []string{
				"Delete the first ! with x. Press . to repeat that change on the next !.",
				"",
				"ready",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "put_before_hunter",
			Name:   "Put a Line Above",
			Verify: challenge.VerifyBuffer,
			Content: []string{
				"Copy the second line with yy. Move up with k and press P to paste above.",
				"",
				"chapter",
				"divider",
			},
			Result: []string{
				"Copy the second line with yy. Move up with k and press P to paste above.",
				"",
				"divider",
				"chapter",
				"divider",
			},
			Layer: challenge.LayerTutorial,
		},
		{
			ID:     "change_around_quote_hunter",
			Name:   "Change Including Quotes",
			Verify: challenge.VerifyBuffer,
			Content: []string{
				"Use ca\" to replace the text and both quotes. Type true and press Esc.",
				"",
				`enabled="yes"`,
			},
			Result: []string{
				"Use ca\" to replace the text and both quotes. Type true and press Esc.",
				"",
				"enabled=true",
			},
			Layer: challenge.LayerTutorial,
		},
	}
}

// allIDs and byID are derived once from the compiled-in catalog so lookups do
// not rebuild the challenge literals on every call.
var (
	allIDs = func() []string {
		all := All()
		ids := make([]string, 0, len(all))
		for _, c := range all {
			ids = append(ids, c.ID)
		}
		return ids
	}()
	byID = func() map[string]challenge.Challenge {
		m := make(map[string]challenge.Challenge, len(allIDs))
		for _, c := range All() {
			m[c.ID] = c
		}
		return m
	}()
)

func IDs() []string {
	return append([]string(nil), allIDs...)
}

// RoundIDs returns a deterministic, seeded ordering of existing challenge IDs.
// A round is a view over the catalog: it reads no progress, writes no state,
// and depends on neither time nor a mutable random source. Ordering by a digest
// of (seed, id) makes the result stable across Go versions and platforms.
func RoundIDs(seed string, count int) []string {
	ids := IDs()
	if count < 1 {
		return []string{}
	}
	if count > len(ids) {
		count = len(ids)
	}
	digests := make(map[string][sha256.Size]byte, len(ids))
	for _, id := range ids {
		digests[id] = sha256.Sum256([]byte(seed + "\x00" + id))
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := digests[ids[i]], digests[ids[j]]
		if c := bytes.Compare(a[:], b[:]); c != 0 {
			return c < 0
		}
		return ids[i] < ids[j]
	})
	return ids[:count]
}

func Exists(id string) bool {
	_, ok := byID[id]
	return ok
}

// LayerFor returns the layer of a registered challenge, or "" if unknown.
func LayerFor(id string) string {
	c, ok := byID[id]
	if !ok {
		return ""
	}
	return c.Layer
}
