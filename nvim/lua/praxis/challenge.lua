local M = {}

local util = require("praxis.util")
local keylog = require("praxis.keylog")

function M.open(id, on_back, on_continue)
  local ui = require("praxis.ui")
  local desc, problem = util.describe(id)
  if not desc then
    ui.recovery(problem or "Could not load the challenge.", {
      "",
      util.exit_label(),
    })
    return
  end

  local editable = desc.verify == "buffer" or desc.verify == "composite"
  local buf = ui.show("Praxis: " .. desc.name, desc.content, editable)
  local start_row = desc.start_row and desc.start_row > 0 and desc.start_row or 3
  local start_col = desc.start_col or 0
  local first_line = desc.content[start_row] or ""
  start_col = math.max(0, math.min(start_col, #first_line))
  vim.api.nvim_win_set_cursor(0, { math.min(start_row, #desc.content), start_col })

  local attempt, start_error = util.start(id)
  if not attempt then
    ui.recovery("Praxis couldn't record this start.", {
      start_error or "",
      "",
      util.exit_label(),
    })
    return
  end

  local state = {
    phase = "active",
    challenge_lines = desc.content,
    target = desc.target,
    verify = desc.verify,
    result_lines = desc.result,
    challenge_id = id,
    layer = desc.layer,
    start_row = start_row,
    start_col = start_col,
    par = desc.par,
    hint_count = #(desc.hints or {}),
    hint_shown = 0,
    hint_total = 0,
    editable = editable,
    capture = keylog.start(buf),
  }

  local reset_challenge
  local leader = ui.leader()
  local retry_label = "[" .. leader .. "r] Retry   [q] Back."

  local function active_prompt()
    if vim.o.columns < 65 then
      local hint = state.hint_count > 0 and " " .. leader .. "h Hint" or ""
      vim.api.nvim_echo({ { leader .. "r Retry" .. hint .. " q Back" } }, false, {})
      return
    end
    local hint = state.hint_count > 0 and "   [" .. leader .. "h] Hint" or ""
    vim.api.nvim_echo({ { "[" .. leader .. "r] Retry" .. hint .. "   [q] Back.", "MsgArea" } }, false, {})
  end

  local function note(text)
    state.note = text
    ui.note(buf, text)
  end

  vim.api.nvim_create_autocmd({ "VimResized", "WinResized" }, {
    buffer = buf,
    callback = function()
      if state.note and vim.api.nvim_get_current_buf() == buf then
        note(state.note)
      end
    end,
  })

  local function show_card(lines)
    note(nil)
    vim.api.nvim_set_option_value("modifiable", true, { buf = buf })
    vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
    ui.decorate(buf, lines)
    vim.api.nvim_set_option_value("modifiable", false, { buf = buf })
  end

  local function integer(n, minimum)
    return type(n) == "number" and n >= minimum and n % 1 == 0
  end

  local function render_result(verdict, diagnostic)
    state.phase = "failed"
    if type(verdict) == "table" and verdict.verified == false then
      local reason = type(verdict.reason) == "string" and verdict.reason:gsub("[\r\n]", " ") or ""
      if reason == "invalid key in log" or reason == "empty key log" then
        reason = "Retry with typed Vim keys. Avoid mappings, paste and Ex commands."
      end
      show_card({
        "Run could not be verified.",
        reason,
        "No completion was recorded.",
        "",
        retry_label,
      })
      return
    end
    if
      type(verdict) ~= "table"
      or verdict.verified ~= true
      or not integer(verdict.keys, 1)
      or not integer(verdict.par, 1)
      or not integer(verdict.marks, 1)
      or verdict.marks > 3
      or not integer(verdict.hint_cost, 0)
      or not integer(verdict.completions, 1)
      or not integer(verdict.remaining, 0)
    then
      show_card({
        "Could not confirm the result.",
        diagnostic or "",
        "Check your progress before retrying.",
        "",
        retry_label,
      })
      return
    end

    state.phase = "verified"
    local display = { "Run verified.", desc.name, "" }
    if state.layer ~= "Tutorial" then
      table.insert(display, "Keys: " .. verdict.keys .. "   (clean replay)")
      table.insert(display, "Par: " .. verdict.par .. " canonical keys")
      table.insert(display, "Marks: " .. string.rep("*", verdict.marks) .. string.rep("-", 3 - verdict.marks))
      if verdict.hint_cost > 0 then
        table.insert(display, "Hints: +" .. verdict.hint_cost .. " key-equivalents")
      end
      table.insert(display, "")
    end
    table.insert(
      display,
      verdict.completions == 1 and "Completed once." or "Completed " .. verdict.completions .. " times."
    )
    local remaining = verdict.remaining
    table.insert(
      display,
      remaining == 0 and "Practice target reached."
        or (
          remaining == 1 and "1 more solve for this target." or remaining .. " more solves for this target."
        )
    )
    table.insert(display, "[r] Retry   [Enter] Continue   [q] Back")
    show_card(display)
    vim.keymap.set("n", "r", function()
      reset_challenge()
    end, { buffer = buf, nowait = true, silent = true })
  end

  local function complete_challenge()
    state.phase = "verifying"
    state.preview_at = nil
    vim.api.nvim_echo({ { "Verifying run..." } }, false, {})
    local captured = state.capture.stop()
    local payload = {
      keys = captured.keys,
      tainted = captured.tainted,
    }
    local ok, verdict, diagnostic = pcall(function()
      local raw, err = util.send({ "complete", id, "--attempt=" .. attempt }, payload)
      if not raw then
        return nil, err
      end
      return vim.fn.json_decode(raw)
    end)
    render_result(ok and verdict or nil, diagnostic)
  end

  reset_challenge = function()
    if state.phase == "verifying" then
      return
    end
    state.capture.stop()
    pcall(vim.keymap.del, "n", "r", { buffer = buf })
    state.phase = "retry_failed"
    note(nil)
    state.hint_shown = 0
    state.hint_total = 0
    state.preview_at = nil
    vim.api.nvim_set_option_value("modifiable", true, { buf = buf })
    vim.api.nvim_buf_set_lines(buf, 0, -1, false, state.challenge_lines)
    ui.decorate(buf, state.challenge_lines, true)
    if not state.editable then
      vim.api.nvim_set_option_value("modifiable", false, { buf = buf })
    end
    local retry_line = state.challenge_lines[state.start_row] or ""
    local retry_col = math.max(0, math.min(state.start_col, #retry_line))
    vim.api.nvim_win_set_cursor(0, { math.min(state.start_row, #state.challenge_lines), retry_col })
    local ok, started, diagnostic = pcall(util.start, state.challenge_id)
    if not ok or not started then
      show_card({ "Couldn't record this retry.", diagnostic or "", retry_label })
      return
    end
    attempt = started
    state.capture = keylog.start(buf)
    state.phase = "active"
    active_prompt()
  end

  local function show_hint()
    if state.phase ~= "active" or state.hint_count == 0 then
      return
    end
    local next_rung = state.hint_shown + 1
    if next_rung > state.hint_count then
      note(("All %d hints revealed. Total cost: +%d."):format(state.hint_count, state.hint_total))
      return
    end

    -- Hint controls are excluded from capture. Any intervening input cancels confirmation.
    local position = state.capture.input_count()
    local preview = state.preview_at ~= position
    state.preview_at = nil
    local ok, hint, diagnostic = pcall(util.hint, state.challenge_id, next_rung, preview, attempt)
    local valid = ok
      and type(hint) == "table"
      and hint.level == next_rung
      and hint.count == state.hint_count
      and integer(hint.cost, 1)
      and hint.cost == desc.hints[next_rung].cost
      and hint.total_cost == state.hint_total + hint.cost
    local label = next_rung .. "/" .. state.hint_count
    if preview then
      if not valid or hint.text ~= nil then
        note("Could not preview the hint. " .. (diagnostic or "Try again."))
        return
      end
      local message = label
        .. " +"
        .. hint.cost
        .. " (total +"
        .. hint.total_cost
        .. ") "
        .. leader
        .. "h: reveal"
      if vim.o.columns < 50 then
        message = label .. " +" .. hint.cost .. " total +" .. hint.total_cost .. " " .. leader .. "h reveal"
      end
      note(nil)
      vim.api.nvim_echo({ { message } }, false, {})
      state.preview_at = position
      return
    end
    if not valid or type(hint.text) ~= "string" or not hint.text:find("%S") then
      note(
        "Could not confirm the reveal. "
          .. (diagnostic or "Cost may be saved. " .. leader .. "h: preview again.")
      )
      return
    end
    state.hint_shown = next_rung
    state.hint_total = hint.total_cost
    note("Hint " .. label .. " (total +" .. hint.total_cost .. "): " .. hint.text)
  end

  -- Leaving the challenge breaks the replay history. Discard the attempt
  -- immediately; never resume capture just because the buffer is visible.
  vim.api.nvim_create_autocmd({ "BufLeave", "WinLeave", "BufUnload", "BufWipeout", "BufDelete" }, {
    buffer = buf,
    callback = function()
      if state.phase ~= "active" then
        return
      end
      state.capture.stop()
      state.preview_at = nil
      state.phase = "interrupted"
    end,
  })

  vim.api.nvim_create_autocmd({ "BufEnter", "WinEnter" }, {
    buffer = buf,
    callback = function()
      if state.phase ~= "interrupted" then
        return
      end
      show_card({
        "Practice interrupted. No completion was recorded.",
        "",
        retry_label,
      })
    end,
  })

  vim.api.nvim_create_autocmd("CursorMoved", {
    buffer = buf,
    callback = function()
      if state.phase ~= "active" then
        return
      end
      if state.verify ~= "cursor" then
        return
      end
      local row, col0 = unpack(vim.api.nvim_win_get_cursor(0))
      if #state.challenge_lines > 1 and row == 1 then
        return
      end
      local line = vim.api.nvim_buf_get_lines(buf, row - 1, row, false)[1]
      if line then
        local charcol = util.byte_to_char(line, col0)
        if vim.fn.strcharpart(line, charcol, 1) == state.target then
          complete_challenge()
        end
      end
    end,
  })

  vim.api.nvim_create_autocmd({ "TextChanged", "InsertLeave" }, {
    buffer = buf,
    callback = function()
      if state.phase ~= "active" or vim.fn.mode(1) ~= "n" then
        return
      end
      if
        (state.verify == "buffer" or state.verify == "composite")
        and util.check_buffer(buf, state.result_lines)
      then
        complete_challenge()
      end
    end,
  })

  vim.keymap.set("n", "<leader>r", function()
    reset_challenge()
  end, { buffer = buf, nowait = true, silent = true })

  if state.hint_count > 0 then
    vim.keymap.set("n", "<leader>h", show_hint, { buffer = buf, nowait = true, silent = true })
  end

  vim.keymap.set("n", "<CR>", function()
    if state.phase == "verified" then
      if on_continue then
        on_continue()
        return
      end
      local next_lines, errors = util.systemlist({ "next" })
      if not next_lines then
        note(errors[1])
        return
      end
      util.continue(next_lines and next_lines[1])
    end
  end, { buffer = buf, nowait = true, silent = true })

  vim.keymap.set("n", "q", function()
    if state.phase ~= "verifying" then
      if on_back then
        on_back()
      else
        util.continue("")
      end
    end
  end, { buffer = buf, nowait = true, silent = true })

  active_prompt()
end

return M
