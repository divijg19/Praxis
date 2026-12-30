local M = {}
local ui = require("praxis.ui")
local util = require("praxis.util")

local function page(lines)
  local buf = ui.show("Praxis Round", lines, false)
  local opts = { buffer = buf, nowait = true, silent = true }
  vim.keymap.set("n", "q", function()
    util.continue("")
  end, opts)
  return opts
end

local function preview(seed, count)
  local items, problem = util.json({ "round", seed, "--count", count, "--json" })
  local seen = {}
  if items and vim.islist(items) and #items == tonumber(count) then
    for _, item in ipairs(items) do
      if
        type(item) ~= "table"
        or type(item.id) ~= "string"
        or not item.id:match("^[%w_]+$")
        or seen[item.id]
        or type(item.name) ~= "string"
        or item.name == ""
        or item.name:find("%c")
      then
        return page({ "Invalid round response.", "[q] Back" })
      end
      seen[item.id] = true
    end
  else
    return page({ problem or "Invalid round response.", "[q] Back" })
  end
  local function show(index)
    if index > #items then
      page({ "Round complete.", "Seed: " .. seed, "[q] Home" })
      return
    end
    local lines = { "Practice Round", "[Enter] Begin or resume   [q] Back", "Seed: " .. seed }
    for i, item in ipairs(items) do
      table.insert(lines, ("%s %d  %s"):format(i == index and ">" or " ", i, item.name))
    end
    local opts = page(lines)
    vim.api.nvim_win_set_cursor(0, { 3 + index, 0 })
    local function start(i)
      if not items[i] then
        return show(i)
      end
      require("praxis.challenge").open(items[i].id, function()
        show(i)
      end, function()
        start(i + 1)
      end)
    end
    vim.keymap.set("n", "<CR>", function()
      start(index)
    end, opts)
  end
  show(1)
end

function M.prompt(total)
  local buf = vim.api.nvim_get_current_buf()
  vim.ui.input({ prompt = "Round seed: " }, function(seed)
    if not seed or seed == "" or vim.api.nvim_get_current_buf() ~= buf then
      return
    end
    if #seed > 128 or seed:find("%c") then
      return page({ "Use a single line of up to 128 bytes.", "[q] Back" })
    end
    vim.ui.input({ prompt = ("Exercises (1-%d, default 5): "):format(total) }, function(count)
      if not count or vim.api.nvim_get_current_buf() ~= buf then
        return
      end
      count = count == "" and "5" or count
      if not count:match("^%d+$") or tonumber(count) < 1 or tonumber(count) > total then
        return page({ "Choose a count between 1 and " .. total .. ".", "[q] Back" })
      end
      preview(seed, count)
    end)
  end)
end
return M
