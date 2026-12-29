local M = {}
local util = require("praxis.util")

function M.open(status)
  local core, next_item, review = status.onboarding, status.next, status.review
  local display = {
    "── Praxis ──────────────────────────────────────",
    "  Welcome back. Pick up where you left off, or explore.",
    "",
    core.complete and "  Tutorial Complete. You are independent. Practice is ongoing."
      or ("  Tutorial: %d/%d core. Finish Core to complete onboarding."):format(core.completed, core.total),
    "",
  }
  if core.complete and next_item and next_item.layer == "Training" then
    table.insert(display, "  Onboarding complete. Training composes what you learned into deliberate edits.")
  end
  table.insert(
    display,
    "  Current: " .. (next_item and next_item.layer .. " / " .. next_item.stage or "Complete")
  )
  table.insert(display, "  So far: " .. status.catalog.completed .. " challenges completed.")
  table.insert(display, "")
  table.insert(display, "  Direction:")
  if next_item then
    table.insert(display, "    Next: " .. next_item.name .. " / " .. next_item.stage)
  else
    table.insert(display, "  Curriculum complete.")
  end
  if review then
    table.insert(display, "    Review: " .. review.name .. " / " .. review.stage)
  end
  table.insert(display, "")
  if next_item then
    table.insert(display, review and "  [Enter] Continue, or [r] Review." or "  [Enter] Continue.")
  elseif review then
    table.insert(display, "  [r] Review.")
  end
  table.insert(display, "  " .. util.exit_label())
  if status.catalog.completed >= 5 then
    local parts = {}
    for _, tier in ipairs({ "Unseen", "Learning", "Practiced", "Experienced" }) do
      table.insert(parts, tier .. ": " .. status.mastery[tier])
    end
    table.insert(display, "")
    table.insert(display, "  Practice mix: " .. table.concat(parts, "   "))
  end
  local buf = require("praxis.ui").show("Praxis", display, false)
  local opts = { buffer = buf, nowait = true, silent = true }
  local function open(key, item)
    if item then
      vim.keymap.set("n", key, function()
        util.continue(item.id)
      end, opts)
    end
  end
  open("<CR>", next_item or review)
  open("r", review)
  vim.keymap.set("n", "q", util.return_to_previous, opts)
end

return M
