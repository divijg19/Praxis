local check, press, screen, D = ...
local fn = vim.fn
vim.o.clipboard = "unnamedplus"
vim.o.laststatus = 0
fn.setreg("a", { "protected" }, "V")
fn.setreg('"', { points_to = "a" })
fn.setreg("/", "original")
fn.histadd("/", "original")
local old = fn.getreginfo("a")
local name = fn.getreginfo('"').points_to
local origin = vim.api.nvim_get_current_buf()
D.open("find_diw_combo")
local buf = vim.api.nvim_get_current_buf()
check("isolated", fn.getreg("a") == "" and vim.o.clipboard == "" and vim.o.laststatus == 2)
local original = screen()
press('"ax')
check("practice register", fn.getreg("a") == "k")
press("/delete<CR>")
check("practice search", fn.getreg("/") == "delete")
press("<Leader>r")
check(
  "fresh attempt",
  buf ~= vim.api.nvim_get_current_buf() and not vim.api.nvim_buf_is_valid(buf) and fn.getreg("a") == ""
)
press("u")
check("no previous undo", screen() == original and fn.undotree().seq_last == 0)
press("q")
check("register restored", vim.deep_equal(fn.getreginfo("a"), old) and fn.getreginfo('"').points_to == name)
check("search restored", fn.getreg("/") == "original" and fn.histget("/", -1) == "original")
check("editor options", vim.o.clipboard == "unnamedplus" and vim.o.laststatus == 0)
press("q")
check("window restored", vim.api.nvim_get_current_buf() == origin)
vim.o.columns = 32
D.open("grid_rush")
local starts = D.status().starts
press("<CR>")
check("resize blocks attempt", screen():find("Resize") and starts == D.status().starts)
vim.o.columns = 200
vim.cmd("doautocmd VimResized")
vim.wait(10)
press("<CR>")
check("natural first column", screen():sub(1, 1) == "." and D.status().starts == starts + 1)
press("j6l")
check("centered result", screen():find("^" .. string.rep(" ", 48) .. "Star reached"))
check("state after solve", fn.getreg("/") == "original" and vim.o.laststatus == 0)
