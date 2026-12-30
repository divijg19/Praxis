-- Drive install.sh through a real pseudo-terminal to test /dev/tty prompts.
local root = assert(vim.env.PRAXIS_TEST_ROOT)
local work = assert(vim.env.PRAXIS_TEST_WORK)
local pkg = assert(vim.env.PRAXIS_TEST_PACKAGE_DIR)
local version = assert(vim.env.PRAXIS_TEST_VERSION)
local nvim_path = assert(vim.env.PRAXIS_TEST_NVIM)
local base_path = assert(vim.env.PATH)

local function mkdir(path)
  assert(vim.fn.mkdir(path, "p") > 0 or vim.fn.isdirectory(path) == 1, "mkdir failed: " .. path)
end

local function occurrences(text, needle)
  local count, pos = 0, 1
  while true do
    local first, last = text:find(needle, pos, true)
    if not first then
      break
    end
    count = count + 1
    pos = last + 1
  end
  return count
end

local function env_for(home)
  return {
    HOME = home,
    XDG_DATA_HOME = home .. "/.local/share",
    XDG_CONFIG_HOME = home .. "/.config",
    XDG_STATE_HOME = home .. "/.local/state",
    XDG_CACHE_HOME = home .. "/.cache",
    PATH = base_path,
    PRAXIS_PACKAGE_DIR = pkg,
    TMPDIR = work,
    TERM = "xterm-256color",
    LANG = "C.UTF-8",
  }
end

local function output_of(command)
  local result = vim.system(command, { text = true }):wait()
  return result.stdout or ""
end

local function exists(path)
  return vim.uv.fs_stat(path) ~= nil or vim.uv.fs_lstat(path) ~= nil
end

local function assert_installed(home, mode)
  local bin = home .. "/.local/bin/praxis"
  local plugin = home .. "/.local/share/nvim/site/pack/praxis/start/praxis"
  local runtime = home .. "/.local/share/praxis-install"
  local has_bin = mode == "standalone" or mode == "both"
  local has_plugin = mode == "plugin" or mode == "both"
  assert(exists(bin) == has_bin, "launcher mismatch for " .. mode)
  assert(exists(plugin) == has_plugin, "plugin mismatch for " .. mode)
  assert(exists(runtime .. "/current"), "runtime missing for " .. mode)
  local engine = has_bin and bin or runtime .. "/current/praxis"
  local identity = output_of({ engine, "version" })
  assert(identity:find("Praxis " .. version .. " ", 1, true), "wrong version: " .. identity)
  return bin, plugin, runtime
end

local function session(name, home, command, steps)
  mkdir(home)
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_set_current_buf(buf)
  local exit_code
  local job = vim.fn.jobstart(command, {
    term = true,
    cwd = root,
    clear_env = true,
    env = env_for(home),
    on_exit = function(_, code)
      exit_code = code
    end,
  })
  assert(job > 0, "could not start " .. name)
  local function screen()
    return table.concat(vim.api.nvim_buf_get_lines(buf, 0, -1, false), "\n")
  end
  local function wait_text(needle, count, timeout)
    local found = vim.wait(timeout or 12000, function()
      return occurrences(screen(), needle) >= (count or 1)
    end, 10)
    assert(found, name .. ": missing " .. needle .. " in:\n" .. screen())
  end
  for _, step in ipairs(steps) do
    if step.send then
      vim.fn.chansend(job, step.send)
    end
    if step.expect then
      wait_text(step.expect, step.count)
    end
    if step.absent then
      assert(
        not screen():find(step.absent, 1, true),
        name .. ": unexpected " .. step.absent .. " in:\n" .. screen()
      )
    end
  end
  assert(
    vim.wait(12000, function()
      return exit_code ~= nil
    end, 10),
    name .. ": process did not exit:\n" .. screen()
  )
  local text = screen()
  vim.api.nvim_buf_delete(buf, { force = true })
  return exit_code, text
end

local function run(name, home, command, steps, want)
  local code, text = session(name, home, command, steps)
  assert(code == want, name .. ": exit " .. tostring(code) .. ", expected " .. want .. " in:\n" .. text)
  return text
end

-- 1. Piped source, invalid input recovery, Enter default and confirmation default.
local piped_home = work .. "/pty-piped home"
local piped = "cat install.sh | sh -s -- --version " .. version
run("piped default", piped_home, { "sh", "-c", piped }, {
  { expect = "How would you like to practice?" },
  { expect = "Selection [1-3, default 3]" },
  { send = "9\r" },
  { expect = "Selection [1-3, default 3]", count = 2 },
  { send = "\r" },
  { expect = "Install " .. version .. " (both)" },
  { expect = "Proceed? [Y/n]" },
  { send = "\r" },
  { expect = "Praxis " .. version .. " ready." },
}, 0)
assert_installed(piped_home, "both")

-- 2. Explicit standalone selection creates no plugin link.
local standalone_home = work .. "/pty-standalone home"
run("interactive standalone", standalone_home, { "sh", "install.sh", "--version", version }, {
  { expect = "Selection [1-3, default 3]" },
  { send = "1\r" },
  { expect = "Install " .. version .. " (standalone)" },
  { absent = "\n  Package:" },
  { expect = "Proceed? [Y/n]" },
  { send = "y\r" },
  { expect = "Praxis " .. version .. " ready." },
}, 0)
local piped_bin, _, _ = assert_installed(standalone_home, "standalone")
local progress_dir = standalone_home .. "/.local/share/praxis"
mkdir(progress_dir)
local progress = progress_dir .. "/progress.json"
vim.fn.writefile({ "interactive learner data" }, progress)
assert(vim.fn.executable(piped_bin) == 1)

-- 3. Existing installation menu: change frontends, repair and uninstall.
run("change frontends", standalone_home, { "sh", "install.sh", "--version", version }, {
  { expect = "Installed: " .. version .. " (standalone)" },
  { expect = "Selection [1-5]" },
  { send = "2\r" },
  { expect = "Selection [1-3, default 3]" },
  { send = "2\r" },
  { expect = "Install " .. version .. " (plugin)" },
  { expect = "Proceed? [Y/n]" },
  { send = "\r" },
  { expect = "Praxis " .. version .. " ready." },
}, 0)
assert_installed(standalone_home, "plugin")
assert(vim.deep_equal(vim.fn.readfile(progress), { "interactive learner data" }), "progress changed")

run("interactive repair", standalone_home, { "sh", "install.sh", "--version", version }, {
  { expect = "Selection [1-5]" },
  { send = "3\r" },
  { expect = "repair " .. version .. " (plugin)" },
  { expect = "Proceed? [Y/n]" },
  { send = "\r" },
  { expect = "Praxis " .. version .. " ready." },
}, 0)
assert_installed(standalone_home, "plugin")
assert(vim.deep_equal(vim.fn.readfile(progress), { "interactive learner data" }), "progress changed")

run("uninstall cancel", standalone_home, { "sh", "install.sh" }, {
  { expect = "Selection [1-5]" },
  { send = "4\r" },
  { expect = "Uninstall? [y/N]" },
  { send = "\r" },
}, 0)
assert_installed(standalone_home, "plugin")

run("uninstall confirm", standalone_home, { "sh", "install.sh" }, {
  { expect = "Selection [1-5]" },
  { send = "4\r" },
  { expect = "Uninstall? [y/N]" },
  { send = "y\r" },
  { expect = "Removed managed components. Progress preserved." },
}, 0)
assert(not exists(standalone_home .. "/.local/bin/praxis"), "uninstall kept launcher")
assert(
  not exists(standalone_home .. "/.local/share/nvim/site/pack/praxis/start/praxis"),
  "uninstall kept plugin"
)
assert(not exists(standalone_home .. "/.local/share/praxis-install"), "uninstall kept runtime")
assert(
  vim.deep_equal(vim.fn.readfile(progress), { "interactive learner data" }),
  "uninstall changed progress"
)

-- 4. Explicit plugin selection and cancellation before confirmation.
local plugin_home = work .. "/pty-plugin home"
run("interactive plugin", plugin_home, { "sh", "install.sh", "--version", version }, {
  { expect = "Selection [1-3, default 3]" },
  { send = "2\r" },
  { expect = "Install " .. version .. " (plugin)" },
  { expect = "Proceed? [Y/n]" },
  { send = "\r" },
  { expect = "Praxis " .. version .. " ready." },
}, 0)
assert_installed(plugin_home, "plugin")

local cancel_home = work .. "/pty-cancel home"
run("cancel install", cancel_home, { "sh", "install.sh", "--version", version }, {
  { expect = "Selection [1-3, default 3]" },
  { send = "3\r" },
  { expect = "Install " .. version .. " (both)" },
  { expect = "Proceed? [Y/n]" },
  { send = "n\r" },
}, 0)
assert(not exists(cancel_home .. "/.local/bin/praxis"), "cancelled install created launcher")
assert(
  not exists(cancel_home .. "/.local/share/nvim/site/pack/praxis/start/praxis"),
  "cancelled install created plugin"
)
assert(not exists(cancel_home .. "/.local/share/praxis-install"), "cancelled install created runtime")

-- 5. Ctrl-C at a prompt exits without installing anything.
local interrupt_home = work .. "/pty-interrupt home"
local code = session("interrupt", interrupt_home, { "sh", "install.sh", "--version", version }, {
  { expect = "Selection [1-3, default 3]" },
  { send = "\003" },
})
assert(code ~= 0, "interrupted install exited successfully")
assert(not exists(interrupt_home .. "/.local/bin/praxis"), "interrupted install created launcher")
assert(not exists(interrupt_home .. "/.local/share/praxis-install"), "interrupted install created runtime")

print("=== INTERACTIVE INSTALLER CERTIFIED ===")
vim.cmd("qa!")
