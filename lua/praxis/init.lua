local M = {}

local client = require("praxis.client")
local navigation = require("praxis.navigation")

function M.available()
  return vim.fn.executable(client.bin()) == 1
end

-- Visible surfaces may belong to a different window or tab.
local function close_orphans()
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    if navigation.is_scratch(b) and #vim.fn.win_findbuf(b) == 0 then
      navigation.close(b)
    end
  end
end

---@param id? string
function M.open(id)
  local cur = vim.api.nvim_get_current_buf()
  if not navigation.is_scratch(cur) and not navigation.standalone then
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
    require("praxis.ui").recovery("Praxis requires Neovim 0.13 or newer.", { navigation.exit_label() })
    return
  end

  if not M.available() then
    require("praxis.ui").recovery("Praxis isn't installed.", {
      "Install or build Praxis, then run :Praxis again.",
      "",
      navigation.exit_label(),
    })
    return
  end

  if id and id ~= "" then
    require("praxis.challenge").open(id)
  else
    local status, problem = client.status()
    if not status then
      require("praxis.ui").recovery(
        "Praxis couldn't read your progress.",
        { problem, "", navigation.exit_label() }
      )
    else
      require("praxis.hub").open(status)
    end
  end
end

return M
