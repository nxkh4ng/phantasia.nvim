local M = {}
local utils = require("phantasia.utils")

local state = {
	proc = nil,
	stdin = nil,
	stdout = nil,
	stderr = nil,
}

local function close_handle(handle)
	if handle and not handle:is_closing() then
		handle:close()
	end
end

---@param message string
---@param label string
---@param detail any
local function notify_error(message, label, detail)
	utils.notify(message, vim.log.levels.ERROR)
	local safe = utils.sanitize_detail(detail)
	if safe ~= "" then
		utils.notify(label .. ", " .. safe, vim.log.levels.DEBUG)
	end
end

---@return boolean
function M.is_running()
	return state.proc ~= nil
end

---@param opts {
---  binary: string,
---  args?: string[],
---  on_exit?: fun(code: integer, signal: integer),
---  on_stderr?: fun(data: string)
---}
---@return integer|nil pid
---@return string|integer|nil err
function M.start(opts)
	if state.proc then
		return nil, "already running"
	end

	local stdin = assert(vim.uv.new_pipe(false))
	local stdout = assert(vim.uv.new_pipe(false))
	local stderr = assert(vim.uv.new_pipe(false))

	---@diagnostic disable-next-line: missing-fields
	local proc, spawn_err = vim.uv.spawn(opts.binary, {
		args = opts.args or {},
		stdio = { stdin, stdout, stderr },
	}, function(code, signal)
		close_handle(state.stdin)
		close_handle(state.stdout)
		close_handle(state.stderr)
		state.stdin = nil
		state.stdout = nil
		state.stderr = nil
		state.proc = nil

		if opts.on_exit then
			vim.schedule(function()
				opts.on_exit(code, signal)
			end)
		end
	end)

	if not proc then
		stdin:close()
		stdout:close()
		stderr:close()
		return nil, spawn_err
	end

	state.proc = proc
	state.stdin = stdin
	state.stdout = stdout
	state.stderr = stderr

	stdout:read_start(function(err)
		if err then
			vim.schedule(function()
				notify_error("preview connection error", "stdout error", err)
			end)
		end
	end)

	stderr:read_start(function(err, data)
		if err then
			vim.schedule(function()
				notify_error("preview connection error", "stderr error", err)
			end)
			return
		end

		if data and opts.on_stderr then
			vim.schedule(function()
				opts.on_stderr(data)
			end)
		end
	end)

	return proc:get_pid()
end

function M.stop()
	close_handle(state.stdin)
	if state.proc and state.proc:is_active() then
		state.proc:kill("sigterm")
	end
end

---@param msg any
---@param on_error fun()|nil
---@return boolean
function M.send(msg, on_error)
	if not state.stdin or state.stdin:is_closing() then
		return false
	end

	local ok, encoded = pcall(vim.json.encode, msg)
	if not ok then
		notify_error("could not encode preview message", "encode error", encoded)
		return false
	end

	state.stdin:write(encoded .. "\n", function(err)
		if err then
			vim.schedule(function()
				if not state.stdin then
					return
				end

				notify_error("could not send data to preview", "write error", err)

				if on_error then
					on_error()
				end
			end)
		end
	end)

	return true
end

return M
