local check = ...
local ui = require("praxis.ui")
local buf = ui.show("Praxis", function(add)
  add("Practice", "Title")
  add("[q] Back")
  add("[x] Done")
end, false)
local ns = vim.api.nvim_get_namespaces()
local marks = vim.api.nvim_buf_get_extmarks(buf, ns.praxis_style, 0, -1, { details = true })
check("title", marks[1][4].hl_group == "PraxisTitle")
check("actions", marks[2][4].hl_group == "PraxisKey")
check("completed", marks[3][4].hl_group == "PraxisComplete")
vim.api.nvim_set_hl(0, "PraxisKey", { link = "Number" })
vim.cmd("doautocmd ColorScheme")
check("user override", vim.api.nvim_get_hl(0, { name = "PraxisKey" }).link == "Number")
ui.note(buf, string.rep("界", 100))
local note = vim.api.nvim_buf_get_extmarks(buf, ns.praxis_notes, 0, -1, { details = true })[1]
for _, line in ipairs(note[4].virt_lines) do
  check("display cells", vim.fn.strdisplaywidth(line[1][1]) <= vim.api.nvim_win_get_width(0))
end
