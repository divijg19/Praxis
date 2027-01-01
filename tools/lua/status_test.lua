local check, _, screen, D = ...
local client = require("praxis.client")
local system = vim.system
local calls = 0
vim.system = function(args, opts, cb)
  calls = calls + 1
  return system(args, opts, cb)
end
D.open()
check("single status request", calls == 1 and screen():find("Move to the star", 1, true))
D.open("grid_rush")
calls = 0
D.open()
check("single returning status request", calls == 1 and screen():find("So far:", 1, true))
calls = 0
D.open("grid_rush")
check("single challenge request", calls == 1 and vim.wo.winbar:find("Move to the star"))
vim.system = system
local data = D.status()
data.next = nil
vim.system = function(_, _, cb)
  cb({ code = 0, signal = 0, stdout = vim.json.encode(data) })
end
D.open()
check("missing destination is not completion", screen():find("invalid response"))
vim.system = system
