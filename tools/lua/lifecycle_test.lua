local check, press, screen = ...
local util = require("praxis.util")
local original = vim.api.nvim_get_current_buf()
local listeners = vim.on_key()
local begin = util.begin
for i = 1, 12 do
  util.invoke("")
  press("e")
  if i == 1 then
    util.begin = function()
      return nil, "Busy"
    end
    press("<CR>")
    check("open failure", screen():find("Busy"))
    press("q")
    check("recover to list", screen():find("Praxis Catalog"))
    util.begin = begin
  end
  press("<CR>")
  press("<Leader>r")
  press("q")
  press("q")
  press("h")
  press("q")
  press("q")
  local live = vim.tbl_filter(util.is_scratch, vim.api.nvim_list_bufs())
  check(
    "cycle " .. i,
    #live == 0 and vim.on_key() == listeners and vim.api.nvim_get_current_buf() == original
  )
end
