vim.env.XDG_DATA_HOME = assert(vim.env.PRAXIS_VERIFY_DATA) .. "/bench"
vim.cmd("runtime plugin/praxis.lua")
local navigation = require("praxis.navigation")
local system = vim.system
local calls = 0
vim.system = function(...)
  calls = calls + 1
  return system(...)
end
local D = dofile("tools/driver.lua")
local press = D.press
local samples = {}
local function measure(name, fn)
  local before = calls
  local start = vim.uv.hrtime()
  fn()
  local elapsed = (vim.uv.hrtime() - start) / 1e6
  local sample = samples[name] or { requests = 0 }
  sample.requests = sample.requests + calls - before
  table.insert(sample, elapsed)
  samples[name] = sample
end
local listeners = vim.on_key()
vim.api.nvim_echo = function() end
vim.ui.input = function(_, cb)
  cb("core")
end
local bin = assert(vim.env.PRAXIS_BIN)
for _ = 1, 10 do
  local term = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_set_current_buf(term)
  local job
  measure("terminal startup", function()
    job = vim.fn.jobstart({ bin, "play" }, { term = true })
    assert(vim.wait(6000, function()
      return table.concat(vim.api.nvim_buf_get_lines(term, 0, -1, false)):find("[e] Explore", 1, true)
    end, 1))
  end)
  vim.fn.chansend(job, "q")
  assert(vim.fn.jobwait({ job }, 5000)[1] == 0)
  vim.api.nvim_buf_delete(term, { force = true })
  measure("home", function()
    D.open()
  end)
  measure("catalog", function()
    press("e")
  end)
  measure("filter", function()
    press("f")
  end)
  assert(vim.api.nvim_buf_get_lines(0, 1, 2, false)[1] == "Filter: core")
  measure("open", function()
    D.open("find_diw_combo")
  end)
  measure("preview", function()
    press("<Leader>h")
  end)
  measure("reveal", function()
    press("<Leader>h")
  end)
  measure("retry", function()
    press("<Leader>r")
  end)
  measure("solve", function()
    press("fddiw")
    vim.cmd("doautocmd TextChanged")
  end)
  assert(vim.api.nvim_buf_get_lines(0, 0, 1, false)[1] == "Middle word cleared")
  local before = calls
  measure("details and back", function()
    press("d")
    assert(vim.api.nvim_buf_get_lines(0, 0, 1, false)[1]:match("^Details"))
    press("q")
  end)
  assert(calls == before)
  D.open("grid_rush")
  press(string.rep("lh", 150) .. "j6l")
  before = calls
  measure("long details", function()
    press("d")
    assert(vim.fn.line("$") > 128)
    press("]")
    press("q")
  end)
  assert(calls == before)
  press("q")
  press("q")
  assert(vim.on_key() == listeners)
  for _, buf in ipairs(vim.api.nvim_list_bufs()) do
    assert(not navigation.is_scratch(buf))
  end
end
for _, name in ipairs(vim.fn.sort(vim.tbl_keys(samples))) do
  local s = samples[name]
  table.sort(s)
  print(
    ("%-18s median %7.2f ms   p95 %7.2f ms   parent CLI requests %.1f"):format(
      name,
      (s[5] + s[6]) / 2,
      s[math.ceil(#s * 0.95)],
      s.requests / #s
    )
  )
end
