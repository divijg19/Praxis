local M = {}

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
  local buf = M.create_buffer(name)
  vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
  vim.api.nvim_set_option_value("modifiable", modifiable, { buf = buf })
  vim.api.nvim_set_current_buf(buf)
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
