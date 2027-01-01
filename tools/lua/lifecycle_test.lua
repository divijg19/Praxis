local check, press, screen, D = ...
local client = require("praxis.client")
local navigation = require("praxis.navigation")
local original = vim.api.nvim_get_current_buf()
local listeners = vim.on_key()
local begin = client.request
for i = 1, 12 do
  D.open()
  press("e")
  if i == 1 then
    client.request = function(req, done)
      if req.op == "begin" then
        return done(nil, "Busy")
      end
      return begin(req, done)
    end
    press("<CR>")
    check("open failure", screen():find("Busy"))
    press("q")
    check("recover to list", screen():find("Explore"))
    client.request = begin
  end
  press("<CR>")
  press("<Leader>r")
  press("q")
  press("q")
  press("h")
  press("q")
  press("q")
  local live = vim.tbl_filter(navigation.is_scratch, vim.api.nvim_list_bufs())
  check(
    "cycle " .. i,
    #live == 0 and vim.on_key() == listeners and vim.api.nvim_get_current_buf() == original
  )
end
