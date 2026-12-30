-- Registration is the entire startup cost. Import the application on demand.
if vim.g.loaded_praxis then
  return
end
if vim.fn.exists(":Praxis") == 2 then
  vim.notify("Praxis: :Praxis already exists. Check for duplicate installations.", vim.log.levels.WARN)
  return
end
vim.api.nvim_create_user_command("Praxis", function(opts)
  require("praxis").open(opts.args ~= "" and opts.args or nil)
end, { nargs = "?", desc = "Open Praxis or practice a challenge by ID" })
vim.g.loaded_praxis = true
