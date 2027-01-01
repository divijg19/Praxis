local M = {}
local ui = require("praxis.ui")
local navigation = require("praxis.navigation")

local function help(target)
  ui.card("Practice help", function(add, size)
    add(ui.columns("Practice help", "[q] Back", size.width), "Title")
    add(ui.rule(size), "Rule")
    add("Getting started", "Section")
    add(
      "Solve each Core lesson once. After Core, practice each task to "
        .. target
        .. " solves. Earlier solves count."
    )
    add("")
    add("Explore and Mix", "Section")
    add("[j/k] Move   [Enter] Open   [f] Filter   [c] Clear")
    add("Try core todo, done or =diw. Enter follows the original matches. Mix repeats a seeded order.")
    add("")
    add("Editing", "Section")
    local l = ui.leader()
    add("[" .. l .. "r] Retry   [" .. l .. "?] Guidance   [q] Back")
    add("[" .. l .. "h] Preview hint cost. Press again to reveal.")
    add("Use typed Vim keys. Paste, mappings and Ex commands cannot replace a verified edit.")
    add("")
    add("Results", "Section")
    add("[d] Details   [r] Retry   [Enter] Continue")
    add(
      "Clean replay counts keys through the first solve. Hint costs affect marks only. Progress stores totals, never inserted text or searches."
    )
  end)
end

function M.open(s)
  local core, item, review = s.onboarding, s.next, s.review
  local fresh = s.starts == 0 and s.catalog.completed == 0
  local opts = ui.card("Praxis", function(add, size)
    local function space()
      if not size.compact then
        add("")
      end
    end
    local progress = core.complete and "Core complete" or ("Core · %d/%d"):format(core.completed, core.total)
    add(fresh and "Praxis" or ui.columns("Praxis", progress, size.width), "Section")
    space()
    if fresh then
      add("Move to the star", "Title")
      add("Learn your first Vim movements.", "Muted")
      space()
      add("[Enter] Begin", "Key")
      add(ui.rule(size), "Rule")
      add(("Core · %d lessons"):format(core.total), "Muted")
    else
      if item then
        add(item.name, "Title")
        add(item.goal)
        if core.complete then
          add(("Practice · %d/%d verified solves"):format(item.completions, s.practice_target), "Muted")
        else
          add("One solve per Core lesson", "Muted")
        end
        space()
        add("[Enter] Continue", "Key")
      else
        add("Curriculum complete.", "Complete")
      end
      if not size.compact then
        add(ui.rule(size), "Rule")
      end
      if review and (not item or item.id ~= review.id) then
        add("[r] Review  " .. review.name)
      end
      local n = s.catalog.completed
      add(("So far: %d %s completed."):format(n, n == 1 and "challenge" or "challenges"), "Muted")
      if n >= 5 and size.wide and not size.compact then
        local m = s.mastery
        add(
          ("Unseen %d     Learning %d     Practiced %d     Experienced %d"):format(
            m.Unseen,
            m.Learning,
            m.Practiced,
            m.Experienced
          ),
          "Muted"
        )
      end
    end
    space()
    add("[e] Explore [m] Mix [h] Help " .. navigation.exit_label())
  end, navigation.return_to_previous)
  local function map(key, fn)
    vim.keymap.set("n", key, function()
      if not ui.size().small then
        fn()
      end
    end, opts)
  end
  if item then
    map("<CR>", function()
      require("praxis").open(item.id)
    end)
  end
  if review and (not item or item.id ~= review.id) then
    map("r", function()
      require("praxis").open(review.id)
    end)
  end
  map("e", function()
    require("praxis.catalog").open()
  end)
  map("m", function()
    require("praxis.round").prompt(s.catalog.total)
  end)
  map("h", function()
    help(s.practice_target)
  end)
end
return M
