local check, press = ...
local util = require("praxis.util")
local ui = require("praxis.ui")
local original = vim.api.nvim_get_current_buf()
vim.api.nvim_buf_set_name(original, "Praxis")
vim.api.nvim_buf_set_lines(original, 0, -1, false, { "abc" })
local capture = require("praxis.keylog").start(original)
press("x.")
local log = capture.stop()
check("internal expansions excluded", vim.deep_equal(log.keys, { "x", "." }) and not log.tainted)
check("repeat executed", vim.api.nvim_get_current_line() == "c")
local buf = ui.show("Praxis", { "α🙂b" }, false)
check("unique name", vim.api.nvim_buf_get_name(buf):match("Praxis 2$"))
check("ownership", util.is_scratch(buf) and not vim.bo[buf].modifiable)
check("byte column", util.byte_to_char("α🙂b", 6) == 2)
check("exact content", util.check_buffer(buf, { "α🙂b" }) and not util.check_buffer(buf, { "α🙂b " }))
util.close(original)
check("preserve namesake", vim.api.nvim_buf_is_valid(original) and vim.bo[original].modified)
check(
  "injected executable",
  util.bin() == vim.env.PRAXIS_BIN and util.describe("grid_rush").id == "grid_rush"
)
check("unknown challenge", util.describe("absent") == nil)
vim.env.PRAXIS_BIN = nil
check("path lookup", util.bin() == "praxis")
