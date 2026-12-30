local M = {}

-- Canonical invocation name. The CLI binary and the Neovim entry point share
-- this lowercase name. Vim requires user commands to start with an uppercase
-- letter, so the Neovim command is derived from it at that single boundary.
M.name = "praxis"

function M.command()
  local name = M.name:gsub("^%l", string.upper)
  return name
end

-- Run the Neovim entry point. All internal invocations go through here so the
-- command name cannot drift from the canonical lowercase name.
function M.invoke(args)
  local suffix = args and args ~= "" and (" " .. args) or ""
  vim.cmd(M.command() .. suffix)
end

-- The certification gate injects an absolute binary path; interactive use
-- falls back to `praxis` on $PATH. Every CLI call must go through here.
function M.bin()
  return vim.env.PRAXIS_BIN or "praxis"
end

function M.is_scratch(buf)
  return vim.api.nvim_buf_is_valid(buf)
    and vim.b[buf].praxis_owned == true
    and vim.api.nvim_get_option_value("buftype", { buf = buf }) == "nofile"
end

function M.close(buf)
  if M.is_scratch(buf) then
    pcall(vim.api.nvim_buf_delete, buf, { force = true })
  end
end

local guidance = {
  unknown = "That challenge doesn't exist.",
  usage = "Update the Praxis binary and plugin together.",
  permission = "Check permissions on the Praxis data directory.",
  locked = "Progress is busy. Wait for the other writer, then retry.",
  superseded = "This attempt was replaced or reset. Retry the challenge.",
  verifier_missing = "Verification needs nvim on PATH.",
  replay = "Clean replay failed. Check your Neovim installation.",
}

local malformed = "Praxis returned an invalid response. Check the binary and plugin versions."

local protocol = 1
local function request(args, input)
  local ok, result = pcall(function()
    return vim
      .system(vim.list_extend({ M.bin() }, args), {
        stdin = input,
        env = { PRAXIS_ERRORS = "json", PRAXIS_PROTOCOL = tostring(protocol) },
        text = true,
      })
      :wait(35000)
  end)
  if not ok then
    return nil, "Could not launch Praxis. Check PRAXIS_BIN and PATH."
  end
  if result.code == 0 and result.signal == 0 then
    return result.stdout or ""
  end
  local stderr = vim.trim(result.stderr or "")
  local decoded, problem = pcall(vim.json.decode, stderr)
  if decoded and type(problem) == "table" and type(problem.message) == "string" then
    stderr = guidance[problem.code] or problem.message
  end
  if stderr == "" then
    return nil, "Praxis did not respond. Check the installation."
  end
  return nil, vim.fn.strcharpart((stderr:gsub("%c+", " ")), 0, 600)
end

function M.json(args)
  local raw, problem = request(args)
  if not raw then
    return nil, problem
  end
  local ok, data = pcall(vim.json.decode, raw)
  if not ok or type(data) ~= "table" then
    return nil, malformed
  end
  if (args[1] == "status" or args[1] == "describe" or args[1] == "start") and data.protocol ~= protocol then
    return nil, "Incompatible Praxis versions. Update the binary and plugin together."
  end
  return data
end

-- Reject the entire list before any row becomes actionable.
function M.items(args)
  local items, problem = M.json(args)
  if not items then
    return nil, problem
  end
  if not vim.islist(items) or #items == 0 then
    return nil
  end
  local seen = {}
  for _, item in ipairs(items) do
    if
      type(item) ~= "table"
      or type(item.id) ~= "string"
      or not item.id:match("^[%w_]+$")
      or seen[item.id]
      or type(item.name) ~= "string"
      or not item.name:find("%S")
      or item.name:find("%c")
    then
      return nil
    end
    seen[item.id] = true
  end
  return items
end

function M.status()
  local data, problem = M.json({ "status", "--json" })
  if not data then
    return nil, problem
  end
  local function count(n)
    return type(n) == "number" and n >= 0 and n % 1 == 0
  end
  for _, field in ipairs({ "catalog", "onboarding" }) do
    local values = data[field]
    if
      type(values) ~= "table"
      or not count(values.total)
      or values.total < 1
      or not count(values.completed)
      or values.completed > values.total
    then
      return nil, malformed
    end
  end
  if
    not count(data.starts)
    or not count(data.practice_target)
    or data.practice_target < 1
    or type(data.mastery) ~= "table"
    or data.onboarding.complete ~= (data.onboarding.completed == data.onboarding.total)
  then
    return nil, malformed
  end
  for _, tier in ipairs({ "Unseen", "Learning", "Practiced", "Experienced" }) do
    if not count(data.mastery[tier]) then
      return nil, malformed
    end
  end
  for _, key in ipairs({ "next", "review" }) do
    local d = data[key]
    if d == vim.NIL then
      data[key] = nil
    elseif
      type(d) ~= "table"
      or type(d.id) ~= "string"
      or not d.id:match("^[%w_]+$")
      or type(d.name) ~= "string"
      or type(d.layer) ~= "string"
      or type(d.tier) ~= "string"
      or type(d.stage) ~= "string"
      or not count(d.completions)
    then
      return nil, malformed
    end
  end
  return data
end

local function description(id, args)
  local desc, problem = M.json(args)
  if not desc then
    return nil, problem
  end
  if desc.id ~= id or type(desc.name) ~= "string" or type(desc.content) ~= "table" or #desc.content == 0 then
    return nil, malformed
  end
  return desc
end

function M.describe(id)
  return description(id, { "describe", id })
end

function M.begin(id)
  local desc, problem = description(id, { "start", id, "--json" })
  if desc and (type(desc.attempt) ~= "string" or not desc.attempt:match("^[A-Z2-7]+$")) then
    return nil, malformed
  end
  return desc, problem
end

-- Preview a hint (cost only) or reveal it. Reveal persists the rung in progress.
function M.hint(id, level, preview, attempt)
  local args = { "hint", id, tostring(level), "--json" }
  if attempt and not preview then
    table.insert(args, "--attempt=" .. attempt)
  end
  if preview then
    table.insert(args, "--preview")
  end
  return M.json(args)
end

-- Byte-exact buffer comparison shared by the product validator and replay.
function M.check_buffer(buf, result_lines)
  local current = vim.api.nvim_buf_get_lines(buf, 0, -1, false)
  if #current ~= #result_lines then
    return false
  end
  for i = 1, #current do
    if current[i] ~= result_lines[i] then
      return false
    end
  end
  return true
end

-- Fetch an internal solution trace. Requires PRAXIS_DEV=1 in the environment.
function M.trace(id)
  local tr = M.json({ "trace", id })
  if not tr then
    return nil
  end
  if type(tr.keys) ~= "string" or tr.keys == "" then
    return nil
  end
  if type(tr.start_row) ~= "number" or type(tr.start_col) ~= "number" then
    return nil
  end
  return tr
end

-- Convert a byte column index to a character column index within a line.
function M.byte_to_char(line, bytecol)
  return vim.fn.strchars(string.sub(line, 1, bytecol))
end

-- Run a praxis subcommand capturing stdout. Returns nil on a non-zero exit so
-- callers can show recovery instead of interpreting an error as data.
function M.systemlist(args)
  local out, problem = request(args)
  if not out then
    return nil, { problem }
  end
  if out == "" then
    return {}
  end
  return vim.split((out:gsub("\n$", "")), "\n", { plain = true })
end

-- Send a JSON payload to a praxis subcommand and return stdout, or nil on
-- non-zero exit. Used by the verification-based completion path.
function M.send(args, payload)
  return request(args, vim.fn.json_encode(payload))
end

function M.start(id)
  local out, problem = request({ "start", id, "--attempt" })
  local token = out and vim.trim(out):match("^[A-Z2-7]+$")
  if not token then
    return nil, problem or malformed
  end
  return token
end

-- Close the current Praxis buffer and open `id` (or the hub when id is empty)
-- through the praxis command, so navigation state resets cleanly. This is the
-- single open-next/back path shared by the hub and the challenge screen.
function M.continue(id)
  -- Re-entry cleans up owned buffers and preserves the original return buffer.
  M.invoke(id)
end

function M.exit_label()
  return M.standalone and "[q] Quit." or "[q] Back."
end

function M.return_to_previous()
  if M.standalone then
    vim.cmd("quitall")
    return
  end
  local owned = vim.api.nvim_get_current_buf()
  local origin = vim.w.praxis_origin
  vim.w.praxis_origin = nil
  if
    origin
    and origin.win
    and vim.api.nvim_win_is_valid(origin.win)
    and origin.win ~= vim.api.nvim_get_current_win()
  then
    vim.api.nvim_win_close(0, false)
    vim.api.nvim_set_current_win(origin.win)
  elseif origin and vim.api.nvim_buf_is_valid(origin.buf) then
    vim.api.nvim_set_current_buf(origin.buf)
    vim.fn.winrestview(origin.view)
  else
    vim.cmd("enew")
  end
  if #vim.fn.win_findbuf(owned) == 0 then
    M.close(owned)
  end
end

return M
