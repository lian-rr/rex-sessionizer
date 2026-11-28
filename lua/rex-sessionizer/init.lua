local M = {}

M.max_projects = 2000
M.scan_before_list = true
M.cache_file = os.getenv("REX_SESSIONIZER_CACHE_FILE")
M.config_file = os.getenv("REX_SESSIONIZER_CONFIG_FILE")
M.res_command = os.getenv("REX_SESSIONIZER_BINARY") or "res"
M._actions_registered = false

local function home_directory()
  local home = os.getenv("HOME")
  if home == nil or home == "" then
    error("rex-sessionizer: HOME is not set", 0)
  end
  return home
end

local function cache_path()
  if M.cache_file ~= nil and M.cache_file ~= "" then
    return M.cache_file
  end
  return home_directory() .. "/Library/Application Support/rex-sessionizer/projects.json"
end

local function read_all(path)
  local file, err = io.open(path, "r")
  if file == nil then
    return nil, err
  end
  local contents = file:read("*a")
  file:close()
  return contents
end

local function canonical_path(path)
  if rex.exec == nil then
    return path
  end
  local result, err = rex.exec({ "realpath", path }, { timeout = 5 })
  if result == nil or result.ok == false then
    return nil, err or (result and result.stderr)
  end
  local canonical = (result.stdout or ""):gsub("%s+$", "")
  if canonical == "" then
    return nil, "realpath returned no path"
  end
  return canonical
end

local function load_cache()
  local contents, err = read_all(cache_path())
  if contents == nil then
    error("rex-sessionizer: cannot read project cache: " .. tostring(err), 0)
  end
  local decoded, decode_error = rex.json.decode(contents)
  if type(decoded) ~= "table" then
    error("rex-sessionizer: invalid project cache: " .. tostring(decode_error), 0)
  end
  if type(decoded.projects) ~= "table" then
    error("rex-sessionizer: project cache has no projects list", 0)
  end
  if #decoded.projects > M.max_projects then
    error("rex-sessionizer: project cache contains more than " .. M.max_projects .. " projects", 0)
  end
  return decoded.projects
end

local function scan()
  if rex.exec == nil then
    return nil, "rex.exec is unavailable"
  end
  local environment = {}
  if M.config_file ~= nil and M.config_file ~= "" then
    environment.REX_SESSIONIZER_CONFIG_FILE = M.config_file
  end
  if M.cache_file ~= nil and M.cache_file ~= "" then
    environment.REX_SESSIONIZER_CACHE_FILE = M.cache_file
  end
  local result, err = rex.exec({ M.res_command, "scan" }, {
    env = environment,
    stdout = false,
    stderr = false,
    timeout = 30,
  })
  if result == nil then
    return nil, err
  end
  if result.ok ~= true then
    return nil, result.stderr ~= "" and result.stderr or "res scan failed"
  end
  return result
end

local function scan_async()
  if rex.exec == nil or rex.exec.start == nil then
    return nil, "rex.exec.start is unavailable"
  end
  local environment = {}
  if M.config_file ~= nil and M.config_file ~= "" then
    environment.REX_SESSIONIZER_CONFIG_FILE = M.config_file
  end
  if M.cache_file ~= nil and M.cache_file ~= "" then
    environment.REX_SESSIONIZER_CACHE_FILE = M.cache_file
  end
  local handle, err = rex.exec.start({ M.res_command, "scan" }, {
    detach = true,
    env = environment,
    stdout = false,
    stderr = false,
  })
  if handle == nil then
    return nil, err
  end
  return handle
end

local function project_items(projects)
  local items = {}
  local seen = {}
  for _, project in ipairs(projects) do
    if type(project) == "table" and type(project.path) == "string" and project.path ~= "" and not seen[project.path] then
      seen[project.path] = true
      items[#items + 1] = {
        id = project.path,
        title = type(project.title) == "string" and project.title ~= "" and project.title or project.path,
        subtitle = type(project.relative_path) == "string" and project.relative_path or project.path,
        icon = project.repository == "git" and "repository" or "folder",
      }
    end
  end
  return items
end

local function session_label(path, projects)
  local base = path:match("([^/]+)$") or path
  local duplicate = false
  for _, project in ipairs(projects) do
    if project.path ~= path and project.title == base then
      duplicate = true
      break
    end
  end
  if not duplicate then
    return base
  end
  local relative = nil
  for _, project in ipairs(projects) do
    if project.path == path then
      relative = project.relative_path
      break
    end
  end
  if relative ~= nil and relative ~= "" and relative ~= "." then
    return relative:gsub("/", "-")
  end
  return base
end

local function session_list()
  local result, err = rex.call("session.list")
  if result == nil then
    error("rex-sessionizer: cannot list sessions: " .. tostring(err), 0)
  end
  if type(result) ~= "table" then
    return {}
  end
  if type(result.sessions) == "table" then
    return result.sessions
  end
  return result
end

local function session_path(session)
  if type(session) ~= "table" then
    return nil
  end
  return session.path or session.cwd or session.directory
end

local function find_session(path)
  for _, session in ipairs(session_list()) do
    if session_path(session) == path then
      return session
    end
  end
  return nil
end

local function select_session(session)
  local session_id = session.id or session.session_id or session.name
  local result, err = rex.client.queue("session.select", { session_id = session_id })
  if result == nil and err ~= nil then
    error("rex-sessionizer: cannot select session: " .. tostring(err), 0)
  end
  return result
end

local function create_session(path, name)
  local layout = rex.layout.block({
    flavor = "com.superlogical.terminal.shell",
    options = { cwd = path },
  })
  local result, err = rex.call("session.create", {
    label = name,
    initial_windows = { { layout = layout } },
  })
  if result == nil then
    error("rex-sessionizer: cannot create session: " .. tostring(err), 0)
  end
  return result
end

function M.load_projects()
  return load_cache()
end

function M.scan()
  return scan()
end

function M.scan_async()
  return scan_async()
end

function M.project_items(projects)
  return project_items(projects or load_cache())
end

function M.select_project(path, projects)
  local canonical, canonical_error = canonical_path(path)
  if canonical == nil then
    error("rex-sessionizer: project directory is unavailable: " .. path .. " (" .. tostring(canonical_error) .. ")", 0)
  end
  local project = nil
  for _, candidate in ipairs(projects or load_cache()) do
    if candidate.path == canonical then
      project = candidate
      break
    end
  end
  if project == nil then
    error("rex-sessionizer: path is not in the project cache: " .. canonical, 0)
  end
  local session = find_session(canonical)
  if session == nil then
    session = create_session(canonical, session_label(canonical, projects or load_cache()))
  end
  return select_session(session)
end

function M.pick_project()
  local projects
  if M.scan_before_list then
    local _, scan_error = scan()
    if scan_error ~= nil then
      error("rex-sessionizer: scan failed: " .. tostring(scan_error), 0)
    end
    projects = load_cache()
  else
    projects = load_cache()
    local _, scan_error = scan_async()
    if scan_error ~= nil and rex.log ~= nil then
      rex.log("warn", "rex-sessionizer: background scan did not start: " .. tostring(scan_error))
    end
  end
  if #projects == 0 then
    error("rex-sessionizer: project cache is empty; run res scan first", 0)
  end
  local selected = rex.ui.pick({
    title = "Select a project",
    placeholder = "Filter projects",
    items = project_items(projects),
  })
  if selected == nil then
    return nil
  end
  return M.select_project(selected, projects)
end

function M.sessionizer_go(_, args)
  args = args or {}
  if type(args.path) ~= "string" or args.path == "" then
    error("rex-sessionizer: sessionizer_go requires path=PATH", 0)
  end
  return M.select_project(args.path)
end

function M.open_picker()
  return M.pick_project()
end

function M.setup(options)
  if options ~= nil and type(options) ~= "table" then
    error("rex-sessionizer: setup expects a table", 0)
  end
  local known = {
    max_projects = true,
    scan_before_list = true,
    cache_file = true,
    config_file = true,
    res_command = true,
  }
  for name, value in pairs(options or {}) do
    if not known[name] then
      error("rex-sessionizer: unknown setup option " .. tostring(name), 0)
    end
    if name == "max_projects" and (type(value) ~= "number" or value < 1 or value % 1 ~= 0) then
      error("rex-sessionizer: max_projects must be a positive integer", 0)
    end
    if name == "scan_before_list" and type(value) ~= "boolean" then
      error("rex-sessionizer: scan_before_list must be a boolean", 0)
    end
    if (name == "cache_file" or name == "config_file" or name == "res_command") and type(value) ~= "string" then
      error("rex-sessionizer: " .. name .. " must be a string", 0)
    end
    M[name] = value
  end
  if not M._actions_registered and rex ~= nil and rex.action ~= nil then
    rex.action({
      name = "sessionizer",
      title = "Sessionizer: Select Project",
      description = "Select a cached project and open its session.",
      category = "Sessionizer",
      run = function()
        return M.open_picker()
      end,
    })
    rex.action({
      name = "sessionizer_go",
      title = "Sessionizer: Open Project",
      description = "Open a configured project by path.",
      category = "Sessionizer",
      args = { path = "string" },
      run = M.sessionizer_go,
    })
    M._actions_registered = true
  end
  return M
end

M.setup()

return M
