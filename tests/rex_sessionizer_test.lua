local actions = {}
local scan_arguments
local scan_options
local scan_result
local exec = {}
function exec.start(arguments, options)
  scan_arguments = arguments
  scan_options = options
  return { pid = 1 }
end
setmetatable(exec, {
  __call = function(_, arguments, options)
    scan_arguments = arguments
    scan_options = options
    scan_result = { ok = true, stdout = "", stderr = "" }
    return scan_result
  end,
})
rex = {
  action = function(spec)
    actions[spec.name] = spec
  end,
  exec = exec,
  call = function(method)
    assert(method == "session.list")
    return { sessions = {} }
  end,
  json = {
    decode = function()
      return { projects = {} }
    end,
  },
}

local sessionizer = dofile("lua/rex-sessionizer/init.lua")

assert(actions.sessionizer ~= nil)
assert(actions.sessionizer_go ~= nil)
assert(actions.sessionizer_go.args.path == "string")
assert(sessionizer.setup({ scan_before_list = false, max_projects = 10 }) == sessionizer)
assert(sessionizer.scan_before_list == false)
assert(sessionizer.max_projects == 10)
assert(sessionizer.setup({ scan_before_list = true, max_projects = 2000 }) == sessionizer)

local result = sessionizer.scan()
assert(result == scan_result)
assert(scan_arguments[1] == "res")
assert(scan_arguments[2] == "scan")
assert(scan_options.detach == nil)
assert(scan_options.stdout == false)
assert(scan_options.stderr == false)

local handle = sessionizer.scan_async()
assert(handle.pid == 1)
assert(scan_options.detach == true)
assert(scan_options.stdout == false)
assert(scan_options.stderr == false)

local items = sessionizer.project_items({
  { path = "/work/api", title = "api", relative_path = "api", repository = "git" },
  { path = "/src/api", title = "api", relative_path = "src/api", repository = "folder" },
})

assert(#items == 2)
assert(items[1].id == "/work/api")
assert(items[1].title == "api")
assert(items[1].subtitle == "api")
assert(items[1].icon == "repository")
assert(items[2].icon == "folder")

local duplicate_items = sessionizer.project_items({
  { path = "/work/api", title = "api", relative_path = "api", repository = "git" },
  { path = "/work/api", title = "api", relative_path = "api", repository = "git" },
})
assert(#duplicate_items == 1)

print("ok")
