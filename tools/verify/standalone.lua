-- Use Neovim's terminal emulator to exercise the installed binary without the checkout.
local home = assert(vim.env.PRAXIS_VERIFY_DATA) .. "/standalone home"
local bin = home .. "/bin/praxis"
vim.fn.mkdir(home .. "/bin", "p")
vim.fn.mkdir(home .. "/.config/nvim", "p")
vim.fn.writefile({ "vim.cmd('cquit 93')" }, home .. "/.config/nvim/init.lua")
assert(vim.uv.fs_copyfile(assert(vim.env.PRAXIS_BIN), bin))
local function session(args, steps, path, expected, plugin)
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_set_current_buf(buf)
  local exit
  local command = plugin and { vim.v.progpath, "-i", "NONE", "-n", "-c", "Praxis" }
    or vim.list_extend({ bin }, args)
  local job = vim.fn.jobstart(command, {
    term = true,
    cwd = home,
    clear_env = true,
    env = {
      HOME = home,
      TMPDIR = home,
      PATH = path or home .. "/bin:" .. vim.env.PATH,
      TERM = "xterm-256color",
      XDG_DATA_HOME = home,
      XDG_CONFIG_HOME = home .. (plugin and "/config" or "/.config"),
      PRAXIS_BIN = not plugin and "/wrong/binary" or nil,
      LANG = "C.UTF-8",
    },
    on_exit = function(_, code)
      exit = code
    end,
  })
  assert(job > 0)
  local function screen()
    return table.concat(vim.api.nvim_buf_get_lines(buf, 0, -1, false), "\n")
  end
  local function drive(step)
    if step.width then
      vim.o.columns = step.width
      vim.cmd("redraw!")
    end
    if step[1] ~= "" then
      vim.fn.chansend(job, step[1])
    end
    assert(
      vim.wait(6000, function()
        local text = screen()
        return exit ~= nil or text:find("Press ENTER", 1, true) or text:find(step[2], 1, true)
      end, 15),
      "missing " .. step[2] .. ": " .. screen()
    )
    local text = screen()
    assert(
      text:find(step[2], 1, true) and not text:find("Press ENTER", 1, true),
      "expected " .. step[2] .. ": " .. text
    )
  end
  for _, step in ipairs(steps) do
    drive(step)
  end
  if plugin then
    drive({ "q", "Previous editor buffer" })
    vim.fn.chansend(job, ":qa!\r")
  elseif not expected then
    vim.fn.chansend(job, "q")
  end
  assert(vim.wait(5000, function()
    return exit ~= nil
  end, 15) and exit == (expected or 0), screen())
  vim.api.nvim_buf_delete(buf, { force = true })
  assert(vim.fn.glob(home .. "/praxis-runtime-*") == "", "runtime leaked")
end
session({}, { { "", "Move to the star" }, { "", "[q] Quit" } })
session({ "play", "grid_rush" }, { { "", "Retry" }, { "jllllll", "Star reached" }, { "q", "So far:" } })
session({ "play" }, {
  { "", "So far:" },
  { "", "[q] Quit" },
  { "e", "[x] Reach the Star" },
  { "\r", "Retry" },
  { "q", "Move with j/k" },
  { "q", "So far:" },
})
session({ "play", "find_diw_combo" }, { { "", "Retry" }, { "q", "[q] Quit" } })
session({ "play" }, { { "", "install Neovim" } }, "/nonexistent", 1)
print("PASS standalone launch, isolated config, typed solve, shared progress and cleanup")

local function cli(args)
  local result = vim
    .system(vim.list_extend({ bin }, args), {
      cwd = home,
      env = { XDG_DATA_HOME = home },
    })
    :wait(5000)
  assert(result.code == 0, result.stderr)
  return vim.json.decode(result.stdout)
end

-- Normal plugin startup with a native package, existing init and PATH resolution.
local packages = home .. "/nvim/site/pack/local/start"
vim.fn.mkdir(packages, "p")
assert(vim.uv.fs_symlink(vim.env.PRAXIS_TEST_PLUGIN or vim.fn.getcwd(), packages .. "/praxis"))
vim.fn.mkdir(home .. "/config/nvim", "p")
vim.fn.writefile(
  { [[vim.api.nvim_set_current_line("Previous editor buffer")]], "vim.bo.modified = false" },
  home .. "/config/nvim/init.lua"
)

session({}, {
  { "", "One solve per Core lesson" },
  { "e", "[x] Reach the Star" },
  { "q", "So far:" },
  { ":Praxis find_diw_combo\r", "Hint" },
  { "\\h", "total +1" },
  { "\\h", "A word can be selected" },
  { "fddiw", "Hints: +1" },
  { "q", "So far: 2 challenges" },
}, nil, nil, true)
local status = cli({ "status", "--json" })
assert(status.catalog.completed == 2 and status.next.id == "find_hunter")
session({ "play" }, {
  { "", "So far: 2 challenges" },
  { ":Praxis find_diw_combo\r", "Hint" },
  { "\\h", "total +1" },
  { "\\h", "A word can be selected" },
  { "xiTEST\027", "TESTeep delete keep" },
  { "\\r", "keep delete keep" },
  { "fddiw", "Middle word cleared" },
  { "d", "Marks: ***" },
  { "q", "Middle word cleared" },
  { "q", "So far: 2 challenges" },
})
local report = cli({ "report", "--json" })
assert(report.runs == 3 and report.hint_runs == 1 and report.hint_key_equivalents == 1)
assert(report.recent[2].verified_keys == 5 and report.recent[3].verified_keys == 5)
assert(report.recent[2].marks == 2 and report.recent[3].marks == 3)
print("PASS standalone to plugin to standalone progress, retry, costs and report")

-- Only the external test driver can read traces. Neither host ships test helpers.
local fixtures = vim.json.decode(table.concat(vim.fn.readfile(assert(vim.env.PRAXIS_FIXTURES)), "\n"))
local items = cli({ "catalog", "--json" })
assert(#items > 0)
local steps = { { "", "So far:" } }
for _, item in ipairs(items) do
  local desc = fixtures[item.id].description
  local trace = fixtures[item.id].trace
  table.insert(steps, { ":Praxis " .. item.id .. "\r", desc.goal })
  table.insert(steps, { "", "Retry  \\? Help" })
  table.insert(steps, { trace.keys, desc.outcome })
end
table.insert(steps, { "q", "So far: " .. #items .. " challenges" })
local baseline
for _, plugin in ipairs({ false, true }) do
  session({ "play" }, steps, nil, nil, plugin)
  local events = cli({ "stats", "--json" }).events
  local offset = plugin and #items + 3 or 3
  assert(#events == offset + #items, "unexpected completion count")
  local runs = {}
  for i, item in ipairs(items) do
    local event = events[offset + i]
    assert(event.id == item.id and event.keys == item.par and event.marks == 3, item.id)
    runs[i] = { event.id, event.keys, event.par, event.marks, event.hint_cost }
  end
  if baseline then
    assert(vim.deep_equal(baseline, runs), "terminal and plugin measurements differ")
  end
  baseline = runs
  print(
    ("PASS %s terminal solves: %d/%d"):format(plugin and "installed plugin" or "standalone", #runs, #items)
  )
end

for _, plugin in ipairs({ false, true }) do
  session({ "play" }, {
    { "", "So far:" },
    { "m", "Round seed:" },
    { "morning\r", "Exercises (" },
    { "2\r", "Add a Divider" },
    { "", "Reach the Second Marker" },
    { "\r", "Add a divider above" },
    { "yykP", "Divider copied" },
    { "\r", "Reach the star after" },
    { "", "Mix 2/2" },
    { "fx;l", "Star reached" },
    { "\r", "Round complete." },
    { "q", "So far:" },
    { "e", "Move with j/k" },
    { "f", "Filter (words" },
    { "done grid_rush\r", "Filter: done grid_rush" },
    { "\r", "Move to the star" },
    { "", "Retry" },
    { "j6l", "Star reached" },
    { "q", "Filter: done grid_rush" },
    { "c", "[x] Find the Letter" },
    { "q", "So far:" },
    { ":set laststatus=2 statusline=width=%{&columns}\r", "width=40", width = 40 },
    { "h", "Practice help" },
    { "q", "[e] Explore" },
    { "", "width=80", width = 80 },
    { ":Praxis grid_rush\r", "Move to the star" },
    { ":normal! jllllll\r", "No completion was recorded." },
    { "r", "Move to the star" },
    { ":split\r", "Practice interrupted" },
    { ":close\r", "Practice interrupted" },
    { "q", "So far:" },
  }, nil, nil, plugin)
end
local final = cli({ "report", "--json" })
assert(final.runs == 3 + 2 * (#items + 3))
assert(final.recent[3].id == "put_before_hunter" and final.recent[4].id == "repeat_hunter")
assert(final.recent[5].id == "grid_rush" and final.recent[5].verified_keys == 3)
print("PASS both hosts finish a round and verify an alternative solution from a filtered Catalog")
local file = home .. "/praxis/v0.5/progress.json"
vim.fn.writefile({ "{broken" }, file)
for _, plugin in ipairs({ false, true }) do
  session({ "play" }, { { "", "couldn't read your progress" } }, nil, nil, plugin)
end
assert(vim.deep_equal(vim.fn.readfile(file), { "{broken" }))
assert(vim.deep_equal(vim.fn.readfile(file), vim.fn.readfile(file .. ".corrupt")))
print("PASS both hosts reject invalid input, interrupt safely and preserve corrupt progress")
