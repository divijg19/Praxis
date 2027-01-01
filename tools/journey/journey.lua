-- Reach graduation and full practice completion through the learner interface.
vim.env.XDG_DATA_HOME = assert(vim.env.PRAXIS_VERIFY_DATA) .. "/journey"
vim.opt.runtimepath:prepend(vim.fn.getcwd())
vim.cmd("runtime plugin/praxis.lua")
local D = dofile("tools/driver.lua")
local press = D.press
local function screen()
  return table.concat(vim.api.nvim_buf_get_lines(0, 0, -1, false), "\n")
end
local function expect(pattern)
  assert(screen():find(pattern), pattern .. " missing in " .. screen())
end
local function ids(flag)
  return vim.split(vim.trim(D.read("catalog", flag)), "\n")
end
local core = vim.split(vim.trim(D.read("catalog", "--core")), "\n")
local all = ids("--ids")
assert(#all > 0 and #core == 11)
local target = D.status().practice_target
local function solve(id)
  local f = D.fixtures[id]
  local d = f.description
  assert(vim.deep_equal(vim.api.nvim_buf_get_lines(0, 0, -1, false), d.content), id .. ": " .. screen())
  assert(vim.deep_equal(vim.api.nvim_win_get_cursor(0), { d.start_row, d.start_col }), id)
  assert(vim.wo.winbar:find(d.goal, 1, true), id)
  if d.layer == "Trial" then
    assert(vim.trim(vim.wo.winbar:gsub("%%#PraxisTitle#", "")) == d.goal)
  end
  press(f.trace.keys)
  assert(screen():find(d.outcome, 1, true), id .. ": " .. screen())
  assert(not screen():find("Marks:"))
  press("d")
  expect("Practice idea")
  expect("Totals by key")
  if d.layer ~= "Tutorial" then
    expect("Marks: %*%*%*")
  end
  press("q")
end
D.open()
expect("Move to the star")
assert(D.read("round", "morning", "--count", "2") == D.read("round", "morning", "--count", "2"))
local done = {}
for i, id in ipairs(core) do
  press("<CR>")
  solve(id)
  done[id] = 1
  assert(D.status().onboarding.completed == i)
  if i < #core then
    expect("Core · " .. i .. " of " .. #core)
  end
end
expect("Core complete · 11 of 11")
expect("Practice Reach the Star · 1/3")
print("PASS graduation through all Core lessons")
for _, id in ipairs(all) do
  for n = (done[id] or 0) + 1, target do
    press("<CR>")
    solve(id)
    expect("Practice · " .. n .. "/" .. target)
  end
end
press("<CR>")
expect("Curriculum complete")
local completed_total, total = D.read("stats"):match("Challenges Completed: (%d+)/(%d+)")
assert(tonumber(total) == #all and total == completed_total)
expect("So far: " .. completed_total .. " challenges completed%.")
local stats = vim.json.decode(D.read("stats", "--json"))
for _, id in ipairs(all) do
  local entry = stats.entries[id]
  assert(
    entry.completions == target
      and entry.starts == target
      and entry.best_keys == D.fixtures[id].description.par,
    id
  )
end
assert(vim.trim(D.read("next")) == "")
press("r")
assert(vim.wo.statusline:find("Retry"))
press("q")
expect("Curriculum complete")
print(("PASS %d verified solves and completion review"):format(target * #all))
local file = vim.env.XDG_DATA_HOME .. "/praxis/v0.5/progress.json"
for _, bad in ipairs({ "{bad", '{"format":999,"entries":{}}' }) do
  vim.fn.writefile({ bad }, file)
  D.open()
  expect("couldn't read your progress")
  assert(not screen():find("Curriculum complete") and vim.fn.readfile(file)[1] == bad)
end
vim.env.PRAXIS_BIN = "/missing/praxis"
D.open()
expect("Praxis isn't installed")
print("PASS corrupt, incompatible and missing engine recovery")
