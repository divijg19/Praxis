-- Learner journey harness for Praxis
-- Validates the EXPERIENCE (navigation, recovery, solving, completion),
-- not just content correctness (that is tools/replay/replay.lua's job).
-- Run via: go run ./tools/verify (PRAXIS_BIN / PRAXIS_VERIFY_DATA may be set by it)

local self = debug.getinfo(1, "S").source:sub(2)
local ROOT = vim.fn.fnamemodify(self, ":h:h:h")
vim.opt.runtimepath:prepend(ROOT .. "/nvim")
local util = require("praxis.util")
local bin = util.bin()
local trace = util.trace
vim.cmd("runtime plugin/praxis.lua")
local data_home = vim.env.PRAXIS_VERIFY_DATA or "/tmp/praxis_journey"
vim.env.XDG_DATA_HOME = data_home
vim.env.XDG_CONFIG_HOME = data_home .. "/cfg"
if vim.env.PRAXIS_BIN then
  vim.env.PATH = vim.fn.fnamemodify(vim.env.PRAXIS_BIN, ":h") .. ":" .. vim.env.PATH
end

local results = {}
local function ok(name, cond)
  print((cond and "PASS " or "FAIL ") .. name)
  results[name] = cond
end

local function snap()
  return table.concat(vim.api.nvim_buf_get_lines(vim.api.nvim_get_current_buf(), 0, -1, false), "\n")
end
local function has(t, p) return t:match(p) ~= nil end
local function count_praxis()
  local n = 0
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    if util.is_scratch(b) then
      n = n + 1
    end
  end
  return n
end
local function press(k)
  vim.cmd("normal " .. k)
end

-- Drive the current challenge buffer through the product's validation
-- autocmds for representative cursor, buffer, composite and Trial modes.
local function solve(id)
  local d = util.describe(id)
  local tr = trace(id)
  if type(d) ~= "table" or type(tr) ~= "table" or type(d.content) ~= "table" then return false end
  local row = math.max(1, math.min(tr.start_row, #d.content))
  local line = d.content[row] or ""
  local col = math.max(0, math.min(tr.start_col, #line))
  vim.api.nvim_win_set_cursor(0, { row, col })
  vim.api.nvim_feedkeys(tr.keys, "ntx", true)
  if d.verify == "cursor" then
    vim.cmd("doautocmd CursorMoved")
  else
    vim.cmd("doautocmd TextChanged")
  end
  return has(snap(), "Run verified%.")
end

-- 1. reset -> onboarding (fresh learner)
vim.fn.system({ bin, "reset", "--yes" })
util.invoke("")
ok("onboarding", has(snap(), "Welcome to Praxis%."))
ok("onboarding_single_action", has(snap(), "%[Enter%] Start Onboarding%.") and not has(snap(), "%[e%] Explore%."))
press("e")
ok("catalog_open", has(snap(), "Praxis Catalog"))
press("q")
ok("catalog_return", has(snap(), "Welcome to Praxis%."))

-- 1b. a seeded round is a deterministic, valid view over catalog IDs.
local round_ids = util.systemlist({ "round", "journey-seed", "--count", "3" }) or {}
local round_again = util.systemlist({ "round", "journey-seed", "--count", "3" }) or {}
local catalog_ids = util.systemlist({ "catalog", "--ids" }) or {}
local known_ids = {}
for _, id in ipairs(catalog_ids) do known_ids[id] = true end
local round_valid = #round_ids == 3
for _, id in ipairs(round_ids) do
  if not known_ids[id] then round_valid = false end
end
ok("round_deterministic", table.concat(round_ids, ",") == table.concat(round_again, ","))
ok("round_ids_valid", round_valid)
local first_round = round_ids[1]
local round_openable = false
if first_round then
  util.invoke(first_round)
  local round_desc = util.describe(first_round)
  local round_lines = vim.api.nvim_buf_get_lines(vim.api.nvim_get_current_buf(), 0, -1, false)
  round_openable = round_desc ~= nil and round_lines[1] == round_desc.content[1]
  press("q")
end
ok("round_id_openable", round_openable)

-- 2. cursor Tutorial: solve via real keystrokes, then continue
util.invoke("grid_rush")
ok("cursor_tutorial_open", has(snap(), "h left, j down, k up, l right"))
ok("cursor_tutorial_solved", solve("grid_rush"))
ok("cursor_tutorial_result", has(snap(), "Run verified%."))
ok("tutorial_result_no_metrics", not has(snap(), "Edits:"))
press("<CR>")
ok("cursor_tutorial_continue", not has(snap(), "Unknown challenge") and not has(snap(), "executable not found"))

-- 3. buffer Tutorial: solve via real validation path, then escape
util.invoke("delete_character_hunter")
ok("buffer_tutorial_open", has(snap(), "press x to delete it"))
ok("buffer_tutorial_solved", solve("delete_character_hunter"))
ok("buffer_tutorial_result", has(snap(), "Run verified%."))
-- The solve path records the completion through the real praxis binary; verify
-- progress was actually persisted and not silently dropped.
local persisted = vim.fn.systemlist({ bin, "stats", "delete_character_hunter" })
local saved = false
for _, l in ipairs(persisted) do
  if l:match("^Completions: (%d+)") and tonumber(l:match("(%d+)")) >= 1 then saved = true end
end
ok("buffer_tutorial_persisted", saved)
press("q")
ok("buffer_tutorial_escape", has(snap(), "So far:"))
local core_total = "0"
for _, line in ipairs(util.systemlist({ "stats" }) or {}) do
  local n = line:match("^Tutorial: %d+/(%d+) core")
  if n then core_total = n end
end
ok("hub_tutorial_status", has(snap(), "Tutorial: %d+/" .. core_total .. " core%. Finish Core"))

-- 3b. `r` must remain available as a taught Vim command, not a retry key.
util.invoke("replace_character_hunter")
ok("replace_key_not_intercepted", solve("replace_character_hunter"))
-- Retry from the result screen must release `r` back to Vim.
press("r")
ok("retry_releases_r", solve("replace_character_hunter"))
press("q")

-- 3c. authored hints: cost-only preview, explicit reveal, and the reveal
-- mapping must not alter the challenge buffer.
util.invoke("find_diw_combo")
local preview = util.hint("find_diw_combo", 1, true) or {}
ok("hint_preview", preview.cost == 1 and preview.text == nil)
local revealed = util.hint("find_diw_combo", 1, false) or {}
ok("hint_reveal", has(revealed.text or "", "A word can be selected")
  and vim.fn.maparg("<Leader>h", "n") ~= "")
local hinted_desc = util.describe("find_diw_combo")
ok("hint_solve_par", solve("find_diw_combo") and has(snap(), "Keys: " .. hinted_desc.par))
press("r")
local state_json = table.concat(vim.fn.systemlist({ bin, "stats", "--json" }) or {}, "")
ok("hint_reset_on_retry", not state_json:find("revealed_hints", 1, true))
press("q")

-- 3d. real <Leader>h presses: two taps reveal a rung, and neither tap may
-- pollute the key log that the verifier replays.
util.invoke("find_diw_combo")
local leader_h = vim.api.nvim_replace_termcodes("<Leader>h", true, true, true)
vim.api.nvim_feedkeys(leader_h, "mxt", false)
vim.wait(150)
vim.api.nvim_feedkeys(leader_h, "mxt", false)
vim.wait(150)
local keyed_state = table.concat(vim.fn.systemlist({ bin, "stats", "--json" }) or {}, "")
ok("hint_key_reveal_persisted", keyed_state:find('"find_diw_combo":1', 1, true) ~= nil)
local keyed_desc = util.describe("find_diw_combo")
ok("hint_key_solve_par", solve("find_diw_combo") and has(snap(), "Keys: " .. keyed_desc.par))
ok("hint_key_cost_in_result", has(snap(), "Hints: %+1 key%-equivalents"))
press("r")
press("q")

-- 4. Training (composite): solve, then escape
util.invoke("find_diw_combo")
ok("training_open", has(snap(), "diw.*keep both spaces%."))
ok("training_solved", solve("find_diw_combo"))
ok("training_result", has(snap(), "Run verified%."))
press("q")
ok("training_escape", has(snap(), "So far:"))

-- 5. Trial: solve, then escape
util.invoke("trial_find_delete")
ok("trial_open", has(snap(), "Clear the third field"))
ok("trial_solved", solve("trial_find_delete"))
ok("trial_result", has(snap(), "Run verified%."))
press("q")
ok("trial_escape", has(snap(), "So far:"))

-- 5b. Report verified keys and marks without an edit-count metric.
util.invoke("find_diw_combo")
ok("verified_metrics", solve("find_diw_combo") and has(snap(), "Keys: 5")
  and has(snap(), "Marks:") and not has(snap(), "Edits:"))
press("q")

-- 5c. Insert-mode changes include the return to Normal mode.
util.invoke("find_ciw_combo")
ok("insert_mode_verified_keys", solve("find_ciw_combo") and has(snap(), "Keys: " .. util.describe("find_ciw_combo").par))
press("q")

-- 6. mid-challenge escape from a fresh challenge (recovery)
util.invoke("grid_rush")
press("q")
ok("mid_challenge_escape", has(snap(), "So far:"))

-- Exercise capture without dev-mode input allowances. Switching context
-- ends the attempt even when a split shows the same challenge buffer.
local dev = vim.env.PRAXIS_DEV
vim.env.PRAXIS_DEV = nil
local listeners = vim.on_key()
local function mapped(keys)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(keys, true, true, true), "mxt", false)
end

do
  local hint, echo = util.hint, vim.api.nvim_echo
  local message, calls, failure = "", "", nil
  vim.api.nvim_echo = function(parts) message = parts[1][1] end
  util.hint = function(id, level, preview)
    calls = calls .. (preview and "P" or "R") .. level
    if failure == "missing" then return nil end
    if failure == "empty" then return {} end
    if failure == "lost" then
      local result = hint(id, level, preview)
      result.text = nil
      return result
    end
    if failure then
      local result = { level = 1, count = 2, cost = 1, total_cost = 1 }
      result[failure] = 9
      return result
    end
    return hint(id, level, preview)
  end
  local function tap() mapped("<Leader>h") end
  local function progress() return table.concat(util.systemlist({ "stats", "--json" }), "") end
  util.invoke("find_diw_combo")
  local before = progress()
  for _, kind in ipairs({ "missing", "empty", "level", "count", "cost", "total_cost", "text" }) do
    failure, calls = kind, ""
    tap()
    ok(kind .. "_preview_feedback", has(message, "Could not preview"))
    failure = nil
    tap()
    ok(kind .. "_requires_preview", calls == "P1P1" and has(message, "total %+1") and has(message, "<leader>h: reveal"))
    failure = kind
    tap()
    ok(kind .. "_reveal_feedback", calls == "P1P1R1" and has(message, "Could not confirm"))
  end
  failure, calls = nil, ""
  tap()
  mapped("l")
  tap()
  ok("editing_cancels_preview", calls == "P1P1" and before == progress())
  mapped("<Leader>r")
  tap()
  ok("retry_cancels_preview", calls == "P1P1P1")
  vim.cmd("split")
  vim.cmd("close")
  tap()
  ok("interruption_blocks_hint", calls == "P1P1P1")
  mapped("<Leader>r")
  calls = ""
  tap()
  failure = "lost"
  tap()
  ok("lost_reveal_after_save", has(message, "Cost may be saved") and progress():find('"find_diw_combo":1', 1, true))
  failure = nil
  calls = ""
  tap()
  tap()
  ok("confirmed_first_hint", calls == "P1R1" and has(message, "A word can be selected"))
  tap()
  ok("second_hint_preview", has(message, "%+2") and has(message, "total %+3"))
  tap()
  tap()
  ok("hint_exhausted", calls == "P1R1P2R2" and has(message, "All 2 hints revealed. Total cost: %+3")
    and progress():find('"find_diw_combo":2', 1, true))
  mapped("fddiw")
  vim.cmd("doautocmd TextChanged")
  tap()
  ok("hint_cost_and_capture", calls == "P1R1P2R2" and has(snap(), "Keys: 5") and has(snap(), "Hints: %+3")
    and has(snap(), "Marks: %*%-%-"))
  mapped("r")
  calls = ""
  tap()
  mapped("fddiw")
  vim.cmd("doautocmd TextChanged")
  tap()
  ok("preview_only_solve", calls == "P1" and has(snap(), "Marks: %*%*%*") and not has(snap(), "Hints:"))
  util.invoke("trial_find_delete")
  calls = ""
  for _ = 1, 7 do tap() end
  ok("trial_hint_ladder", calls == "P1R1P2R2P3R3" and has(message, "All 3 hints revealed. Total cost: %+6"))
  mapped("<Leader>r")
  util.hint, vim.api.nvim_echo = hint, echo
  press("q")
end

do
  local send, start, echo = util.send, util.praxis, vim.api.nvim_echo
  local prompt
  vim.api.nvim_echo = function(parts) prompt = parts[1][1] end
  util.invoke("grid_rush")
  vim.api.nvim_echo = echo
  ok("active_controls", has(prompt, "Retry") and not has(prompt, "Continue") and not has(prompt, "Hint"))
  ok("tutorial_no_hint_mapping", vim.fn.maparg("<Leader>h", "n") == "")
  local function reach_target()
    vim.api.nvim_feedkeys("jllllll", "ntx", false)
    vim.cmd("doautocmd CursorMoved")
  end
  local cases = {
    rejected = '{"verified":false,"reason":"Replay rejected"}',
    missing = false, malformed = "{", incomplete = '{"verified":true}',
  }
  for field, value in pairs({ verified = 1, keys = 0, par = "1", marks = 4, hint_cost = -1, completions = 1.5 }) do
    local result = { verified = true, keys = 7, par = 7, marks = 3, hint_cost = 0, completions = 1 }
    result[field] = value
    cases[field] = vim.fn.json_encode(result)
    result[field] = nil
    cases["missing_" .. field] = vim.fn.json_encode(result)
  end
  for name, raw in pairs(cases) do
    local calls = 0
    util.send = function()
      calls = calls + 1
      vim.cmd("doautocmd CursorMoved")
      return raw or nil
    end
    reach_target()
    vim.cmd("doautocmd CursorMoved")
    local card = snap()
    mapped("<CR>")
    local rejected = name == "rejected"
    ok("blocked_" .. name, calls == 1 and card == snap() and vim.on_key() == listeners
      and has(card, rejected and "Replay rejected" or "Check your progress")
      and has(card, "No completion") == rejected and not has(card, "Continue"))
    mapped("<Leader>r")
  end
  util.send = send
  util.praxis = function() return false end
  mapped("<Leader>r")
  util.praxis = start
  mapped("<CR>")
  ok("blocked_failed_retry", has(snap(), "Couldn't record") and vim.on_key() == listeners)
  mapped("<Leader>r")
  reach_target()
  ok("clean_recovery", has(snap(), "Run verified%."))
  local result_buf = vim.api.nvim_get_current_buf()
  mapped("<CR>")
  ok("verified_continue", vim.api.nvim_get_current_buf() ~= result_buf and vim.on_key() == listeners + 1)
  press("q")
end
local capture = require("praxis.keylog").start(vim.api.nvim_get_current_buf())
vim.cmd("noautocmd new")
vim.api.nvim_feedkeys("ll", "ntx", false)
local outside = capture.stop()
ok("foreign_input_excluded", #outside.keys == 0 and outside.tainted)
vim.cmd("noautocmd close")
for _, kind in ipairs({ "buffer", "window", "tab" }) do
  util.invoke("grid_rush")
  local challenge = vim.api.nvim_get_current_buf()
  ok(kind .. "_capture_active", vim.on_key() == listeners + 1)
  if kind == "buffer" then
    vim.api.nvim_set_current_buf(vim.api.nvim_create_buf(false, true))
  elseif kind == "window" then
    vim.cmd("split")
  else
    vim.cmd("tabnew")
  end
  ok(kind .. "_capture_stopped", vim.on_key() == listeners)
  vim.api.nvim_feedkeys("ll", "ntx", false)
  if kind == "buffer" then
    vim.api.nvim_set_current_buf(challenge)
  elseif kind == "window" then
    vim.cmd("close")
  else
    vim.cmd("tabclose")
  end
  mapped("<CR>")
  ok(kind .. "_interrupted", has(snap(), "Practice interrupted") and vim.on_key() == listeners)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes("<Leader>r", true, true, true), "mxt", false)
  vim.api.nvim_feedkeys("jllllll", "ntx", false)
  vim.cmd("doautocmd CursorMoved")
  ok(kind .. "_typed_retry", has(snap(), "Run verified%.") and vim.on_key() == listeners)
  press("q")
end
vim.env.PRAXIS_DEV = dev

-- 6b. interrupted session: re-entering Praxis must not orphan buffers
util.invoke("grid_rush")
util.invoke("")
ok("no_orphan_buffers", count_praxis() == 1)

-- 6c. a real file whose name contains "Praxis" must never be force-deleted.
local user_buf = vim.api.nvim_create_buf(false, false)
vim.api.nvim_buf_set_name(user_buf, "/tmp/PraxisNotes.md")
vim.api.nvim_buf_set_lines(user_buf, 0, -1, false, { "unsaved user work" })
vim.api.nvim_set_option_value("modified", true, { buf = user_buf })
vim.api.nvim_set_current_buf(user_buf)
util.invoke("")
ok("user_buffer_preserved", vim.api.nvim_buf_is_valid(user_buf)
  and vim.api.nvim_get_option_value("modified", { buf = user_buf }))

-- A clean file named exactly "Praxis" must be kept; our buffer gets a unique name.
local clean_buf = vim.api.nvim_create_buf(false, false)
vim.api.nvim_buf_set_name(clean_buf, "/tmp/praxis-clean/Praxis")
vim.api.nvim_set_current_buf(clean_buf)
util.invoke("")
local unique_scratch = false
for _, b in ipairs(vim.api.nvim_list_bufs()) do
  if vim.fn.fnamemodify(vim.api.nvim_buf_get_name(b), ":t") == "Praxis 2" then
    unique_scratch = true
  end
end
ok("clean_user_buffer_preserved", vim.api.nvim_buf_is_valid(clean_buf) and unique_scratch)
press("q")
pcall(vim.api.nvim_buf_delete, clean_buf, { force = true })

-- Names and buftype alone do not confer ownership, even for hidden buffers.
local notes = vim.api.nvim_create_buf(false, true)
vim.api.nvim_buf_set_name(notes, "Praxis notes")
vim.api.nvim_buf_set_lines(notes, 0, -1, false, { "personal notes" })
vim.bo[notes].modified = true
local collision = vim.api.nvim_create_buf(false, true)
vim.api.nvim_buf_set_name(collision, "Praxis")
vim.api.nvim_buf_set_lines(collision, 0, -1, false, { "unrelated" })
vim.bo[collision].modified = false
vim.api.nvim_set_current_buf(notes)
util.invoke("")
ok("scratch_collision", vim.fn.fnamemodify(vim.api.nvim_buf_get_name(0), ":t") == "Praxis 2")
util.invoke("grid_rush")
press("q")
ok("one_owned_surface", count_praxis() == 1)
press("q")
ok("scratch_return", vim.api.nvim_get_current_buf() == notes and count_praxis() == 0)
for b, text in pairs({ [notes] = "personal notes", [collision] = "unrelated" }) do
  ok("preserve_" .. text, vim.api.nvim_buf_is_loaded(b)
    and vim.api.nvim_buf_get_lines(b, 0, -1, false)[1] == text and not util.is_scratch(b))
end

-- 7. invalid challenge id -> recovery screen, not Lua error
util.invoke("does_not_exist")
ok("invalid_id_recovery", has(snap(), "That challenge doesn't exist%."))

-- Only trace lookup needs development privileges. Run all traces through
-- the live mappings, capture, verification and persistence path as a learner.
local traces = {}
for _, id in ipairs(catalog_ids) do
  traces[id] = assert(trace(id))
end
vim.env.PRAXIS_DEV = nil
for _, id in ipairs(catalog_ids) do
  util.invoke(id)
  local d = util.describe(id)
  vim.api.nvim_feedkeys(traces[id].keys, "mtx", true)
  vim.cmd(d.verify == "cursor" and "doautocmd CursorMoved" or "doautocmd TextChanged")
  local progress = vim.fn.json_decode(table.concat(util.systemlist({ "stats", "--json" }), "\n"))
  local last = progress.events[#progress.events]
  ok("typed_" .. id, has(snap(), "Run verified%.") and last.id == id and last.keys == d.par)
end
vim.env.PRAXIS_DEV = dev
vim.fn.system({ bin, "reset", "--yes" })

-- 7b. completing Core produces the Training transition message.
-- Core IDs come from the CLI so the harness cannot drift from the catalog.
local core_ids = vim.fn.systemlist({ bin, "catalog", "--core" })
for _, id in ipairs(core_ids) do
  vim.fn.system({ bin, "dev", "mark-complete", id, "3" })
end
util.invoke("")
ok("training_transition", has(snap(), "Onboarding complete%. Training composes what you learned"))

-- 8. force completion of the full catalog, then completion screen
local guard = 0
while guard < 300 do
  local nid = vim.fn.systemlist({ bin, "next" })[1] or ""
  if nid == "" then break end
  vim.fn.system({ bin, "dev", "mark-complete", nid, "3" })
  guard = guard + 1
end
util.invoke("")
ok("completion_shown", has(snap(), "Curriculum complete%."))
local completed_total = "0"
for _, line in ipairs(util.systemlist({ "stats" }) or {}) do
  local n = line:match("^Challenges Completed: (%d+)/(%d+)")
  if n then completed_total = n end
end
ok("completion_progress", has(snap(), "So far: " .. completed_total .. " challenges completed%."))

-- 9. completion review opens a challenge, then escape
press("r")
ok("completion_review", not has(snap(), "doesn't exist"))
press("q")
ok("completion_escape", has(snap(), "So far:") or not has(vim.fn.bufname("%"), "Praxis"))

-- 9b. corrupt progress -> recovery, never a false "complete" Hub.
util.invoke("grid_rush")
vim.fn.writefile({ "{broken" }, data_home .. "/praxis/progress.json")
vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes("<Leader>r", true, true, true), "mxt", false)
ok("failed_retry_stops_capture", has(snap(), "Couldn't record this retry") and vim.on_key() == listeners)
util.invoke("")
ok("corrupt_progress_recovery", has(snap(), "couldn't read your progress%.")
  and has(snap(), "corrupt progress file") and has(snap(), "no new backup saved"))
vim.fn.system({ bin, "reset", "--yes" })

-- 9c. unsupported version -> recovery, never a false "complete" Hub.
vim.fn.writefile({ '{"format":99,"entries":{}}' }, data_home .. "/praxis/progress.json")
util.invoke("")
ok("unknown_version_recovery", has(snap(), "couldn't read your progress%.")
  and has(snap(), "unsupported progress format 99") and has(snap(), "backup saved to"))
vim.fn.system({ bin, "reset", "--yes" })

-- 10. missing binary -> recovery screen (graceful, no false completion)
vim.fn.system({ bin, "reset", "--yes" })
vim.env.PRAXIS_BIN = nil
vim.env.PATH = "/usr/local/bin:/usr/bin:/bin"
util.invoke("")
ok("missing_binary_recovery", has(snap(), "Praxis isn't installed%."))

local failed = false
for _, passed in pairs(results) do
  if not passed then
    failed = true
    break
  end
end
if failed then
  vim.cmd("cquit 1")
else
  vim.cmd("qa!")
end
