local check, press, screen, D = ...
local client = require("praxis.client")
local input = require("praxis.input")
local items = vim.json.decode(D.read("catalog", "--progress"))
local function progress()
  return D.read("stats", "--json")
end
local before = progress()
D.open()
press("e")
local catalog = vim.api.nvim_get_current_buf()
local rows = vim.api.nvim_buf_get_lines(catalog, 0, -1, false)
local selectable = {}
for row, line in ipairs(rows) do
  if line:match("^..%[ %] ") then
    table.insert(selectable, row)
    check("published order " .. row, line:find(items[#selectable].name, 7, true) == 7)
  else
    vim.api.nvim_win_set_cursor(0, { row, 0 })
    press("<CR>")
    check("non-selectable row " .. row, vim.api.nvim_get_current_buf() == catalog)
  end
end
check("complete catalog", #selectable == #items and #items > 0)
press("gg")
check("first from title", vim.api.nvim_win_get_cursor(0)[1] == selectable[1])
press("4j")
check("count skips headings", vim.api.nvim_win_get_cursor(0)[1] == selectable[5])
press("4k")
check("reverse navigation", vim.api.nvim_win_get_cursor(0)[1] == selectable[1])
press("G")
press("<Up>")
check("arrow from end", vim.api.nvim_win_get_cursor(0)[1] == selectable[#items - 1])
press("<Down>")
check("arrow to end", vim.api.nvim_win_get_cursor(0)[1] == selectable[#items])
press("q")
check("browsing is inert", before == progress() and screen():find("Move to the star"))
press("e")
for i, item in ipairs(items) do
  vim.cmd("normal! zz")
  local top = vim.fn.winsaveview().topline
  local desc = assert(D.fixtures[item.id].description)
  press("<CR>")
  check("open " .. item.id, input.check_buffer(0, desc.content))
  if i == 1 then
    press("jllllll")
    vim.cmd("doautocmd CursorMoved")
    check("catalog controls excluded", screen():find("Star reached", 1, true))
  end
  press("q")
  check("return " .. item.id, vim.api.nvim_win_get_cursor(0)[1] == selectable[i])
  check("viewport " .. item.id, vim.fn.winsaveview().topline == top)
  if i == 1 then
    check("refreshed completion", vim.api.nvim_get_current_line():find("[x] ", 1, true))
  end
  press("j")
end
press("q")
check("return to Hub", screen():find("So far: 1 challenge completed", 1, true))
vim.system = function(_, _, callback)
  callback({ code = 0, signal = 0, stdout = vim.json.encode({ items[1], items[1] }) })
end
press("e")
check("reject duplicate identity", screen():find("invalid response", 1, true))
