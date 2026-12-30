set_project("praxis")

target("praxis")
set_kind("phony")
on_build(function()
  os.execv("go", { "build", "-o", is_host("windows") and "praxis.exe" or "praxis", "./cmd/praxis" })
end)
on_run(function()
  os.execv("go", { "run", "./cmd/praxis" })
end)
on_clean(function()
  local binary = is_host("windows") and "praxis.exe" or "praxis"
  if os.isfile(binary) then
    os.rm(binary)
  end
end)
target_end()

local function go_task(name, description, args)
  task(name)
  set_menu({ usage = "xmake " .. name, description = description })
  on_run(function()
    os.execv("go", args)
  end)
  task_end()
end

go_task("test", "Run uncached Go tests.", { "test", "./...", "-count=1" })
local cli_bench = { "test", "./cmd/praxis", "-run=^$", "-bench=.", "-benchmem", "-benchtime=500ms" }
local frontend_bench = { "run", "./tools/verify", "--suite=bench" }
go_task("bench-cli", "Measure CLI and progress costs.", cli_bench)
go_task("bench-frontend", "Measure practice and terminal startup.", frontend_bench)
task("bench")
set_menu({ usage = "xmake bench", description = "Measure CLI and frontend performance." })
on_run(function()
  os.execv("go", cli_bench)
  os.execv("go", frontend_bench)
end)
task_end()
go_task("race", "Run Go tests with race detection.", { "test", "-race", "./..." })
go_task("verify", "Run full certification.", { "run", "./tools/verify" })
go_task("certify", "Alias for verify.", { "run", "./tools/verify" })
go_task("coverage", "Show Go statement coverage by package.", { "test", "-count=1", "-cover", "./..." })
go_task("doctor", "Locate certification tools.", { "run", "./tools/verify", "--suite=doctor" })
go_task("smoke", "Run Go tests and check plugin installation.", { "run", "./tools/verify", "--suite=smoke" })
go_task(
  "test-tui",
  "Compare standalone and installed plugin practice in terminals.",
  { "run", "./tools/verify", "--suite=standalone" }
)
task("dev")
set_menu({ usage = "xmake dev", description = "Launch practice with disposable progress." })
on_run(function()
  local dir = os.tmpfile()
  os.mkdir(dir)
  try({
    function()
      os.execv("go", { "run", "./cmd/praxis", "play" }, { envs = { XDG_DATA_HOME = dir } })
    end,
    catch({
      function(err)
        os.rm(dir)
        raise(err)
      end,
    }),
    finally({
      function()
        os.rm(dir)
      end,
    }),
  })
end)
task_end()
go_task("fmt-check", "Check Go and Lua formatting.", { "run", "./tools/verify", "--suite=format" })
go_task(
  "lint",
  "Run Go diagnostics and load Lua modules in Neovim.",
  { "run", "./tools/verify", "--suite=lint" }
)
task("fmt")
set_menu({ usage = "xmake fmt", description = "Format Go and Lua sources in place." })
on_run(function()
  os.execv("gofmt", { "-w", "." })
  os.execv("stylua", { "--verify", "." })
end)
task_end()
for _, suite in ipairs({ "plugin", "lua", "ui", "replay", "journey", "integration" }) do
  go_task(
    "test-" .. suite,
    "Run the " .. suite .. " suite.",
    { "run", "./tools/verify", "--suite=" .. suite }
  )
end

task("install-tools")
set_menu({ usage = "xmake install-tools", description = "Install the CI linter." })
on_run(function()
  local version = os.getenv("GOLANGCI_LINT_VERSION") or "v2.15.0"
  os.execv("go", { "install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@" .. version })
end)
