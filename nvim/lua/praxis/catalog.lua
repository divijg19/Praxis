local M = {}
local util = require("praxis.util")
local ui = require("praxis.ui")

local headings =
  { core = "Core Tutorial", optional = "Additional Lessons", Training = "Training", Trial = "Trials" }

function M.open(selected, view)
  local items, problem = util.json({ "catalog", "--progress" })
  local lines = { "Praxis Catalog", "[j/k] Move   [Enter] Open   [q] Back", "[x] Completed" }
  local ids, seen = {}, {}
  local previous, first, current
  if items and vim.islist(items) then
    for _, item in ipairs(items) do
      local group = type(item) == "table" and (item.layer == "Tutorial" and item.tier or item.layer)
      if
        not headings[group]
        or type(item.id) ~= "string"
        or not item.id:match("^[%w_]+$")
        or seen[item.id]
        or type(item.name) ~= "string"
        or item.name == ""
        or item.name:find("%c")
        or (item.completed ~= nil and type(item.completed) ~= "boolean")
      then
        first = nil
        break
      end
      if group ~= previous then
        table.insert(lines, "")
        table.insert(lines, headings[group])
        previous = group
      end
      table.insert(lines, (item.completed and "[x] " or "[ ] ") .. item.name)
      ids[#lines] = item.id
      seen[item.id] = true
      first = first or #lines
      if item.id == selected then
        current = #lines
      end
    end
  end
  if not first then
    lines = { "Could not open the Catalog.", problem or "Invalid catalog response.", "", "[q] Back" }
  end
  local buf = ui.show("Praxis Catalog", lines, false)
  local opts = { buffer = buf, silent = true, nowait = true }
  vim.keymap.set("n", "q", function()
    util.continue("")
  end, opts)
  if not first then
    return
  end
  local function select_row(row)
    vim.api.nvim_win_set_cursor(0, { row, 4 })
  end
  select_row(current or first)
  if current and view then
    view.lnum = current
    vim.fn.winrestview(view)
  end
  local function move(step)
    local row = vim.api.nvim_win_get_cursor(0)[1]
    local remaining = vim.v.count1
    while remaining > 0 do
      row = row + step
      if row < 1 or row > #lines then
        select_row(step < 0 and first or #lines)
        return
      end
      if ids[row] then
        remaining = remaining - 1
      end
    end
    select_row(row)
  end
  for key, step in pairs({ j = 1, k = -1, ["<Down>"] = 1, ["<Up>"] = -1 }) do
    vim.keymap.set("n", key, function()
      move(step)
    end, opts)
  end
  vim.keymap.set("n", "<CR>", function()
    local id = ids[vim.api.nvim_win_get_cursor(0)[1]]
    if id then
      local saved = vim.fn.winsaveview()
      require("praxis.challenge").open(id, function()
        M.open(id, saved)
      end)
    end
  end, opts)
end

return M
