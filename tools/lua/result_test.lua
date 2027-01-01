local check, press, screen, D = ...
local function solve(keys)
  press(keys)
  check("verified " .. keys, screen():find("%[d%] Details"))
end
D.open()
press("<CR>")
solve("jllllll")
check(
  "observed movements",
  screen():find("^Star reached\n")
    and screen():find("j · l ×6")
    and screen():find("7 keystrokes")
    and screen():find("Breakdown")
)
local summary = screen()
local status = D.status()
press("d")
check("in order", screen():find("Move down.*Move right.*Totals by key") and screen():find("l%s+×6"))
press("Gq")
check("restore result", screen() == summary and vim.fn.line(".") == 1 and vim.deep_equal(status, D.status()))
for _, keys in ipairs({ "fz", "5w", "5j", "/z<CR>", "3lx", "lre", "6ldw", "ciwbar<Esc>", "5ldiw", "yyp" }) do
  press("<CR>")
  solve(keys)
  if keys == "ciwbar<Esc>" then
    check("private insert", screen():find("ciw · 3 typed characters · Esc") and not screen():find("bar"))
    press("d")
    check(
      "key totals",
      screen():find("c%s+×1.*i%s+×1.*w%s+×1.*Typed text%s+×3") and not screen():find("bar")
    )
    press("q")
  end
end
check(
  "core complete",
  screen():find("Core complete · 11 of 11")
    and screen():find("[Enter] Practice Reach the Star · 1/3", 1, true)
)
press("<CR>")
solve(string.rep("lh", 35) .. "j6l")
vim.o.columns = 40
vim.o.lines = 12
vim.cmd("doautocmd VimResized")
vim.wait(5)
check(
  "short preview",
  vim.fn.line("$") <= vim.api.nvim_win_get_height(0) and screen():find("…") and screen():find("2/3")
)
press("dG")
check("scroll details", vim.fn.line(".") > 70 and screen():find("6l") and screen():find("Practice idea"))
press("q")
press("r")
solve("v<Esc>j6l")
check("visual switch", screen():find("v") and screen():find("6l") and not screen():find("hjkl"))
D.open("slash_hunter")
solve("/secret<Esc>/z<CR>")
press("d")
check("search privacy", screen():find("Search input") and not screen():find("secret"))
D.open("trial_setup_order")
solve("jjddkP")
check("trial alternate", screen():find("Setup moved") and not screen():find("Marks:"))
press("d")
check(
  "alternate technique",
  screen():find("dd.*k.*P") and screen():find("Marks:") and screen():find("Practice idea")
)
press("q")
press("r")
check("restore operators", vim.fn.maparg("d", "n") == "" and vim.fn.maparg("r", "n") == "")
press("q")
