-- Run with normal Neovim startup and an isolated HOME/XDG environment.
local function loaded_app_module()
  for name in pairs(package.loaded) do
    if name == "praxis" or name:match("^praxis%.") then
      return name
    end
  end
end

assert(vim.fn.exists(":Praxis") == 2, ":Praxis was not registered")
assert(vim.fn.maparg("praxis", "c", true) == "", "lowercase command abbreviation exists")
local eager = loaded_app_module()
assert(eager == nil, "Praxis loaded during startup: " .. tostring(eager))
assert(vim.fn.isdirectory(vim.env.XDG_DATA_HOME .. "/praxis") == 0, "startup created progress")

local ok, err = pcall(vim.cmd, "help praxis")
assert(ok, "help praxis failed: " .. tostring(err))
assert(vim.fn.expand("%:t") == "praxis.txt", "help opened an unexpected buffer")
vim.cmd("helpclose")

local bin = require("praxis.client").bin()
assert(vim.fn.executable(bin) == 1, "resolved engine is not executable: " .. bin)
local expected = assert(vim.env.PRAXIS_EXPECTED_BIN)
assert(
  vim.uv.fs_realpath(bin) == vim.uv.fs_realpath(expected),
  ("paired engine mismatch: %s != %s"):format(bin, expected)
)

local welcomed = false
local autocmd = vim.api.nvim_create_autocmd("BufEnter", {
  callback = function()
    if vim.b.praxis_owned then
      for _, line in ipairs(vim.api.nvim_buf_get_lines(0, 0, -1, false)) do
        if line:find("Welcome to Praxis.", 1, true) then
          welcomed = true
        end
      end
    end
  end,
})
vim.api.nvim_feedkeys(":Praxis\r", "mtx", false)
assert(
  vim.wait(5000, function()
    return welcomed
  end, 20),
  "Praxis did not open its welcome screen"
)
vim.api.nvim_del_autocmd(autocmd)
print("PASS installed plugin startup, help, engine pairing and first practice screen")
vim.cmd("qa!")
