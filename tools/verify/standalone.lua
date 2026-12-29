-- Use Neovim's terminal emulator to exercise the installed binary without the checkout.
local home = assert(vim.env.PRAXIS_VERIFY_DATA) .. "/standalone home"
local bin = home .. "/bin/praxis"
vim.fn.mkdir(home .. "/bin", "p")
vim.fn.mkdir(home .. "/.config/nvim", "p")
vim.fn.writefile({ "vim.cmd('cquit 93')" }, home .. "/.config/nvim/init.lua")
assert(vim.uv.fs_copyfile(assert(vim.env.PRAXIS_BIN), bin))
local function session(args, steps, path, expected)
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_set_current_buf(buf)
  local exit
  local job = vim.fn.jobstart(vim.list_extend({ bin }, args), {
    term = true,
    cwd = home,
    clear_env = true,
    env = {
      HOME = home,
      TMPDIR = home,
      PATH = path or vim.env.PATH,
      TERM = "xterm-256color",
      XDG_DATA_HOME = home,
      PRAXIS_BIN = "/wrong/binary",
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
  for _, step in ipairs(steps) do
    if step[1] ~= "" then
      vim.fn.chansend(job, step[1])
    end
    assert(
      vim.wait(6000, function()
        return screen():find(step[2], 1, true) ~= nil
      end, 15),
      "missing " .. step[2] .. ": " .. screen()
    )
  end
  if not expected then
    vim.fn.chansend(job, "q")
  end
  assert(vim.wait(5000, function()
    return exit ~= nil
  end, 15) and exit == (expected or 0), screen())
  vim.api.nvim_buf_delete(buf, { force = true })
  assert(vim.fn.glob(home .. "/praxis-runtime-*") == "", "runtime leaked")
end
session({}, { { "", "Welcome to Praxis" }, { "", "[q] Quit" } })
session({ "play", "grid_rush" }, { { "", "Retry" }, { "jllllll", "Run verified." }, { "q", "So far:" } })
session({ "play" }, {
  { "", "So far:" },
  { "", "[q] Quit" },
  { "e", "[x] Grid Rush" },
  { "\r", "Retry" },
  { "q", "Praxis Catalog" },
  { "q", "So far:" },
})
session({ "play", "find_diw_combo" }, { { "", "Retry" }, { "q", "[q] Quit" } })
session({ "play" }, { { "", "install Neovim" } }, "/nonexistent", 1)
print("PASS standalone launch, isolated config, typed solve, shared progress and cleanup")
