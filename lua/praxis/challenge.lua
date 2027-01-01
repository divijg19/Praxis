local M = {}
local client = require("praxis.client")
local input = require("praxis.input")
local ui = require("praxis.ui")
local api = vim.api

local function verify(desc, captured, route, back, retry, continue)
  local function message(title, body, can_retry)
    local opts = ui.card("Praxis Verification", function(add)
      add(title, "Title")
      if body then
        add(body, "Muted")
      end
      add(can_retry and "[r] Retry   [q] Back" or "[q] Back")
    end, back)
    if can_retry then
      vim.keymap.set("n", "r", retry, opts)
    end
    return opts
  end
  message("Verifying…")
  local function show(v)
    if v.verified then
      require("praxis.result").open(desc, v, route, back, retry, continue)
    else
      local reason = v.reason
      if reason == "invalid key in log" or reason == "empty key log" then
        reason = "Retry with typed Vim keys. Avoid mappings, paste and Ex commands."
      end
      message("Run could not be verified.", "No completion was recorded. " .. reason, true)
    end
  end
  local function reconcile(problem)
    client.request({ op = "receipt", id = desc.id, attempt = desc.attempt }, function(v, err)
      if v and not v.pending then
        return show(v)
      end
      if v or (err and err:find("replaced or reset", 1, true)) then
        return message("Could not verify this run.", err or problem, true)
      end
      local opts = message("Could not confirm the result.", err .. " [Enter] Check again")
      vim.keymap.set("n", "<CR>", function()
        if not vim.b.praxis_busy then
          reconcile(problem)
        end
      end, opts)
    end)
  end
  client.request(
    { op = "complete", id = desc.id, attempt = desc.attempt, input = captured },
    function(v, problem)
      if v then
        return show(v)
      end
      reconcile(problem)
    end
  )
end

local function active(desc, route, back, retry, continue)
  local editable = desc.verify == "buffer"
  local buf = ui.show("Praxis: " .. desc.name, desc.content, editable)
  api.nvim_win_set_cursor(0, { desc.start_row, desc.start_col })
  local restore = require("praxis.isolation").protect(buf)
  local capture = input.start(buf)
  local phase = "active"
  local leader = ui.leader()
  local hints = desc.hints or {}
  local shown, total, preview = 0, 0, nil
  local note
  local function annotate(text)
    note = text
    ui.note(buf, text)
  end
  local function draw()
    if phase ~= "active" then
      return
    end
    local s = ui.size()
    local goal, concept = desc.goal, desc.concept
    local controls = leader
      .. "r Retry  "
      .. leader
      .. "? Help  "
      .. (#hints > 0 and leader .. "h Hint  " or "")
      .. "q Back"
    if vim.fn.strdisplaywidth(controls) > s.width then
      controls = controls:gsub("  ", " ")
    end
    if s.width < 40 or s.height < 9 then
      controls = "[q] Back · Resize to 40 × 12"
    end
    local title = route and route.position or desc.layer
    if concept and concept ~= "" then
      if vim.fn.strdisplaywidth(goal .. concept) + 1 <= s.width then
        goal = ui.columns(goal, concept, s.width)
      else
        title = concept
      end
    end
    if vim.fn.strdisplaywidth(title .. controls) + 1 <= s.width then
      controls = ui.columns(title, controls, s.width)
    end
    vim.wo[0][0].winbar = "%#PraxisTitle#" .. ui.fit(goal, s.width):gsub("%%", "%%%%")
    vim.wo[0][0].statusline = "%#PraxisKey#" .. ui.fit(controls, s.width):gsub("%%", "%%%%")
    if note then
      annotate(note)
    end
  end
  local function stop(next_phase)
    phase = next_phase
    local captured = capture.stop()
    restore()
    return captured
  end
  api.nvim_create_autocmd({ "BufLeave", "WinLeave", "BufWipeout", "VimLeavePre" }, {
    buffer = buf,
    callback = function()
      if phase == "active" then
        stop("interrupted")
        vim.bo[buf].modifiable = false
      end
    end,
  })
  api.nvim_create_autocmd({ "WinEnter", "BufEnter" }, {
    buffer = buf,
    callback = function()
      if phase == "interrupted" then
        vim.wo[0][0].winbar = "%#PraxisWarning#Interrupted · "
          .. leader:gsub("%%", "%%%%")
          .. "r Retry   q Back"
        annotate("Practice interrupted. No completion was recorded.")
      end
    end,
  })
  local function check()
    if phase ~= "active" or vim.b[buf].praxis_busy or vim.fn.mode(1) ~= "n" then
      return
    end
    if editable then
      if not input.check_buffer(buf, desc.result) then
        return
      end
    else
      local line = api.nvim_get_current_line()
      local col = input.byte_to_char(line, api.nvim_win_get_cursor(0)[2])
      if vim.fn.strcharpart(line, col, 1) ~= desc.target then
        return
      end
    end
    verify(desc, stop("verifying"), route, back, retry, continue)
  end
  api.nvim_create_autocmd(
    editable and { "TextChanged", "InsertLeave" } or "CursorMoved",
    { buffer = buf, callback = check }
  )
  local opts = { buffer = buf, nowait = true, silent = true }
  vim.keymap.set("n", "q", back, opts)
  vim.keymap.set("n", "<Leader>r", retry, opts)
  vim.keymap.set("n", "<Leader>?", function()
    if phase == "active" then
      preview = nil
      if note then
        annotate(nil)
      else
        annotate(desc.guidance or desc.goal)
      end
    end
  end, opts)
  if #hints > 0 then
    vim.keymap.set("n", "<Leader>h", function()
      if phase ~= "active" or vim.b[buf].praxis_busy then
        return
      end
      if shown == #hints then
        return annotate(("All %d hints revealed. Total cost +%d."):format(shown, total))
      end
      local pos, level = capture.input_count(), shown + 1
      local op = preview == pos and "hint" or "preview"
      preview = nil
      client.request({ op = op, id = desc.id, attempt = desc.attempt, level = level }, function(h, err)
        if phase ~= "active" then
          return
        end
        if not h or h.count ~= #hints or h.cost ~= hints[level].cost or h.total_cost ~= total + h.cost then
          annotate(err or "Could not confirm hint cost.")
        elseif op == "preview" then
          preview = pos
          annotate(
            ("Hint %d/%d · +%d keys · total +%d. Press %sh again to reveal."):format(
              level,
              #hints,
              h.cost,
              h.total_cost,
              leader
            )
          )
        else
          shown, total = level, h.total_cost
          annotate(h.text .. " (+" .. total .. ")")
        end
        check()
      end)
    end, opts)
  end
  ui.watch(buf, draw)
  draw()
end

function M.open(id, on_back, continue, route)
  local back = on_back or function()
    require("praxis").open()
  end
  local function retry()
    M.open(id, back, continue, route)
  end
  client.load({ op = "begin", id = id }, back, function(desc)
    active(desc, route, back, retry, continue)
  end)
end
return M
