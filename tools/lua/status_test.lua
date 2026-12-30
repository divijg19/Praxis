local check, _, screen = ...
local client = require("praxis.client")
local system = vim.system
local calls = 0
vim.system = function(args, opts)
  calls = calls + 1
  return system(args, opts)
end
require("praxis").open()
check("single status request", calls == 1 and screen():find("Welcome to Praxis", 1, true))
client.start("grid_rush")
calls = 0
require("praxis").open()
check("single returning status request", calls == 1 and screen():find("So far:", 1, true))
calls = 0
require("praxis").open("grid_rush")
check("single challenge request", calls == 1 and screen():find("Move to the star"))
vim.system = system
local data = client.json({ "status", "--json" })
local json = client.json
client.json = function()
  return data
end
data.next = nil
require("praxis").open()
check("missing destination is not completion", screen():find("invalid response"))
client.json = json
