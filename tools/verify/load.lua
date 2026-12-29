-- Compile harnesses without running them. Load every plugin module under Neovim.
vim.env.XDG_DATA_HOME = assert(vim.env.PRAXIS_VERIFY_DATA)
vim.opt.runtimepath:prepend(vim.fn.getcwd() .. "/nvim")
for _, root in ipairs({ "tools", "internal", "nvim" }) do
  for _, file in ipairs(vim.fn.glob(root .. "/**/*.lua", false, true)) do
    assert(loadfile(file))
  end
end
vim.cmd("runtime plugin/praxis.lua")
local files = vim.fn.glob("nvim/lua/**/*.lua", false, true)
assert(#files > 0, "no frontend modules discovered")
for _, file in ipairs(files) do
  local name = file:sub(#"nvim/lua/" + 1, -5):gsub("/init$", ""):gsub("/", ".")
  assert(require(name))
end
print("PASS loaded " .. #files .. " frontend modules")
