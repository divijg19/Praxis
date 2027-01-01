local M = {}
local client = require("praxis.client")
local ui = require("praxis.ui")

local headings =
  { core = "Core Tutorial", optional = "Additional Lessons", Training = "Training", Trial = "Trials" }

local function matches(item, group, query)
  local text = table
    .concat({ item.name, item.goal, item.id, item.stage, item.layer, item.tier, headings[group], item.concept }, " ")
    :lower()
  for term in query:gmatch("%S+") do
    if term == "done" or term == "todo" then
      if (term == "done") ~= (item.completed == true) then
        return false
      end
    elseif term:sub(1, 1) == "=" then
      if item.layer == "Trial" or item.concept ~= term:sub(2) then
        return false
      end
    elseif not text:find(term:lower(), 1, true) then
      return false
    end
  end
  return true
end

local api = vim.api
local function home()
  require("praxis").open()
end

local function render(items, query, selected, view)
  local rows, index = {}, 1
  local nearest = math.huge
  local origin = 1
  for n, item in ipairs(items) do
    if item.id == selected then
      origin = n
    end
  end
  for n, item in ipairs(items) do
    local group = item.layer == "Tutorial" and item.tier or item.layer
    if matches(item, group, query) then
      table.insert(rows, item)
      local distance = math.abs(n - origin)
      if distance < nearest then
        index = #rows
        nearest = distance
      end
    end
  end
  local header, offset = 4, 0
  local function draw(add, size)
    local current = rows[index]
    local left = size.wide and math.floor(size.width * 0.49) or size.width
    add(ui.columns("Explore", #rows .. "/" .. #items, size.width), "Title")
    if not current then
      if query ~= "" then
        add(ui.fit("Filter: " .. query, size.width))
      end
      add("No matches. [c] Clear filter")
      add("[f] Filter   [q] Back")
      return
    end
    add(ui.fit(query == "" and "Move with j/k or arrows" or "Filter: " .. query, size.width), "Muted")
    add("[Enter] Open [f] Filter [c] Clear [q]")
    if size.wide then
      add(ui.rule(size), "Rule")
    else
      add(current.goal, "Section")
      local technique = current.concept ~= "" and (" · " .. current.concept) or ""
      add(
        ui.fit(
          (current.tier == "core" and "Core" or current.layer)
            .. technique
            .. " · "
            .. current.completions
            .. " solves",
          size.width
        ),
        "Muted"
      )
    end
    header = size.wide and 4 or 5
    -- Keep the preview on screen throughout the narrow list.
    local available = size.height - header
    offset = size.wide and 0 or math.floor((index - 1) / available) * available
    local last = size.wide and #rows or math.min(#rows, offset + available)
    for n = offset + 1, last do
      local row = rows[n]
      local mark = n == index and "> " or "  "
      local name = mark .. (row.completed and "[x] " or "[ ] ") .. row.name
      local count = tostring(row.completions)
      add(ui.columns(ui.fit(name, left - #count - 2), count, left), n == index and "Selected" or nil)
    end
    if size.wide then
      for _ = #rows + 1, 8 do
        add("")
      end
    end
  end
  local opts = ui.card("Praxis Explore", draw)
  local buf = opts.buffer
  local preview = api.nvim_create_namespace("praxis_preview")
  local function paint()
    api.nvim_buf_clear_namespace(buf, preview, 0, -1)
    local size = ui.size()
    if size.small or not size.wide or not rows[index] then
      return
    end
    local left = math.floor(size.width * 0.49) + 4
    local current = rows[index]
    local parts = {
      { current.name, "Title" },
      { current.goal, "Section" },
      { "", "Muted" },
      {
        current.layer == "Trial" and "Trial"
          or (current.tier == "core" and "Core" or current.layer) .. " · " .. current.stage,
        "Muted",
      },
      { current.completions .. " verified " .. (current.completions == 1 and "solve" or "solves"), "Muted" },
    }
    if current.layer ~= "Trial" then
      table.insert(parts, { current.concept .. " · " .. current.guidance, "Muted" })
    end
    local first = math.max(header, vim.fn.line("w0") - 1)
    local row = math.min(first, api.nvim_buf_line_count(buf) - 8)
    for _, part in ipairs(parts) do
      for _, line in ipairs(ui.wrap(part[1], size.width - left)) do
        if row >= api.nvim_buf_line_count(buf) then
          return
        end
        api.nvim_buf_set_extmark(
          buf,
          preview,
          row,
          0,
          { virt_text = { { line, "Praxis" .. part[2] } }, virt_text_win_col = left + size.margin }
        )
        row = row + 1
      end
    end
  end
  local function select(n)
    if not rows[1] or ui.size().small then
      return
    end
    index = math.max(1, math.min(#rows, n))
    local saved = vim.fn.winsaveview()
    ui.render(buf, draw)
    vim.fn.winrestview(saved)
    api.nvim_win_set_cursor(0, { header + index - offset, ui.size().margin + 6 })
    paint()
  end
  select(index)
  if view and ui.size().wide and rows[index] and not ui.size().small then
    view.lnum = header + index - offset
    vim.fn.winrestview(view)
    paint()
  end
  api.nvim_create_autocmd("CursorMoved", {
    buffer = buf,
    callback = function()
      local line = api.nvim_win_get_cursor(0)[1]
      if line <= header then
        return
      end
      local n = line - header + offset
      if rows[n] and n ~= index then
        select(n)
      end
    end,
  })
  api.nvim_create_autocmd({ "WinScrolled", "WinResized", "VimResized" }, {
    buffer = buf,
    callback = function(ev)
      vim.schedule(function()
        if api.nvim_get_current_buf() == buf then
          if ev.event == "WinScrolled" then
            paint()
          else
            select(index)
          end
        end
      end)
    end,
  })
  local function filter(value)
    if value and not value:find("%c") and api.nvim_get_current_buf() == buf then
      render(items, vim.trim(value), rows[index] and rows[index].id)
    end
  end
  vim.keymap.set("n", "f", function()
    if not ui.size().small then
      vim.ui.input({ prompt = "Filter (words, =key, done/todo): ", default = query }, filter)
    end
  end, opts)
  vim.keymap.set("n", "c", function()
    if not ui.size().small then
      filter("")
    end
  end, opts)
  for key, step in pairs({ j = 1, k = -1, ["<Down>"] = 1, ["<Up>"] = -1 }) do
    vim.keymap.set("n", key, function()
      select(index + step * vim.v.count1)
    end, opts)
  end
  vim.keymap.set("n", "gg", function()
    select(1)
  end, opts)
  vim.keymap.set("n", "G", function()
    select(#rows)
  end, opts)
  vim.keymap.set("n", "<CR>", function()
    local line = api.nvim_win_get_cursor(0)[1]
    if line <= header or not rows[line - header + offset] or ui.size().small then
      return
    end
    index = line - header + offset
    local saved = vim.fn.winsaveview()
    local function open(n)
      local function back()
        M.open(rows[n].id, saved, query)
      end
      if query == "" then
        return require("praxis.challenge").open(rows[n].id, back)
      end
      require("praxis.challenge").open(rows[n].id, back, function()
        if rows[n + 1] then
          open(n + 1)
        else
          back()
        end
      end, { next = rows[n + 1], finish = "Explore", position = "Explore" })
    end
    open(index)
  end, opts)
end
function M.open(selected, view, query)
  client.load({ op = "explore" }, home, function(items)
    render(items, query or "", selected, view)
  end)
end
return M
