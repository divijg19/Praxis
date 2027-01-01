-- Synchronous test adapter for the asynchronous frontend.
local D = {}
function D.wait()
  assert(
    vim.wait(5000, function()
      return not vim.b.praxis_busy
    end, 1),
    "editor request timed out"
  )
end
function D.press(keys)
  vim.api.nvim_feedkeys(vim.keycode(keys), "mxt", false)
  vim.cmd("doautocmd <nomodeline> CursorMoved")
  vim.cmd("doautocmd <nomodeline> TextChanged")
  D.wait()
end
function D.open(id)
  require("praxis").open(id)
  D.wait()
end
function D.read(...)
  local r = vim.system({ assert(vim.env.PRAXIS_BIN), ... }, { text = true }):wait(5000)
  assert(r.code == 0, r.stderr)
  return r.stdout
end
function D.status()
  return vim.json.decode(D.read("status", "--json"))
end
function D.request(req)
  local data, err
  require("praxis.client").request(req, function(v, e)
    data, err = v, e
  end)
  D.wait()
  return data, err
end
D.fixtures = vim.json.decode(table.concat(vim.fn.readfile(assert(vim.env.PRAXIS_FIXTURES)), "\n"))
return D
