local check, press, screen, D = ...
local client = require("praxis.client")
local listeners = vim.on_key()
local system = vim.system
D.open("grid_rush")
local prompt = vim.wo.statusline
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
  malformed_next = '{"verified":true,"keys":7,"marks":3,"hint_cost":0,"par":7,"completions":1,"next":{}}',
}
for field, value in pairs({
  verified = 1,
  keys = 0,
  par = "1",
  marks = 4,
  hint_cost = -1,
  completions = 1.5,
}) do
  local result = {
    verified = true,
    core = { completed = 1, total = 11 },
    graduated = false,
    practice_target = 3,
    idea = "movement",
    two_mark_limit = 10,
    next = vim.NIL,
    keys = 7,
    par = 7,
    marks = 3,
    hint_cost = 0,
    completions = 1,
  }
  result[field] = value
  cases[field] = vim.fn.json_encode(result)
  result[field] = nil
  cases["missing_" .. field] = vim.fn.json_encode(result)
end
for _, name in ipairs(vim.fn.sort(vim.tbl_keys(cases))) do
  local calls = 0
  vim.system = function(args, opts, cb)
    if vim.json.decode(opts.stdin).op ~= "complete" then
      return system(args, opts, cb)
    end
    calls = calls + 1
    vim.cmd("doautocmd CursorMoved")
    cb({ code = 0, signal = 0, stdout = cases[name] or "" })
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
      and card:match(rejected and "Replay rejected" or "Could not verify")
      and (card:match("No completion") ~= nil) == rejected
      and not card:match("Continue")
  )
  vim.system = system
  press("r")
end
local request = client.request
client.request = function(_, cb)
  cb(nil, "Begin failed")
end
press("<Leader>r")
client.request = request
check("blocked retry", screen():find("Begin failed") and vim.on_key() == listeners)
D.open("grid_rush")
local recovered = false
vim.system = function(args, opts, cb)
  local op = vim.json.decode(opts.stdin).op
  if op == "receipt" then
    recovered = true
  end
  return system(args, opts, function(result)
    if op == "complete" then
      result.stdout = ""
    end
    cb(result)
  end)
end
reach_target()
vim.system = system
check("lost response recovered", recovered and screen():find("Star reached") and screen():find("Other input"))
check("exactly one solve", #vim.json.decode(D.read("stats", "--json")).events == 1)
press("<CR>")
check("verified continue", vim.wo.winbar:find("Reach the z") and vim.on_key() == listeners + 1)
press("q")
local finish
vim.system = function(args, opts, cb)
  if vim.json.decode(opts.stdin).op == "complete" then
    finish = cb
    return
  end
  return system(args, opts, cb)
end
D.open("grid_rush")
vim.api.nvim_feedkeys("j6l", "mxt", false)
vim.cmd("doautocmd CursorMoved")
check("pending", finish and vim.b.praxis_busy and screen():find("Verifying"))
press("q")
local home = screen()
vim.system = system
finish({ code = 0, signal = 0, stdout = '{"verified":false,"reason":"late failure"}' })
vim.wait(10)
check("back while pending", home:find("So far") and screen() == home)
