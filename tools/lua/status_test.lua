local check, _, screen = ...
local util = require("praxis.util")
local system = vim.system
local calls = 0
vim.system = function(args, opts)
  calls = calls + 1
  return system(args, opts)
end
util.invoke("")
check("single status request", calls == 1 and screen():find("Welcome to Praxis", 1, true))
util.start("grid_rush")
calls = 0
util.invoke("")
check("single returning status request", calls == 1 and screen():find("So far:", 1, true))
calls = 0
util.invoke("grid_rush")
check("single challenge request", calls == 1 and screen():find("Move to the star"))
vim.system = system
local data = util.json({ "status", "--json" })
local json = util.json
util.json = function()
  return data
end
data.next = nil
util.invoke("")
check("missing destination is not completion", screen():find("invalid response"))
util.json = json
