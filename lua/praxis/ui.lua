local M = {}

function M.leader()
  local leader = vim.g.mapleader
  if not leader or leader == "" then
    return "\\"
  end
  return leader == " " and "Spc" or vim.fn.keytrans(leader)
end

local notes = vim.api.nvim_create_namespace("praxis_notes")
local style = vim.api.nvim_create_namespace("praxis_style")
local function highlights()
  for name, link in pairs({
    Title = "Title",
    Key = "Special",
    Hint = "MoreMsg",
    Complete = "DiagnosticOk",
    Section = "Directory",
  }) do
    vim.api.nvim_set_hl(0, "Praxis" .. name, { default = true, link = link })
  end
end
highlights()
vim.api.nvim_create_autocmd("ColorScheme", {
  group = vim.api.nvim_create_augroup("PraxisStyle", { clear = true }),
  callback = highlights,
})

function M.decorate(buf, lines, practice)
  vim.api.nvim_buf_clear_namespace(buf, style, 0, -1)
  local function mark(row, start, finish, group)
    vim.api.nvim_buf_set_extmark(
      buf,
      style,
      row - 1,
      start,
      { end_col = finish, hl_group = "Praxis" .. group }
    )
  end
  mark(1, 0, #lines[1], lines[1] == "Run verified." and "Complete" or "Title")
  if practice then
    return
  end
  for row, line in ipairs(lines) do
    if
      line:match("^Next:")
      or line:match("^First:")
      or (row > 1 and lines[row - 1] == "" and (lines[row + 1] or ""):match("^%[[ x]%]"))
    then
      mark(row, 0, #line, "Section")
    end
    for start, key, finish in line:gmatch("()%[([^%]]+)%]()") do
      if key ~= " " then
        mark(row, start - 1, finish - 1, key == "x" and "Complete" or "Key")
      end
    end
  end
end

-- Virtual lines keep long feedback out of the command line and the replay buffer.
function M.note(buf, text)
  vim.api.nvim_buf_clear_namespace(buf, notes, 0, -1)
  if not text then
    return
  end
  local width =
    math.max(1, vim.api.nvim_win_get_width(0) - vim.fn.getwininfo(vim.api.nvim_get_current_win())[1].textoff)
  local lines, line = {}, ""
  for word in text:gmatch("%S+") do
    if line ~= "" and vim.fn.strdisplaywidth(line .. " " .. word) > width then
      table.insert(lines, { { line, "PraxisHint" } })
      line = ""
    end
    if vim.fn.strdisplaywidth(word) > width then
      for _, char in ipairs(vim.fn.split(word, "\\zs")) do
        if line ~= "" and vim.fn.strdisplaywidth(line .. char) > width then
          table.insert(lines, { { line, "PraxisHint" } })
          line = ""
        end
        line = line .. char
      end
    else
      line = line == "" and word or line .. " " .. word
    end
  end
  table.insert(lines, { { line, "PraxisHint" } })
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
  M.decorate(buf, lines, name:match("^Praxis: "))
  vim.api.nvim_set_option_value("modifiable", modifiable, { buf = buf })
  vim.api.nvim_set_current_buf(buf)
  local navigation = require("praxis.navigation")
  if navigation.is_scratch(old) and #vim.fn.win_findbuf(old) == 0 then
    navigation.close(old)
  end
  return buf
end

function M.page(name, lines, back)
  local opts = { buffer = M.show(name, lines, false), silent = true, nowait = true }
  vim.keymap.set("n", "q", back or function()
    require("praxis").open()
  end, opts)
  return opts
end

function M.recovery(title, lines, on_back)
  local display = { title, "" }
  for _, l in ipairs(lines) do
    table.insert(display, l)
  end
  local back = on_back or require("praxis.navigation").return_to_previous
  local opts = M.page("Praxis", display, back)
  vim.keymap.set("n", "<CR>", back, opts)
end

return M
