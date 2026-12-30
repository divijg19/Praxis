-- Each file runs in its own editor. A failed assertion exits nonzero with its traceback.
local test = assert(arg[1])
vim.opt.runtimepath:prepend(vim.fn.getcwd())
vim.cmd("runtime plugin/praxis.lua")
local navigation = require("praxis.navigation")
-- Message rendering is covered by the integration harness; keep test output readable.
vim.api.nvim_echo = function() end
local listeners = vim.on_key()
local checks = 0
local function check(name, condition)
  assert(condition, name)
  checks = checks + 1
end
local function press(keys)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(keys, true, true, true), "mxt", false)
end
local function screen()
  return table.concat(vim.api.nvim_buf_get_lines(0, 0, -1, false), "\n")
end
assert(loadfile(test))(check, press, screen)
assert(checks > 0, "empty test file")
for _, buf in ipairs(vim.api.nvim_list_bufs()) do
  navigation.close(buf)
end
assert(vim.on_key() == listeners, "leaked key listener")
assert(#vim.api.nvim_list_wins() == 1 and #vim.api.nvim_list_tabpages() == 1, "leaked windows")
print(("PASS %s (%d checks)"):format(vim.fn.fnamemodify(test, ":t"), checks))
