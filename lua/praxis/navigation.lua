local M = {}

function M.is_scratch(buf)
  return vim.api.nvim_buf_is_valid(buf)
    and vim.b[buf].praxis_owned == true
    and vim.api.nvim_get_option_value("buftype", { buf = buf }) == "nofile"
end

function M.close(buf)
  if M.is_scratch(buf) then
    pcall(vim.api.nvim_buf_delete, buf, { force = true })
  end
end

function M.exit_label()
  return M.standalone and "[q] Quit." or "[q] Back."
end

function M.return_to_previous()
  if M.standalone then
    vim.cmd("quitall")
    return
  end
  local owned = vim.api.nvim_get_current_buf()
  local origin = vim.w.praxis_origin
  vim.w.praxis_origin = nil
  if
    origin
    and origin.win
    and vim.api.nvim_win_is_valid(origin.win)
    and origin.win ~= vim.api.nvim_get_current_win()
  then
    vim.api.nvim_win_close(0, false)
    vim.api.nvim_set_current_win(origin.win)
  elseif origin and vim.api.nvim_buf_is_valid(origin.buf) then
    vim.api.nvim_set_current_buf(origin.buf)
    vim.fn.winrestview(origin.view)
  else
    vim.cmd("enew")
  end
  if #vim.fn.win_findbuf(owned) == 0 then
    M.close(owned)
  end
end

return M
