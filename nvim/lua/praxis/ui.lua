local M = {}

local notes = vim.api.nvim_create_namespace("praxis_notes")

-- Virtual lines keep long feedback out of the command line and the replay buffer.
function M.note(buf, text)
  vim.api.nvim_buf_clear_namespace(buf, notes, 0, -1)
  if not text then
    return
  end
  local width = vim.api.nvim_win_get_width(0) - vim.fn.getwininfo(vim.api.nvim_get_current_win())[1].textoff
  local lines, line = {}, ""
  for word in text:gmatch("%S+") do
    if line ~= "" and vim.fn.strdisplaywidth(line .. " " .. word) > width then
      table.insert(lines, { { line, "MoreMsg" } })
      line = ""
    end
    line = line == "" and word or line .. " " .. word
  end
  table.insert(lines, { { line, "MoreMsg" } })
  vim.api.nvim_buf_set_extmark(buf, notes, vim.api.nvim_win_get_cursor(0)[1] - 1, 0, { virt_lines = lines })
end

function M.create_buffer(name)
  local taken = {}
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    taken[vim.fn.fnamemodify(vim.api.nvim_buf_get_name(b), ":t")] = true
  end
  local target = name
  local suffix = 2
  while taken[target] do
    target = name .. " " .. suffix
    suffix = suffix + 1
  end
  local buf = vim.api.nvim_create_buf(false, true)
  vim.b[buf].praxis_owned = true
  vim.api.nvim_set_option_value("buftype", "nofile", { buf = buf })
  vim.api.nvim_buf_set_name(buf, target)
  return buf
end

function M.show(name, lines, modifiable)
  local old = vim.api.nvim_get_current_buf()
  local buf = M.create_buffer(name)
  vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
  vim.api.nvim_set_option_value("modifiable", modifiable, { buf = buf })
  vim.api.nvim_set_current_buf(buf)
  local util = require("praxis.util")
  if util.is_scratch(old) and #vim.fn.win_findbuf(old) == 0 then
    util.close(old)
  end
  return buf
end

function M.recovery(title, lines)
  local display = { title, "" }
  for _, l in ipairs(lines) do
    table.insert(display, l)
  end
  local buf = M.show("Praxis", display, false)

  local function back()
    require("praxis.util").return_to_previous()
  end

  vim.keymap.set("n", "<CR>", back, { buffer = buf, nowait = true, silent = true })
  vim.keymap.set("n", "q", back, { buffer = buf, nowait = true, silent = true })
end

return M
