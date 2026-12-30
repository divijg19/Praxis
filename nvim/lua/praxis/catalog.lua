local M = {}
local util = require("praxis.util")
local ui = require("praxis.ui")

local headings =
  { core = "Core Tutorial", optional = "Additional Lessons", Training = "Training", Trial = "Trials" }

local function matches(item, group, query)
  local text = table
    .concat({ item.name, item.id, item.stage, item.layer, item.tier, headings[group], item.concept }, " ")
    :lower()
  for term in query:gmatch("%S+") do
    if term == "done" or term == "todo" then
      if (term == "done") ~= (item.completed == true) then
        return false
      end
    elseif term:sub(1, 1) == "=" then
      if item.concept ~= term:sub(2) then
        return false
      end
    elseif not text:find(term:lower(), 1, true) then
      return false
    end
  end
  return true
end

local function render(items, problem, query, selected, view)
  local lines =
    { "Praxis Catalog", "[j/k] Move   [Enter] Open   [q] Back", "[f] Filter  [c] Clear  [x] Completed" }
  if query ~= "" then
    table.insert(lines, "Filter: " .. query)
  end
  local valid = items and vim.islist(items) and #items > 0
  local count = 0
  local ids, seen = {}, {}
  local previous, first, current
  if valid then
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
        or type(item.concept) ~= "string"
        or type(item.stage) ~= "string"
        or type(item.tier) ~= "string"
        or (item.completed ~= nil and type(item.completed) ~= "boolean")
      then
        valid = false
        break
      end
      seen[item.id] = true
      if matches(item, group, query) then
        count = count + 1
        if group ~= previous then
          table.insert(lines, "")
          table.insert(lines, headings[group])
          previous = group
        end
        table.insert(lines, (item.completed and "[x] " or "[ ] ") .. item.name)
        ids[#lines] = item.id
        first = first or #lines
        if item.id == selected then
          current = #lines
        end
      end
    end
  end
  if not valid then
    lines = { "Could not open the Catalog.", problem or "Invalid catalog response.", "", "[q] Back" }
  elseif not first then
    table.insert(lines, "No matches. [c] Clear filter")
  else
    lines[1] = ("Praxis Catalog  %d/%d"):format(count, #items)
  end
  local buf = ui.show("Praxis Catalog", lines, false)
  local opts = { buffer = buf, silent = true, nowait = true }
  vim.keymap.set("n", "q", function()
    util.continue("")
  end, opts)
  if not valid then
    return
  end
  local function filter(value)
    if value and not value:find("%c") and vim.api.nvim_get_current_buf() == buf then
      render(items, nil, vim.trim(value), ids[vim.api.nvim_win_get_cursor(0)[1]])
    end
  end
  vim.keymap.set("n", "f", function()
    vim.ui.input({ prompt = "Filter (words, =key, done/todo): ", default = query }, filter)
  end, opts)
  vim.keymap.set("n", "c", function()
    filter("")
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
        M.open(id, saved, query)
      end)
    end
  end, opts)
end

function M.open(selected, view, query)
  local items, problem = util.json({ "catalog", "--progress" })
  render(items, problem, query or "", selected, view)
end

return M
