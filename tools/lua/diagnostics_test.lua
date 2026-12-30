local check, press, screen = ...
local client = require("praxis.client")
local binary = vim.env.PRAXIS_BIN
vim.env.PRAXIS_BIN = "/nonexistent/praxis"
local _, missing = client.describe("grid_rush")
check("spawn failure", missing:find("PATH"))
vim.env.PRAXIS_BIN = binary
local _, usage = client.json({ "next", "unexpected" })
check("usage guidance", usage:find("Update"))
local _, malformed = client.json({ "help" })
check("non-json success", malformed:find("invalid response"))
require("praxis").open("grid_rush")
assert(client.start("grid_rush"))
press("jllllll")
vim.cmd("doautocmd CursorMoved")
check("superseded completion", screen():find("replaced or reset") and not screen():find("Continue"))
local path = vim.env.PATH
vim.env.PATH = "/nonexistent"
press("<Leader>r")
press("jllllll")
vim.cmd("doautocmd CursorMoved")
check("missing verifier", screen():find("needs nvim on PATH"))
vim.env.PATH = path
local system = vim.system
local function result(code, stdout, stderr)
  vim.system = function()
    return {
      wait = function()
        return { code = code, signal = 0, stdout = stdout, stderr = stderr }
      end,
    }
  end
end
result(0, '{"valid":true}', "unexpected warning")
check("stderr separated", client.json({ "test" }).valid)
for _, response in ipairs({ '{"protocol":2}', "{}" }) do
  result(0, response, "")
  for _, request in ipairs({ { "status", "--json" }, { "describe", "grid_rush" } }) do
    local data, problem = client.json(request)
    check("reject incompatible " .. request[1], not data and problem:find("Incompatible"))
  end
end
for code, expected in pairs({ locked = "busy", permission = "permissions" }) do
  result(1, "invalid", vim.json.encode({ code = code, message = "details" }))
  local data, problem = client.json({ "test" })
  check(code, not data and problem:find(expected))
end
result(1, "", "line one\nline two")
local _, problem = client.start("grid_rush")
check("legacy stderr", problem == "line one line two")
vim.system = system
