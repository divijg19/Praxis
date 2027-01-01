-- Embedded, config-free verifier for an editor completion.
-- It replays a validated key log in a clean Neovim, rejects goals already satisfied at the start, and reports
-- the shortest prefix that reaches the goal.

local desc = vim.fn.json_decode(vim.env.PRAXIS_VERIFY_DESC)
local keys_file = assert(io.open(vim.env.PRAXIS_VERIFY_KEYS, "r"))
local keys = vim.fn.json_decode(keys_file:read("*a"))
keys_file:close()
local out = vim.env.PRAXIS_VERIFY_OUT

local buf = vim.api.nvim_create_buf(false, true)
vim.api.nvim_set_current_buf(buf)
vim.bo[buf].undolevels = -1
vim.api.nvim_buf_set_lines(buf, 0, -1, false, desc.content)
vim.bo[buf].undolevels = -123456
vim.bo[buf].modifiable = desc.verify ~= "cursor"
vim.api.nvim_win_set_cursor(0, { desc.start_row, desc.start_col })

local function solved()
  if vim.api.nvim_get_current_buf() ~= buf or vim.fn.mode(1) ~= "n" then
    return false
  end
  if desc.verify == "cursor" then
    local _, byte_col = unpack(vim.api.nvim_win_get_cursor(0))
    return vim.fn.strcharpart(vim.api.nvim_get_current_line():sub(byte_col + 1), 0, 1) == desc.target
  end
  return vim.api.nvim_buf_line_count(buf) == #desc.result
    and vim.deep_equal(vim.api.nvim_buf_get_lines(buf, 0, -1, false), desc.result)
end

local already = solved()
local matched = 0
local modes = {}
if not already then
  -- on_key observes the state BEFORE the next typed key. A final no-op
  -- observes the last key before feedkeys can inject an implicit Escape.
  -- Replay once so registers, undo and repeat state belong to this run.
  local marker = vim.api.nvim_replace_termcodes("<Ignore>", true, true, true)
  local consumed = 0
  local ns = vim.on_key(function(key, typed)
    if matched > 0 then
      return ""
    end
    if typed == "" then
      return
    end
    if consumed > 0 and solved() then
      matched = consumed
      return ""
    end
    if key ~= marker then
      consumed = consumed + 1
      modes[consumed] = vim.fn.mode(1)
    end
  end)
  -- Translate individual editor keys so literal neighbors cannot form a termcode.
  local input = table.concat(vim.tbl_map(function(key)
    return vim.api.nvim_replace_termcodes(key, true, true, true)
  end, keys))
  vim.api.nvim_feedkeys(input .. marker, "ntx", false)
  vim.on_key(nil, ns)
end
local verified = matched > 0 and matched <= #keys

local verdict = {
  verified = verified,
  reason = verified and "goal reached"
    or (already and "goal already satisfied at start" or "goal not reached"),
  keys = matched,
  modes = verified and modes or nil,

  par = desc.par or 0,
}

local f = assert(io.open(out, "w"))
f:write(vim.fn.json_encode(verdict))
f:close()
vim.cmd("qa!")
