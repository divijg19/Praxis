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
    Muted = "Comment",
    Selected = "Visual",
    Warning = "DiagnosticWarn",
    Rule = "NonText",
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

function M.columns(left, right, width)
  local gap = width - vim.fn.strdisplaywidth(left) - vim.fn.strdisplaywidth(right)
  if gap < 1 then
    return left .. " " .. right
  end
  return left .. string.rep(" ", gap) .. right
end

-- Measure the text area of this window, including splits and user gutters.
function M.size()
  local win = vim.api.nvim_get_current_win()
  local info = vim.fn.getwininfo(win)[1]
  local width = math.max(1, info.width - info.textoff)
  local height = vim.api.nvim_win_get_height(win)
  return {
    width = math.min(104, width),
    margin = math.max(0, math.floor((width - 104) / 2)),
    wide = width >= 80,
    height = height,
    compact = width < 60 or height < 16,
    small = width < 40 or height < 10,
  }
end

function M.wrap(text, width)
  local lines, line = {}, ""
  for word in text:gmatch("%S+") do
    if line ~= "" and vim.fn.strdisplaywidth(line .. " " .. word) > width then
      table.insert(lines, line)
      line = ""
    end
    if vim.fn.strdisplaywidth(word) > width then
      for _, char in ipairs(vim.fn.split(word, "\\zs")) do
        if line ~= "" and vim.fn.strdisplaywidth(line .. char) > width then
          table.insert(lines, line)
          line = ""
        end
        line = line .. char
      end
    else
      line = line == "" and word or line .. " " .. word
    end
  end
  table.insert(lines, line)
  return lines
end

function M.fit(text, width)
  if width <= 0 then
    return ""
  end
  if vim.fn.strdisplaywidth(text) <= width then
    return text
  end
  local out = ""
  for _, ch in ipairs(vim.fn.split(text, "\\zs")) do
    if vim.fn.strdisplaywidth(out .. ch .. "…") > width then
      break
    end
    out = out .. ch
  end
  return out .. "…"
end

function M.watch(buf, render)
  local win = vim.api.nvim_get_current_win()
  local group = vim.api.nvim_create_augroup("PraxisLayout" .. buf, { clear = true })
  local queued = false
  vim.api.nvim_create_autocmd({ "VimResized", "WinResized", "BufWinEnter", "WinEnter" }, {
    group = group,
    callback = function()
      if queued or vim.api.nvim_get_current_win() ~= win or vim.api.nvim_get_current_buf() ~= buf then
        return
      end
      queued = true
      vim.schedule(function()
        queued = false
        if vim.api.nvim_get_current_win() == win and vim.api.nvim_get_current_buf() == buf then
          render()
        end
      end)
    end,
  })
  vim.api.nvim_create_autocmd("BufWipeout", {
    buffer = buf,
    once = true,
    callback = function()
      vim.api.nvim_del_augroup_by_id(group)
    end,
  })
end

-- Pages are a view over an existing snapshot. Resizing never starts an attempt.
function M.render(buf, build)
  local size = M.size()
  local lines, styles = {}, {}
  local function add(text, role)
    local rows = vim.fn.strdisplaywidth(text) <= size.width and { text } or M.wrap(text, size.width)
    for _, line in ipairs(rows) do
      table.insert(lines, line)
      styles[#lines] = role
    end
  end
  if size.small then
    add("Resize to 40 × 12", "Warning")
    add("[q] Back")
  else
    build(add, size)
  end
  local pad = string.rep(" ", size.margin)
  local old = vim.api.nvim_buf_get_lines(buf, 0, -1, false)
  local first, last = 1, #lines
  for row, line in ipairs(lines) do
    if line ~= "" then
      lines[row] = pad .. line
    end
  end
  while first <= last and lines[first] == old[first] do
    first = first + 1
  end
  if #old == #lines then
    while last >= first and lines[last] == old[last] do
      last = last - 1
    end
  end
  if first > last and #old == #lines then
    return
  end
  local stop = #old == #lines and last or -1
  vim.api.nvim_buf_clear_namespace(buf, style, first - 1, stop)
  vim.bo[buf].modifiable = true
  vim.api.nvim_buf_set_lines(buf, first - 1, stop, false, vim.list_slice(lines, first, last))
  vim.bo[buf].modifiable = false
  for row = first, last do
    local line = lines[row]
    local role = styles[row]
    if role and #line > 0 then
      vim.api.nvim_buf_set_extmark(
        buf,
        style,
        row - 1,
        #pad,
        { end_col = #line, hl_group = "Praxis" .. role }
      )
    end
    for start, key, finish in line:gmatch("()%[([^%]]+)%]()") do
      if key ~= " " then
        vim.api.nvim_buf_set_extmark(buf, style, row - 1, start - 1, {
          end_col = finish - 1,
          hl_group = "Praxis" .. (key == "x" and "Complete" or "Key"),
          priority = 110,
        })
      end
    end
  end
end

function M.card(name, build, back)
  local opts = M.page(name, build, back)
  local function draw()
    local view = vim.fn.winsaveview()
    M.render(opts.buffer, build)
    vim.fn.winrestview(view)
  end
  M.watch(opts.buffer, draw)
  draw()
  return opts
end

function M.rule(size)
  return string.rep("─", math.floor(size.width / vim.fn.strdisplaywidth("─")))
end

-- Virtual lines keep feedback outside the replay buffer.
function M.note(buf, text)
  vim.api.nvim_buf_clear_namespace(buf, notes, 0, -1)
  if not text then
    return
  end
  local lines = {}
  for _, line in ipairs(M.wrap(text, M.size().width)) do
    table.insert(lines, { { line, "PraxisHint" } })
  end
  vim.api.nvim_buf_set_extmark(
    buf,
    notes,
    vim.api.nvim_win_get_cursor(0)[1] - 1,
    0,
    { virt_lines = lines, virt_lines_above = vim.fn.winline() + #lines > M.size().height }
  )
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
  vim.bo[buf].swapfile = false
  vim.bo[buf].undofile = false
  vim.bo[buf].modeline = false
  vim.api.nvim_set_option_value("buftype", "nofile", { buf = buf })
  vim.api.nvim_buf_set_name(buf, target)
  return buf
end

function M.show(name, lines, modifiable)
  local old = vim.api.nvim_get_current_buf()
  local buf = M.create_buffer(name)
  if type(lines) == "function" then
    vim.bo[buf].undolevels = -1
    M.render(buf, lines)
  else
    vim.bo[buf].undolevels = -1
    vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
    vim.bo[buf].undolevels = -123456
  end
  vim.api.nvim_set_option_value("modifiable", modifiable, { buf = buf })
  vim.api.nvim_set_current_buf(buf)
  -- Keep long goals readable even when the host normally edits with nowrap.
  vim.wo[0][0].wrap = true
  vim.wo[0][0].linebreak = true
  vim.wo[0][0].breakindent = false
  vim.wo[0][0].showbreak = "NONE"
  vim.wo[0][0].foldenable = false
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
  local back = on_back or require("praxis.navigation").return_to_previous
  local opts = M.card("Praxis", function(add, size)
    add(title, "Warning")
    if not size.compact then
      add("")
    end
    for _, line in ipairs(lines) do
      add(line)
    end
  end, back)
  vim.keymap.set("n", "<CR>", back, opts)
end

return M
