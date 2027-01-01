local M = {}
local ui = require("praxis.ui")

local function plural(n, word)
  return n .. " " .. word .. (n == 1 and "" or "s")
end

-- A missing breakdown must never invalidate a verified solve.
local function checked_actions(v)
  local total = 0
  if type(v.actions) == "table" and vim.islist(v.actions) then
    for _, a in ipairs(v.actions) do
      if
        type(a) ~= "table"
        or type(a.key) ~= "string"
        or type(a.label) ~= "string"
        or not vim.islist(a.keys)
        or a.key:find("%c")
        or a.label:find("%c")
        or type(a.count) ~= "number"
        or #a.keys * a.count ~= a.cost
        or a.count < 1
        or a.count % 1 ~= 0
        or type(a.cost) ~= "number"
        or a.cost < a.count
        or a.cost % 1 ~= 0
      then
        return nil
      end
      for _, key in ipairs(a.keys) do
        if type(key) ~= "string" or key:find("%c") then
          return nil
        end
      end
      total = total + a.cost
    end
    if total == v.keys then
      return v.actions
    end
  end
end

local function action_text(a)
  if a.key == "Text" then
    return plural(a.cost, "typed character")
  end
  if a.key == "Search" or a.key == "Other" then
    return a.label .. " · " .. plural(a.cost, "key")
  end
  return a.key .. (a.count > 1 and " ×" .. a.count or "")
end

local function explain(a)
  if a.key == "Other" or a.key == "Search" then
    return action_text(a)
  end
  local name = action_text(a)
  if a.label ~= a.key and a.key ~= "Text" then
    name = name .. "  " .. a.label
  end
  return name .. " · " .. plural(a.cost, "key")
end

local function metrics(v)
  return ("Keys: %d   Par: %d"):format(v.keys, v.par)
    .. (v.hint_cost > 0 and "   Hints: +" .. v.hint_cost or "")
end

local function destination(v, route)
  local item = v.next
  if route then
    item = route.next
  end
  if not item then
    return nil, route and route.finish or "Home"
  end
  if item.layer == "Trial" then
    return item.goal, "Next Trial"
  end
  if not route and v.core.completed == v.core.total then
    return item.goal, ("Practice %s · %d/%d"):format(item.name, item.completions, v.practice_target)
  end
  return item.goal, item.name
end

local function summary(desc, v, route, actions)
  local preview = {}
  for i = 1, math.min(5, #actions) do
    preview[i] = action_text(actions[i])
  end
  if #actions > 5 then
    table.insert(preview, "…")
  end
  local goal, action = destination(v, route)
  return function(add, size)
    local core = v.core
    local wide = size.wide and not size.compact
    local function row(left, right, role)
      if not wide then
        add(ui.fit(left, size.width), role)
        return
      end
      local split = math.floor(size.width / 2)
      left = ui.fit(left, split - 2)
      add(
        left
          .. string.rep(" ", split - vim.fn.strdisplaywidth(left))
          .. ui.fit(right or "", size.width - split),
        role
      )
    end
    add(desc.outcome, "Complete")
    if not size.compact then
      add("")
    end
    row(table.concat(preview, " · "), "Breakdown", "Section")
    row(desc.layer == "Tutorial" and plural(v.keys, "keystroke") or metrics(v), explain(actions[1]), "Muted")
    if wide then
      for i = 2, math.min(3, #actions) do
        row("", explain(actions[i]), "Muted")
      end
    end
    if not size.compact then
      add("")
    end
    if core.completed < core.total then
      add(("Core · %d of %d"):format(core.completed, core.total), "Muted")
    elseif v.graduated then
      add(("Core complete · %d of %d"):format(core.completed, core.total), "Complete")
    else
      add(
        ("Practice · %d/%d"):format(math.min(v.completions, v.practice_target), v.practice_target),
        "Muted"
      )
    end
    add(ui.rule(size), "Rule")
    if goal then
      add(goal, "Title")
    end
    if vim.fn.strdisplaywidth(action) + 8 > size.width then
      local name, target = action:match("^Practice (.+) · (%d+/%d+)$")
      add(name or action)
      action = target and "Practice · " .. target or "Continue"
    end
    add("[Enter] " .. action, "Key")
    if not size.compact then
      add("")
    end
    add("[d] Details   [r] Retry   [q] Back", "Muted")
  end
end

-- Keep editing costs on the engine's physical-key boundary. Text and search
-- terms arrive as private categories, never as their individual characters.
local function details(desc, v, actions, back)
  local totals, order = {}, {}
  for _, a in ipairs(actions) do
    for _, key in ipairs(a.keys) do
      if not totals[key] then
        table.insert(order, key)
      end
      totals[key] = (totals[key] or 0) + a.count
    end
  end
  local page, limit = 1, 128
  local last = math.ceil(#actions / limit)
  local function build(add, size)
    add(ui.columns("Details", "[q] Back", size.width), "Title")
    add(desc.name .. " · " .. plural(v.keys, "keystroke"), "Muted")
    add("")
    add("In order", "Section")
    if last > 1 then
      add(("[ Earlier    ] Later     %d/%d"):format(page, last), "Muted")
    end
    for i = (page - 1) * limit + 1, math.min(page * limit, #actions) do
      add(i .. ".  " .. explain(actions[i]))
    end
    add("")
    add("Totals by key", "Section")
    for _, key in ipairs(order) do
      add(ui.columns(key, "×" .. totals[key], math.min(32, size.width)))
    end
    add("")
    add(
      ("Practice · %d/%d   ·   %s"):format(
        math.min(v.completions, v.practice_target),
        v.practice_target,
        plural(v.completions, "lifetime solve")
      ),
      "Muted"
    )
    if desc.layer ~= "Tutorial" then
      add(metrics(v), "Muted")
      add("Marks: " .. string.rep("*", v.marks) .. string.rep("-", 3 - v.marks), "Complete")
      add(
        ("Keys plus hint cost earn three marks through %d, two through %d and one above that. Every solve counts."):format(
          v.par,
          v.two_mark_limit
        )
      )
    end
    if v.idea then
      add("")
      add("Practice idea", "Section")
      add(v.idea)
    end
    add("")
    add("[q] Back to result")
  end
  local opts = ui.card("Praxis Details", build, back)
  vim.keymap.set("n", "d", back, opts)
  if last > 1 then
    for key, delta in pairs({ ["["] = -1, ["]"] = 1 }) do
      vim.keymap.set("n", key, function()
        page = math.max(1, math.min(last, page + delta))
        ui.render(opts.buffer, build)
        vim.api.nvim_win_set_cursor(0, { 1, 0 })
      end, opts)
    end
  end
end

function M.open(desc, v, route, back, retry, continue)
  local actions = checked_actions(v)
    or { { key = "Other", label = "Other input", cost = v.keys, count = v.keys, keys = { "Other input" } } }
  local build = summary(desc, v, route, actions)
  local function show()
    local opts = ui.card("Praxis Result", build, back)
    vim.keymap.set("n", "d", function()
      details(desc, v, actions, show)
    end, opts)
    vim.keymap.set("n", "r", retry, opts)
    vim.keymap.set("n", "<CR>", function()
      if ui.size().small then
        return
      end
      if continue then
        return continue()
      end
      if v.next then
        return require("praxis").open(v.next.id)
      end
      require("praxis").open()
    end, opts)
  end
  show()
end
return M
