local check, press, screen = ...
require("praxis.util").invoke("grid_rush")
for i, expected in ipairs({
  "2 more solves",
  "1 more solve",
  "Practice target reached",
  "Practice target reached",
}) do
  if i > 1 then
    press("r")
  end
  press("j6l")
  vim.cmd("doautocmd CursorMoved")
  check(
    "target " .. i,
    screen():find(expected) and screen():find("Grid Rush") and not screen():find("Marks:")
  )
end
