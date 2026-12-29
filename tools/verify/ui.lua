-- Drive an actual attached editor; command-line prompts are invisible in headless tests.
local root = assert(vim.env.PRAXIS_VERIFY_DATA) .. "/ui"
local function exercise(width, height)
  local home = root .. "/" .. width
  local child = vim.fn.jobstart({ vim.v.progpath, "--embed", "-u", "NONE", "-i", "NONE", "-n" }, {
    rpc = true,
    clear_env = true,
    env = { HOME = home, XDG_DATA_HOME = home, PATH = vim.env.PATH, PRAXIS_BIN = vim.env.PRAXIS_BIN },
  })
  assert(child > 0)
  local function rpc(method, ...)
    return vim.rpcrequest(child, "nvim_" .. method, ...)
  end
  local function expect(text)
    local screen, mode
    local seen = vim.wait(3000, function()
      mode = rpc("get_mode").mode
      screen = rpc(
        "exec_lua",
        [[
        local rows = {}
        for row = 1, vim.o.lines do
          local cells = {}
          for col = 1, vim.o.columns do
            cells[col] = vim.fn.screenstring(row, col)
          end
          rows[row] = vim.trim(table.concat(cells))
        end
        return table.concat(rows, " "):gsub("%s+", " ")
      ]],
        {}
      )
      return mode == "r" or screen:find(text, 1, true) ~= nil
    end, 15)
    assert(seen and mode == "n", ("%dx%d expected %s, mode %s: %s"):format(width, height, text, mode, screen))
  end
  local function input(keys, text)
    rpc("input", keys)
    expect(text)
  end
  local function run()
    rpc("ui_attach", width, height, { rgb = true })
    rpc("exec_lua", "vim.o.background = ...", { width <= 60 and "light" or "dark" })
    rpc(
      "exec_lua",
      [[vim.opt.runtimepath:prepend(vim.fn.getcwd() .. "/nvim")
      vim.cmd("runtime plugin/praxis.lua")]],
      {}
    )
    input(":Praxis<CR>", "Welcome to Praxis")
    expect("[e] Explore")
    input("h", "Practice help")
    input("q", "Start Onboarding")
    input("e", "Praxis Catalog")
    expect("Grid Rush")
    input("<CR>", "Retry")
    input("q", "Praxis Catalog")
    input("q", "So far:")
    input(":Praxis grid_rush<CR>", "Retry")
    input("jllllll", "Run verified.")
    expect("Continue")
    input("q", "So far:")
    expect("1/3 to advance")
    expect("[h] Help")
    input("h", "Practice help")
    input("q", "Continue")
    input(":Praxis find_diw_combo<CR>", "Hint")
    input("\\h", "total +1")
    expect("reveal")
    input("\\h", "without touching its edges.")
    rpc("ui_try_resize", width == 40 and 80 or 40, 12)
    expect("without touching its edges.")
    input("fddiw", "Run verified.")
    expect("Hints: +1")
    input(":Praxis trial_find_delete<CR>", "Hint")
    input("\\h", "1/3")
    input(":split<CR>", "Practice interrupted")
    input(":close<CR>:Praxis grid_rush<CR>", "Retry")
    rpc("exec_lua", [[require("praxis.util").send = function() return '{"verified":false}' end]], {})
    input("jllllll", "No completion was recorded.")
    input(":Praxis absent<CR>", "doesn't exist")
    rpc("set_var", "mapleader", " ")
    input(":Praxis find_diw_combo<CR>", "Hint")
    input("<Space>h", "total +1")
    expect("reveal")
    input("<Space>h", "without touching its edges.")
  end
  local ok, err = xpcall(run, debug.traceback)
  vim.fn.jobstop(child)
  assert(ok, err)
  print(("PASS UI %dx%d"):format(width, height))
end
exercise(40, 12)
exercise(60, 24)
exercise(80, 24)
exercise(120, 40)
exercise(160, 16)
