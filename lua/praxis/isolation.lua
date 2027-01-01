-- Scope mutable editor state to one focused attempt.
local M = {}
local fn = vim.fn

local function searches()
  local list = {}
  for i = math.max(1, fn.histnr("/") - vim.o.history + 1), fn.histnr("/") do
    local term = fn.histget("/", i)
    if term ~= "" then
      table.insert(list, term)
    end
  end
  return list
end

function M.protect(buf)
  local win = vim.api.nvim_get_current_win()
  local clipboard, laststatus = vim.o.clipboard, vim.o.laststatus
  local bar, status = vim.wo[win][0].winbar, vim.wo[win][0].statusline
  vim.o.clipboard = ""
  local regs, unnamed = {}, fn.getreginfo('"').points_to or "0"
  local history, pattern, hl = searches(), fn.getreg("/"), vim.v.hlsearch
  for name in ("0123456789-abcdefghijklmnopqrstuvwxyz"):gmatch(".") do
    regs[name] = fn.getreginfo(name)
    fn.setreg(name, {})
  end
  fn.setreg("/", "")
  if laststatus < 2 then
    vim.o.laststatus = 2
  end
  -- Keep explicit clipboard operations local too.
  for _, reg in ipairs({ "+", "*" }) do
    vim.keymap.set({ "n", "x" }, '"' .. reg, '"z', { buffer = buf })
    vim.keymap.set({ "i", "c" }, "<C-r>" .. reg, "<C-r>z", { buffer = buf })
  end
  local restored = false
  return function()
    if restored then
      return
    end
    restored = true
    if vim.api.nvim_win_is_valid(win) and vim.api.nvim_win_get_buf(win) == buf then
      vim.wo[win][0].winbar = bar
      vim.wo[win][0].statusline = status
    end
    if laststatus < 2 and vim.o.laststatus == 2 then
      vim.o.laststatus = laststatus
    end
    for name, reg in pairs(regs) do
      fn.setreg(name, next(reg) and reg or {})
    end
    fn.setreg('"', { points_to = unnamed })
    if not vim.deep_equal(history, searches()) then
      fn.histdel("/")
      for _, term in ipairs(history) do
        fn.histadd("/", term)
      end
    end
    fn.setreg("/", pattern)
    vim.v.hlsearch = hl
    if vim.o.clipboard == "" then
      vim.o.clipboard = clipboard
    end
  end
end
return M
