local M = {}

-- A managed package stays paired with the engine from its own release. Resolve
-- symlinks so a native package linked through current/ still finds that engine.
local source = debug.getinfo(1, "S").source:sub(2)
local package_root = vim.fn.fnamemodify(vim.uv.fs_realpath(source) or source, ":h:h:h")
local paired = nil
if vim.fn.filereadable(package_root .. "/.praxis-managed") == 1 then
  paired = package_root .. "/praxis"
end

-- Resolution order: explicit override, paired release, managed engine for a
-- plugin-manager checkout, then PATH. No network or filesystem mutation.
function M.bin()
  if vim.env.PRAXIS_BIN and vim.env.PRAXIS_BIN ~= "" then
    return vim.env.PRAXIS_BIN
  end
  if paired then
    return paired
  end
  local data = vim.env.XDG_DATA_HOME or (vim.env.HOME .. "/.local/share")
  local managed = (vim.env.PRAXIS_INSTALL_DIR or data .. "/praxis-install") .. "/current/praxis"
  if vim.fn.executable(managed) == 1 then
    return managed
  end
  return "praxis"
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

local function count(n)
  return type(n) == "number" and n >= 0 and n % 1 == 0
end
local function text(s)
  return type(s) == "string" and s:find("%S") and not s:find("%c")
end

local function item(d)
  return type(d) == "table"
    and text(d.id)
    and d.id:match("^[%w_]+$")
    and text(d.name)
    and text(d.goal)
    and (d.layer == "Tutorial" or d.layer == "Training" or d.layer == "Trial")
end

local function lines(list)
  if not vim.islist(list) or #list == 0 then
    return false
  end
  for _, line in ipairs(list) do
    if type(line) ~= "string" or line:find("[\r\n]") then
      return false
    end
  end
  return true
end
local function teaching(d)
  if d.layer == "Trial" then
    return d.concept == "" and d.stage == "" and d.guidance == nil
  end
  return text(d.concept) and text(d.stage) and text(d.guidance)
end

local function status(data)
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
      not item(d)
      or type(d.tier) ~= "string"
      or type(d.stage) ~= "string"
      or not count(d.completions)
    then
      return nil, malformed
    end
  end
  return data
end

local api = vim.api
local function validate(req, d)
  if type(d) ~= "table" then
    return nil
  end
  if req.op == "home" then
    if d.protocol ~= 2 then
      return nil
    end
    return status(d)
  elseif req.op == "begin" then
    if
      not item(d)
      or d.protocol ~= 2
      or d.id ~= req.id
      or not text(d.attempt)
      or not d.attempt:match("^[A-Z2-7]+$")
      or not text(d.outcome)
      or not lines(d.content)
      or not teaching(d)
      or not count(d.start_row)
      or not count(d.start_col)
      or not d.content[d.start_row]
      or d.start_col >= #d.content[d.start_row]
      or not count(d.par)
      or d.par < 1
    then
      return nil
    end
    if d.layer ~= "Tutorial" then
      if not vim.islist(d.hints) or #d.hints ~= (d.layer == "Trial" and 3 or 2) then
        return nil
      end
      for level, hint in ipairs(d.hints) do
        if hint.cost ~= level or hint.text ~= nil then
          return nil
        end
      end
    elseif d.hints ~= nil then
      return nil
    end
    if d.verify == "cursor" and text(d.target) or d.verify == "buffer" and lines(d.result) then
      return d
    end
  elseif req.op == "explore" or req.op == "mix" then
    if not vim.islist(d) or #d == 0 or (req.count and #d ~= req.count) then
      return nil
    end
    local seen = {}
    for _, row in ipairs(d) do
      if
        not item(row)
        or seen[row.id]
        or (
          req.op == "explore"
          and (
            not teaching(row)
            or not count(row.completions)
            or type(row.tier) ~= "string"
            or type(row.stage) ~= "string"
            or type(row.concept) ~= "string"
          )
        )
      then
        return nil
      end
      seen[row.id] = true
    end
    return d
  elseif req.op == "hint" or req.op == "preview" then
    if
      d.level == req.level
      and count(d.total_cost)
      and count(d.cost)
      and d.cost > 0
      and ((req.op == "hint" and text(d.text)) or (req.op == "preview" and d.text == nil))
    then
      return d
    end
  else
    if req.op == "receipt" and d.pending == true then
      return d
    end
    if d.verified == false and text(d.reason) then
      return d
    end
    if
      not text(d.idea)
      or not count(d.two_mark_limit)
      or type(d.graduated) ~= "boolean"
      or d.verified ~= true
      or not count(d.keys)
      or d.keys < 1
      or not count(d.par)
      or d.par < 1
      or not count(d.marks)
      or d.marks < 1
      or d.marks > 3
      or not count(d.hint_cost)
      or not count(d.completions)
      or d.completions < 1
      or not count(d.practice_target)
      or d.practice_target < 1
      or type(d.core) ~= "table"
      or not count(d.core.total)
      or not count(d.core.completed)
      or d.core.completed > d.core.total
      or (d.next ~= vim.NIL and (not item(d.next) or not count(d.next.completions)))
    then
      return nil
    end
    if d.next == vim.NIL then
      d.next = nil
    end
    return d
  end
end

local function decode(req, result)
  if result.code == 0 and result.signal == 0 then
    local ok, data = pcall(function()
      return validate(req, vim.json.decode(result.stdout))
    end)
    if ok and data then
      return data
    end
    return nil, malformed
  end
  local ok, e = pcall(vim.json.decode, result.stderr or "")
  if ok and type(e) == "table" and type(e.message) == "string" then
    return nil, guidance[e.code] or vim.fn.strcharpart(e.message:gsub("%c+", " "), 0, 480)
  end
  return nil, "Praxis did not respond. Check the installation."
end

-- One generation per owning buffer. Never apply a stale response to another
-- window, even when that window happens to contain the same exercise.
function M.request(req, done)
  local win, buf = api.nvim_get_current_win(), api.nvim_get_current_buf()
  local generation = (vim.b[buf].praxis_generation or 0) + 1
  vim.b[buf].praxis_generation = generation
  vim.b[buf].praxis_busy = true
  req.protocol = 2
  local function finish(result)
    vim.schedule(function()
      if not api.nvim_buf_is_valid(buf) or vim.b[buf].praxis_generation ~= generation then
        return
      end
      vim.b[buf].praxis_busy = false
      local function deliver()
        if
          api.nvim_get_current_buf() == buf
          and api.nvim_get_current_win() == win
          and vim.b[buf].praxis_generation == generation
        then
          done(decode(req, result))
          return true
        end
      end
      if not deliver() and api.nvim_win_is_valid(win) and api.nvim_win_get_buf(win) == buf then
        api.nvim_create_autocmd("WinEnter", {
          buffer = buf,
          callback = function()
            vim.schedule(deliver)
            return true
          end,
        })
      end
    end)
  end
  local ok = pcall(
    vim.system,
    { M.bin(), "editor" },
    { stdin = vim.json.encode(req), text = true, timeout = 35000 },
    finish
  )
  if not ok then
    finish({
      code = 1,
      stderr = vim.json.encode({
        message = "Could not launch Praxis. Check PRAXIS_BIN and PATH.",
      }),
    })
  end
end

function M.load(req, back, done)
  local ui = require("praxis.ui")
  local label = back and "[q] Back" or require("praxis.navigation").exit_label()
  local leave = back or require("praxis.navigation").return_to_previous
  local paused = req.op == "begin" and ui.size().small
  local opts = ui.card("Praxis", function(add)
    add(paused and "[Enter] Open exercise" or "Opening…", "Muted")
    add(label)
  end, leave)
  local function start()
    M.request(req, function(data, problem)
      if not data then
        ui.recovery(
          req.op == "home" and "Praxis couldn't read your progress." or "Could not open practice.",
          { problem, "", label },
          leave
        )
        return
      end
      done(data)
    end)
  end
  if paused then
    vim.keymap.set("n", "<CR>", function()
      if not ui.size().small and not vim.b.praxis_busy then
        paused = false
        start()
      end
    end, opts)
  else
    start()
  end
end

return M
