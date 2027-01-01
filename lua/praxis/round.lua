local M = {}
local ui = require("praxis.ui")
local client = require("praxis.client")

local function page(lines)
  return ui.page("Praxis Round", lines)
end

local function preview(items, seed, total)
  local function show(index)
    local done = index > #items
    local opts = ui.card("Praxis Round", function(add, size)
      add(
        done and "Round complete." or ("Practice Round  %d/%d"):format(index, #items),
        done and "Complete" or "Title"
      )
      add(ui.fit("Seed: " .. seed, size.width), "Muted")
      if done then
        add((#items .. " of " .. #items .. " solved"), "Section")
        add("[Enter] Replay   [m] New   [q] Home")
        return
      end
      add("[Enter] Begin or resume   [q] Back")
      for i, item in ipairs(items) do
        local marker = i == index and ">" or i < index and "x" or " "
        add(
          ui.fit(("%s %d  %s"):format(marker, i, item.name), size.width),
          i == index and "Selected" or i < index and "Complete" or nil
        )
      end
    end)
    if done then
      vim.keymap.set("n", "<CR>", function()
        if not ui.size().small then
          show(1)
        end
      end, opts)
      vim.keymap.set("n", "m", function()
        if not ui.size().small then
          M.prompt(total)
        end
      end, opts)
      return
    end
    vim.api.nvim_win_set_cursor(0, { 3 + index, 0 })
    local function start(i)
      if not items[i] then
        return show(i)
      end
      require("praxis.challenge").open(items[i].id, function()
        show(i)
      end, function()
        start(i + 1)
      end, { next = items[i + 1], finish = "Finish round", position = ("Mix %d/%d"):format(i, #items) })
    end
    vim.keymap.set("n", "<CR>", function()
      if not ui.size().small then
        start(index)
      end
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
      client.load({ op = "mix", seed = seed, count = tonumber(count) }, function()
        require("praxis").open()
      end, function(items)
        preview(items, seed, total)
      end)
    end)
  end)
end
return M
