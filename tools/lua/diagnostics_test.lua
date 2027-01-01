local check, press, screen, D = ...
local binary = vim.env.PRAXIS_BIN
vim.env.PRAXIS_BIN = "/nonexistent/praxis"
local _, missing = D.request({ op = "home" })
check("spawn failure", missing:find("PATH"))
vim.env.PRAXIS_BIN = binary
local _, usage = D.request({ op = "bad" })
check("usage guidance", usage:find("Update"))
D.open("grid_rush")
assert(D.request({ op = "begin", id = "grid_rush" }))
press("j6l")
check("superseded solve", screen():find("replaced or reset") and not screen():find("Continue"))
local path = vim.env.PATH
vim.env.PATH = "/nonexistent"
press("r")
press("j6l")
check("missing verifier", screen():find("needs nvim on PATH"))
vim.env.PATH = path
local system = vim.system
local function result(code, out, err)
  vim.system = function(_, _, cb)
    cb({ code = code, signal = 0, stdout = out, stderr = err })
  end
end
result(0, vim.json.encode(D.status()), "warning")
check("stderr separated", D.request({ op = "home" }))
for _, s in ipairs({ "{}", "not json", '{"protocol":1}' }) do
  result(0, s, "")
  for _, op in ipairs({ "home", "begin", "mix", "explore", "hint" }) do
    local v, e = D.request({ op = op })
    check("malformed " .. op, not v and e:find("invalid response"))
  end
end
for code, expected in pairs({ locked = "busy", permission = "permissions" }) do
  result(1, "", vim.json.encode({ code = code, message = "details" }))
  local v, e = D.request({ op = "home" })
  check(code, not v and e:find(expected))
end
result(1, "", "untrusted\nprivate")
local _, err = D.request({ op = "home" })
check("unstructured error", not err:find("private"))
vim.system = system
local finish
vim.system = function(_, _, cb)
  finish = cb
end
require("praxis").open("grid_rush")
check("pending page", vim.b.praxis_busy)
vim.system = system
press("q")
local home = screen()
finish({ code = 0, signal = 0, stdout = "broken" })
vim.wait(10)
check("stale callback ignored", home == screen() and screen():find("So far"))
