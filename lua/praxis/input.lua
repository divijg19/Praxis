local M = {}

-- Captures physical keys while a challenge is active. Since Neovim 0.11 the
-- second on_key argument is the raw typed string (not a boolean); an empty
-- string includes internal expansions of normal commands such as x and dot.
-- Only typed input goes to clean replay, which must solve the goal on its own.
function M.start(buf)
  local win = vim.api.nvim_get_current_win()
  local ns = vim.api.nvim_create_namespace("")
  local reveal = vim.api.nvim_replace_termcodes("<Leader>h", true, true, true)
  local guide = vim.api.nvim_replace_termcodes("<Leader>?", true, true, true)
  local retry = vim.api.nvim_replace_termcodes("<Leader>r", true, true, true)
  local keys = {}
  local tainted = false
  vim.on_key(function(key, typed)
    -- on_key is global. Check context even when autocmds are suppressed.
    if vim.api.nvim_get_current_buf() ~= buf or vim.api.nvim_get_current_win() ~= win then
      tainted = true
      return
    end
    if
      typed == guide
      or key == guide
      or typed == reveal
      or typed == retry
      or key == reveal
      or key == retry
    then
      return
    end
    if not typed or typed == "" then
      return
    end
    if #keys >= 10000 then
      tainted = true
      return
    end
    if typed:byte(1) == 0x80 then
      typed = vim.fn.keytrans(typed)
    end
    table.insert(keys, typed == "\127" and "<BS>" or typed)
  end, ns)
  return {
    input_count = function()
      return #keys
    end,
    stop = function()
      vim.on_key(nil, ns)
      return { keys = keys, tainted = tainted }
    end,
  }
end

-- Byte-exact buffer comparison shared by the product validator and replay.
function M.check_buffer(buf, result_lines)
  local current = vim.api.nvim_buf_get_lines(buf, 0, -1, false)
  if #current ~= #result_lines then
    return false
  end
  for i = 1, #current do
    if current[i] ~= result_lines[i] then
      return false
    end
  end
  return true
end

-- Convert a byte column index to a character column index within a line.
function M.byte_to_char(line, bytecol)
  return vim.fn.strchars(string.sub(line, 1, bytecol))
end

return M
