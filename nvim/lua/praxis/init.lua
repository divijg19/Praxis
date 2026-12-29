local M = {}

local util = require("praxis.util")

function M.available()
  return vim.fn.executable(util.bin()) == 1
end

-- Close every open Praxis buffer before re-entering, so a fresh screen always
-- starts from a clean slate. Running :praxis is an explicit return to the entry
-- point; any in-progress challenge is intentionally abandoned at that point.
local function close_orphans()
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    util.close(b)
  end
end

function M.show(opts)
  local cur = vim.api.nvim_get_current_buf()
  if not util.is_scratch(cur) then
    vim.g.praxis_return_buf = cur
  end

  close_orphans()

  if not M.available() then
    require("praxis.ui").recovery("Praxis isn't installed.", {
      "Install or build Praxis, then run :praxis again.",
      "",
      "[Enter] or [q] Back.",
    })
    return
  end

  local is_challenge = opts and opts.args and opts.args ~= ""

  if is_challenge then
    require("praxis.challenge").open(opts.args)
  else
    local status, problem = util.status()
    if not status then
      require("praxis.ui").recovery(
        "Praxis couldn't read your progress.",
        { problem, "", "[Enter] or [q] Back." }
      )
    elseif status.starts == 0 and status.catalog.completed == 0 then
      require("praxis.onboarding").open(status)
    else
      require("praxis.hub").open(status)
    end
  end
end

vim.api.nvim_create_user_command(util.command(), M.show, { nargs = "?" })

-- Vim forbids lowercase user commands, so `:praxis` is accepted through a
-- command-line alias. The canonical invocation stays lowercase in the shell and
-- in documentation; the alias maps it to the required uppercase command name.
vim.cmd([[
  cnoreabbrev <expr> praxis getcmdtype() ==# ':' && getcmdline() ==# 'praxis' ? 'Praxis' : 'praxis'
]])

return M
