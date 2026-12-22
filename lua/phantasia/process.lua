local M = {}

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

--- Check if process is running
--- @return boolean
function M.is_running()
	return state.proc ~= nil
end

--- Start process
--- @param opts {
---   binary: string,
---   args?: string[],
---   on_exit?: fun(code: integer, signal: integer),
---   on_stderr?: fun(data: string)
--- }
--- @return integer|nil pid
--- @return string|integer|nil err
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
				vim.notify("[phantasia] stdout error: " .. err, vim.log.levels.ERROR)
			end)
		end
	end)

	stderr:read_start(function(err, data)
		if err then
			vim.schedule(function()
				vim.notify("[phantasia] stderr error: " .. err, vim.log.levels.ERROR)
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

--- Stop process
function M.stop()
	close_handle(state.stdin)
	if state.proc and state.proc:is_active() then
		state.proc:kill("sigterm")
	end
end

--- Send JSON message to process
--- @param msg any
--- @param on_error fun()|nil
--- @return boolean
function M.send(msg, on_error)
	if not state.stdin or state.stdin:is_closing() then
		return false
	end

	local ok, encoded = pcall(vim.json.encode, msg)
	if not ok then
		vim.notify("[phantasia] encode failed: " .. tostring(encoded), vim.log.levels.ERROR)
		return false
	end

	state.stdin:write(encoded .. "\n", function(err)
		if err then
			vim.schedule(function()
				if not state.stdin then
					return
				end

				vim.notify("[phantasia] write failed: " .. err, vim.log.levels.ERROR)

				if on_error then
					on_error()
				end
			end)
		end
	end)

	return true
end

return M
