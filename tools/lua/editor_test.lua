local check, press, _, D = ...
local client = require("praxis.client")
local navigation = require("praxis.navigation")
local input = require("praxis.input")
local ui = require("praxis.ui")
local original = vim.api.nvim_get_current_buf()
vim.api.nvim_buf_set_name(original, "Praxis")
vim.api.nvim_buf_set_lines(original, 0, -1, false, { "abc" })
local capture = require("praxis.input").start(original)
press("x.")
local log = capture.stop()
check("internal expansions excluded", vim.deep_equal(log.keys, { "x", "." }) and not log.tainted)
check("repeat executed", vim.api.nvim_get_current_line() == "c")
local buf = ui.show("Praxis", { "α🙂b" }, false)
check("unique name", vim.api.nvim_buf_get_name(buf):match("Praxis 2$"))
check("ownership", navigation.is_scratch(buf) and not vim.bo[buf].modifiable)
check("byte column", input.byte_to_char("α🙂b", 6) == 2)
check("exact content", input.check_buffer(buf, { "α🙂b" }) and not input.check_buffer(buf, { "α🙂b " }))
navigation.close(original)
check("preserve namesake", vim.api.nvim_buf_is_valid(original) and vim.bo[original].modified)
check(
  "injected executable",
  client.bin() == vim.env.PRAXIS_BIN and D.request({ op = "begin", id = "grid_rush" }).id == "grid_rush"
)
check("unknown challenge", D.request({ op = "begin", id = "absent" }) == nil)
vim.env.PRAXIS_BIN = nil
check("path lookup", client.bin() == "praxis")
