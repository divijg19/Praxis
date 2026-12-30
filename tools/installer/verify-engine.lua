-- A plugin-manager checkout uses the separately provisioned engine without PATH.
assert(vim.fn.exists(":Praxis") == 0, "plugin loaded without explicit registration")
assert(vim.fn.executable("praxis") == 0, "praxis unexpectedly exists on PATH")
assert(vim.fn.isdirectory(vim.env.XDG_DATA_HOME .. "/praxis") == 0, "startup created progress")

vim.opt.runtimepath:prepend(assert(vim.env.PRAXIS_PLUGIN_ROOT))
vim.cmd("runtime plugin/praxis.lua")
assert(vim.fn.exists(":Praxis") == 2, "runtime registration failed")
assert(package.loaded["praxis"] == nil, "plugin eagerly imported the application")
assert(package.loaded["praxis.challenge"] == nil, "plugin eagerly imported challenge modules")

local bin = require("praxis.client").bin()
local expected = assert(vim.env.PRAXIS_EXPECTED_BIN)
assert(vim.fn.executable(bin) == 1, "engine missing: " .. bin)
assert(vim.uv.fs_realpath(bin) == vim.uv.fs_realpath(expected), "wrong engine: " .. bin)
print("PASS plugin-manager checkout resolves the managed engine without PATH")
vim.cmd("qa!")
