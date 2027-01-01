local check, press, screen, D = ...
local client = require("praxis.client")
vim.wo.wrap = false
vim.wo.winbar = "My editor"
local original = vim.api.nvim_get_current_buf()
vim.g.mapleader = " "
D.open("find_diw_combo")
local lines = screen()
check("wrapped practice", vim.wo.wrap)
check(
  "actions in bar",
  vim.wo.statusline:find("Spcr") and vim.wo.statusline:find("Spch") and vim.wo.statusline:find("Back")
)
local starts = D.status().starts
vim.o.columns = 44
vim.cmd("doautocmd VimResized")
vim.wait(5)
check("compact strip", not vim.wo.statusline:find("Training") and vim.wo.statusline:find("Retry"))
check("resize preserves attempt", starts == D.status().starts and lines == screen())
press("fddiw")
vim.cmd("doautocmd TextChanged")
check("verified", screen():find("Middle word cleared") and not vim.wo.statusline:find("Spch"))
press("r")
check("retry restores controls", vim.wo.statusline:find("Spch"))
press("q")
press("q")
check(
  "editor restored",
  vim.api.nvim_get_current_buf() == original and not vim.wo.wrap and vim.wo.winbar == "My editor"
)
