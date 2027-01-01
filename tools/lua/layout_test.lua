local check, press, screen, D = ...
local ui = require("praxis.ui")
local original = vim.api.nvim_get_current_buf()
vim.o.columns = 120
vim.cmd("vsplit")
vim.api.nvim_win_set_width(0, 49)
vim.wo.number = true
vim.wo.signcolumn = "yes"
D.open()
check("subtract gutters", ui.size().width < 49)
check("window actions", screen():find("[Enter] Begin", 1, true))
vim.api.nvim_win_set_width(0, 32)
vim.cmd("doautocmd WinResized")
vim.wait(5)
check("narrow recovery", screen():find("Resize") and screen():find("Back"))
vim.api.nvim_win_set_width(0, 60)
vim.cmd("doautocmd WinResized")
vim.wait(5)
check("recover in place", screen():find("Move to the star"))
for _, line in ipairs(ui.wrap("短い averylongword", 4)) do
  check("cell width", vim.fn.strdisplaywidth(line) <= 4)
end
press("e")
press("G")
local lastid = vim.trim(D.read("catalog", "--ids")):match("([%w_]+)$")
local d = D.fixtures[lastid].description
check("preview follows final task", screen():find(d.goal, 1, true) and vim.fn.line("$") <= ui.size().height)
press("<CR>")
check("narrow selection", vim.wo.winbar:find(d.goal, 1, true))
press("q")
check("narrow return", vim.api.nvim_get_current_line():find(d.name, 1, true))
press("gg")
check("recover first", screen():find("Move to the star"))
press("q")
press("q")
check("origin", vim.api.nvim_get_current_buf() == original)
vim.cmd("close")
