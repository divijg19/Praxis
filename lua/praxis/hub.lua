local M = {}
local ui = require("praxis.ui")
local navigation = require("praxis.navigation")

local function help(target)
  ui.page("Praxis Help", {
    "Practice help               [q] Back",
    "",
    "Solve each Core lesson once to finish onboarding.",
    ("The suggested route moves on after %d verified solves per challenge."):format(target),
    "Explore to choose any lesson, Training exercise or Trial.",
    "",
    "In a challenge",
    "  " .. ui.leader() .. "r  Retry from the start",
    "  " .. ui.leader() .. "h  Preview hint cost, then press again to reveal",
    "  q          Leave the challenge",
    "",
    "On a verified result, Enter continues and r retries.",
    "Hints affect marks only for the current attempt.",
    "",
    "Explore: j/k or arrows select, / searches, gg/G jump to the ends.",
  })
end

function M.open(status)
  local core, next_item, review = status.onboarding, status.next, status.review
  local fresh = status.starts == 0 and status.catalog.completed == 0
  local lines = { fresh and "Welcome to Praxis." or "Praxis", "" }
  if fresh then
    table.insert(lines, "Learn Vim with short editing exercises.")
    table.insert(lines, ("Core Tutorial: %d lessons"):format(core.total))
  else
    table.insert(
      lines,
      core.complete and "Core Tutorial complete."
        or ("Core Tutorial: %d/%d"):format(core.completed, core.total)
    )
    local count = status.catalog.completed
    table.insert(
      lines,
      ("So far: %d %s completed."):format(count, count == 1 and "challenge" or "challenges")
    )
  end
  table.insert(lines, "")
  if next_item then
    local layer = next_item.tier == "optional" and "Additional Lesson" or next_item.layer
    table.insert(lines, (fresh and "First: " or "Next: ") .. next_item.name)
    table.insert(lines, layer .. " / " .. next_item.stage)
    if not fresh then
      table.insert(
        lines,
        ("Verified solves: %d/%d to advance"):format(next_item.completions, status.practice_target)
      )
    end
    table.insert(lines, fresh and "[Enter] Start Onboarding." or "[Enter] Continue")
  else
    table.insert(lines, "Curriculum complete.")
  end
  if review then
    table.insert(lines, "[r] Review: " .. review.name)
  end
  table.insert(lines, "[e] Explore [m] Mix [h] Help " .. navigation.exit_label())
  if status.catalog.completed >= 5 then
    local m = status.mastery
    table.insert(lines, "")
    table.insert(lines, ("Unseen: %d   Learning: %d"):format(m.Unseen, m.Learning))
    table.insert(lines, ("Practiced: %d   Experienced: %d"):format(m.Practiced, m.Experienced))
  end
  local opts = ui.page("Praxis", lines, navigation.return_to_previous)
  local function map(key, fn)
    vim.keymap.set("n", key, fn, opts)
  end
  if next_item then
    local function continue()
      require("praxis").open(next_item.id)
    end
    map("<CR>", continue)
    if fresh then
      map("s", continue)
    end
  end
  if review then
    map("r", function()
      require("praxis").open(review.id)
    end)
  end
  map("e", function()
    require("praxis.catalog").open()
  end)
  map("m", function()
    require("praxis.round").prompt(status.catalog.total)
  end)
  map("h", function()
    help(status.practice_target)
  end)
end

return M
