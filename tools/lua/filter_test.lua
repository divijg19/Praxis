local check, press, screen = ...
local client = require("praxis.client")
require("praxis").open()
press("e")
local function filter(query)
  vim.ui.input = function(_, cb)
    cb(query)
  end
  press("f")
end
local json = client.json
client.json = function()
  error("filter must use current snapshot")
end
filter("core movement todo grid_rush")
check("intersection", screen():find("Catalog  1/") and screen():find("Grid Rush"))
filter("=.")
check("literal concept", screen():find("Catalog  1/"))
filter("no-such-lesson")
check("empty", screen():find("No matches"))
press("c")
check("clear", screen():find("Grid Rush") and not screen():find("Filter:"))
filter("grid_rush")
client.json = json
press("<CR>")
press("j6l")
vim.cmd("doautocmd CursorMoved")
press("q")
check("filtered return", screen():find("Filter: grid_rush") and screen():find("%[x%] Grid Rush"))
filter("done")
check("completion filter", screen():find("Catalog  1/"))
filter("todo grid_rush")
check("exclude completed", screen():find("No matches"))
