if vim.fn.has("nvim-0.13") ~= 1 then
  io.stderr:write("Praxis requires Neovim 0.13 or newer.\n")
  vim.cmd("cquit 1")
end
vim.opt.runtimepath:prepend(vim.env.PRAXIS_RUNTIME)
vim.g.praxis_standalone = true
vim.o.title = false
vim.o.laststatus = 0
vim.o.ruler = false
vim.o.showcmd = false
local ok, err = pcall(function()
  require("praxis").show({ args = vim.env.PRAXIS_CHALLENGE })
end)
if not ok then
  io.stderr:write("Could not open Praxis: " .. tostring(err) .. "\n")
  vim.cmd("cquit 1")
end
