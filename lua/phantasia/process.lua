local M = {}
local utils = require("phantasia.utils")

---@class phantasia.ProcessOpts
---@field binary string
---@field args? string[]
---@field on_exit? fun(code: integer, signal: integer)
---@field on_stderr? fun(data: string)

---@class phantasia.ProcessState
---@field proc uv.uv_process_t?
---@field stdin uv.uv_pipe_t?
---@field stdout uv.uv_pipe_t?
---@field stderr uv.uv_pipe_t?
---@field exiting boolean
---@field generation integer

---@type phantasia.ProcessState
local state = {
	proc = nil,
	stdin = nil,
	stdout = nil,
	stderr = nil,
	exiting = false,
	generation = 0,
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
	return state.proc ~= nil or state.exiting
end

---@return boolean
function M.is_exiting()
	return state.exiting
end

---@param opts phantasia.ProcessOpts
---@return integer|nil pid
---@return string|integer|nil err
function M.start(opts)
	if state.proc or state.exiting then
		return nil, "already running"
	end

	state.generation = state.generation + 1
	local generation = state.generation

	local stdin = assert(vim.uv.new_pipe(false))
	local stdout = assert(vim.uv.new_pipe(false))
	local stderr = assert(vim.uv.new_pipe(false))

	local proc, spawn_err
	proc, spawn_err = vim.uv.spawn(opts.binary, {
		args = opts.args or {},
		stdio = { stdin, stdout, stderr },
	}, function(code, signal)
		if generation ~= state.generation then
			close_handle(stdin)
			close_handle(stdout)
			close_handle(stderr)
			close_handle(proc)
			return
		end

		close_handle(stdin)
		close_handle(stdout)
		close_handle(stderr)
		close_handle(proc)

		state.stdin = nil
		state.stdout = nil
		state.stderr = nil
		state.proc = nil
		state.exiting = true

		vim.schedule(function()
			local ok, err = true, nil
			if opts.on_exit then
				ok, err = pcall(opts.on_exit, code, signal)
			end
			state.exiting = false
			if not ok then
				utils.notify("preview cleanup failed", vim.log.levels.ERROR)
				local detail = utils.sanitize_detail(err)
				if detail ~= "" then
					utils.notify("cleanup error, " .. detail, vim.log.levels.DEBUG)
				end
			end
		end)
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
				if generation ~= state.generation then
					return
				end
				notify_error("preview connection error", "stdout error", err)
			end)
		end
	end)

	stderr:read_start(function(err, data)
		if err then
			vim.schedule(function()
				if generation ~= state.generation then
					return
				end
				notify_error("preview connection error", "stderr error", err)
			end)
			return
		end

		if data and opts.on_stderr then
			vim.schedule(function()
				if generation ~= state.generation then
					return
				end
				opts.on_stderr(data)
			end)
		end
	end)

	return proc:get_pid()
end

---@return nil
function M.stop()
	close_handle(state.stdin)
	state.stdin = nil
	if state.proc and state.proc:is_active() then
		state.proc:kill("sigterm")
	end
end

---@param msg any
---@param on_error fun()|nil
---@return boolean
function M.send(msg, on_error)
	local stdin = state.stdin
	local generation = state.generation
	if not stdin or stdin:is_closing() then
		return false
	end

	local ok, encoded = pcall(vim.json.encode, msg)
	if not ok then
		notify_error("could not encode preview message", "encode error", encoded)
		return false
	end

	stdin:write(encoded .. "\n", function(err)
		if err then
			vim.schedule(function()
				if state.generation ~= generation or state.stdin ~= stdin then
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
