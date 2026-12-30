local check, press, screen = ...
local client = require("praxis.client")
local listeners = vim.on_key()
local send, start, echo = client.send, client.start, vim.api.nvim_echo
local prompt
vim.api.nvim_echo = function(parts)
  prompt = parts[1][1]
end
require("praxis").open("grid_rush")
vim.api.nvim_echo = echo
check("active controls", prompt:match("Retry") and not prompt:match("Continue") and not prompt:match("Hint"))
check("tutorial has no hint mapping", vim.fn.maparg("<Leader>h", "n") == "")
local function reach_target()
  press("jllllll")
  vim.cmd("doautocmd CursorMoved")
end
local cases = {
  rejected = '{"verified":false,"reason":"Replay rejected"}',
  missing = false,
  malformed = "{",
  incomplete = '{"verified":true}',
}
for field, value in pairs({
  verified = 1,
  keys = 0,
  par = "1",
  marks = 4,
  hint_cost = -1,
  completions = 1.5,
  remaining = -1,
}) do
  local result =
    { verified = true, keys = 7, par = 7, marks = 3, hint_cost = 0, completions = 1, remaining = 2 }
  result[field] = value
  cases[field] = vim.fn.json_encode(result)
  result[field] = nil
  cases["missing_" .. field] = vim.fn.json_encode(result)
end
for _, name in ipairs(vim.fn.sort(vim.tbl_keys(cases))) do
  local calls = 0
  client.send = function()
    calls = calls + 1
    vim.cmd("doautocmd CursorMoved")
    return cases[name] or nil
  end
  reach_target()
  vim.cmd("doautocmd CursorMoved")
  local card = screen()
  press("<CR>")
  local rejected = name == "rejected"
  check(
    "blocked " .. name,
    calls == 1
      and card == screen()
      and vim.on_key() == listeners
      and card:match(rejected and "Replay rejected" or "Check your progress")
      and (card:match("No completion") ~= nil) == rejected
      and not card:match("Continue")
  )
  press("<Leader>r")
end
client.send = send
client.start = function()
  return false
end
press("<Leader>r")
client.start = start
press("<CR>")
check("blocked retry", screen():match("Couldn't record") and vim.on_key() == listeners)
press("<Leader>r")
reach_target()
check("clean recovery", screen():match("Run verified%."))
local result_buf = vim.api.nvim_get_current_buf()
press("<CR>")
check("verified continue", vim.api.nvim_get_current_buf() ~= result_buf and vim.on_key() == listeners + 1)
press("q")
