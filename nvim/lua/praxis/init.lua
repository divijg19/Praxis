local M = {}

local util = require("praxis.util")

function M.available()
  return vim.fn.executable(util.bin()) == 1
end

-- Visible surfaces may belong to a different window or tab.
local function close_orphans()
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    if util.is_scratch(b) and #vim.fn.win_findbuf(b) == 0 then
      util.close(b)
    end
  end
end

function M.show(opts)
  local cur = vim.api.nvim_get_current_buf()
  if not util.is_scratch(cur) and not util.standalone then
    local origin = { buf = cur, view = vim.fn.winsaveview() }
    -- Hiding a wipe/delete buffer would discard its contents.
    if
      (vim.bo[cur].bufhidden ~= "" and vim.bo[cur].bufhidden ~= "hide")
      or vim.wo.winfixbuf
      or (vim.bo[cur].modified and not vim.o.hidden)
    then
      origin.win = vim.api.nvim_get_current_win()
      vim.cmd("split")
      vim.wo.winfixbuf = false
    end
    vim.w.praxis_origin = origin
  end

  close_orphans()

  if vim.fn.has("nvim-0.13") ~= 1 then
    require("praxis.ui").recovery("Praxis requires Neovim 0.13 or newer.", { util.exit_label() })
    return
  end

  if not M.available() then
    require("praxis.ui").recovery("Praxis isn't installed.", {
      "Install or build Praxis, then run :praxis again.",
      "",
      util.exit_label(),
    })
    return
  end

  local is_challenge = opts and opts.args and opts.args ~= ""

  if is_challenge then
    require("praxis.challenge").open(opts.args)
  else
    local status, problem = util.status()
    if not status then
      require("praxis.ui").recovery("Praxis couldn't read your progress.", { problem, "", util.exit_label() })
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
