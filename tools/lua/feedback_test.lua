local check, press, screen, D = ...
D.open("grid_rush")
for i = 1, 4 do
  if i > 1 then
    press("r")
  end
  press("j6l")
  check(
    "Core before practice",
    screen():find("Core · 1 of 11") and not screen():find("/3") and not screen():find("Marks:")
  )
  press("d")
  check(
    "target " .. i,
    screen():find("Practice · " .. math.min(i, 3) .. "/3") and screen():find(i .. " lifetime solve")
  )
  press("q")
end
