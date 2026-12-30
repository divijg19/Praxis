-- Loaded with -c after normal plugin startup. Any error falls through to cquit.
assert(vim.g.existing_config, "existing init.lua was not loaded")
assert(vim.fn.executable("praxis") == 1, "praxis missing from PATH")
assert(vim.fn.exists(":Praxis") == 2 and vim.fn.maparg("praxis", "c", true) == "")
vim.cmd("runtime plugin/praxis.lua")
for name in pairs(package.loaded) do
  assert(name ~= "praxis" and not name:match("^praxis%."), "eager module: " .. name)
end
assert(vim.fn.isdirectory(vim.fn.stdpath("data") .. "/../praxis") == 0)
local welcomed = false
vim.api.nvim_create_autocmd("BufEnter", {
  callback = function()
    if
      vim.b.praxis_owned
      and vim.tbl_contains(vim.api.nvim_buf_get_lines(0, 0, -1, false), "Welcome to Praxis.")
    then
      welcomed = true
    end
  end,
})
vim.api.nvim_feedkeys(":Praxis\r:Praxis find_hunter\r", "mtx", false)
assert(welcomed, "bare command did not open onboarding")
assert(vim.b.praxis_owned and vim.fn.bufname():find("Find Hunter", 1, true))
print("PASS native package, deferred startup, existing init.lua, PATH and :Praxis")
vim.cmd("qa!")
