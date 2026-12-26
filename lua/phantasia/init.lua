local M = {}
local DEBOUNCE_MS = 50

local process = require("phantasia.process")
local theme = require("phantasia.theme")
local config = require("phantasia.config")
local utils = require("phantasia.utils")

---@type integer|nil
local augroup = nil

---@class phantasia.SessionState
---@field session integer
---@field timer uv.uv_timer_t?
---@field cursor_key string?
---@field content_key string?
---@field stopping boolean

---@type phantasia.SessionState
local state = {
	session = 0,
	timer = nil,
	cursor_key = nil,
	content_key = nil,
	stopping = false,
}

---@return nil
local function cleanup_session()
	if augroup then
		vim.api.nvim_clear_autocmds({ group = augroup })
	end

	if state.timer and not state.timer:is_closing() then
		state.timer:stop()
		state.timer:close()
	end
	state.timer = nil
	state.cursor_key = nil
	state.content_key = nil
end

---@return nil
local function send_cursor()
	local current_buf = vim.api.nvim_get_current_buf()
	if vim.bo[current_buf].filetype ~= "markdown" then
		return
	end

	if not process.is_running() then
		return
	end

	local current_cursor_row = vim.api.nvim_win_get_cursor(0)[1]
	local current_winline = vim.fn.winline()

	local key = string.format("%d:%d:%d", current_buf, current_cursor_row, current_winline)
	if state.cursor_key == key then
		return
	end
	state.cursor_key = key

	process.send({
		event = "cursor",
		buf = current_buf,
		row = current_cursor_row,
		winline = current_winline,
	}, M.stop)
end

---@param buf integer
---@return nil
local function send_content(buf)
	if not vim.api.nvim_buf_is_valid(buf) then
		return
	end

	if vim.bo[buf].filetype ~= "markdown" or not process.is_running() then
		return
	end

	local path = vim.api.nvim_buf_get_name(buf)
	local tick = vim.api.nvim_buf_get_changedtick(buf)
	local key = string.format("%d:%d:%s", buf, tick, path)
	if state.content_key == key then
		return
	end
	state.content_key = key

	local lines = vim.api.nvim_buf_get_lines(buf, 0, -1, false)
	process.send({
		event = "content",
		buf = buf,
		path = path,
		content = table.concat(lines, "\n"),
	}, M.stop)
end

---@return nil
local function send_theme()
	if not process.is_running() then
		return
	end

	process.send({
		event = "theme",
		theme = theme.get(),
	}, M.stop)
end

---@param data string
---@return nil
local function on_stderr(data)
	local detail = utils.sanitize_detail(data)
	if detail == "" then
		return
	end
	utils.notify(detail, vim.log.levels.DEBUG)
end

---@param session integer
---@param code integer
---@param signal integer
---@return nil
local function handle_exit(session, code, signal)
	if session ~= state.session then
		return
	end

	local was_stopping = state.stopping
	state.stopping = false
	cleanup_session()

	if was_stopping then
		utils.notify(
			string.format("preview stopped (code %d, signal %d)", code, signal),
			vim.log.levels.DEBUG
		)
		return
	end

	utils.notify(
		string.format("preview exited unexpectedly (code %d, signal %d)", code, signal),
		vim.log.levels.ERROR
	)
end

---@return nil
function M.start()
	if process.is_exiting() then
		utils.notify("preview is stopping", vim.log.levels.WARN)
		return
	end

	if process.is_running() then
		utils.notify("preview is already running", vim.log.levels.WARN)
		return
	end

	if vim.bo.filetype ~= "markdown" then
		utils.notify("preview requires a Markdown buffer", vim.log.levels.ERROR)
		return
	end

	local binary_path = utils.get_binary_path("phantasia")
	if not binary_path then
		utils.notify('preview binary not found (run "make build")', vim.log.levels.ERROR)
		return
	end

	cleanup_session()
	state.session = state.session + 1
	local session = state.session
	augroup = vim.api.nvim_create_augroup("phantasia", { clear = true })

	local spawn_args = { "-port", tostring(config.get().port) }

	state.timer = vim.uv.new_timer()
	state.cursor_key = nil
	state.content_key = nil
	state.stopping = false

	local pid, spawn_err = process.start({
		binary = binary_path,
		args = spawn_args,
		on_exit = function(code, signal)
			handle_exit(session, code, signal)
		end,
		on_stderr = on_stderr,
	})

	if not pid then
		cleanup_session()
		utils.notify("could not start preview", vim.log.levels.ERROR)
		local detail = utils.sanitize_detail(spawn_err)
		if detail ~= "" then
			utils.notify("spawn error, " .. detail, vim.log.levels.DEBUG)
		end
		return
	end

	vim.api.nvim_create_autocmd({ "CursorMoved", "CursorMovedI", "WinScrolled" }, {
		group = augroup,
		callback = function()
			if session ~= state.session then
				return
			end
			send_cursor()
		end,
	})

	vim.api.nvim_create_autocmd({ "TextChanged", "TextChangedI", "TextChangedP" }, {
		group = augroup,
		callback = function(args)
			if session ~= state.session or not process.is_running() then
				return
			end

			local buf = args.buf or vim.api.nvim_get_current_buf()
			utils.debounce(state.timer, DEBOUNCE_MS, function()
				if session ~= state.session then
					return
				end
				send_content(buf)
			end)
		end,
	})

	vim.api.nvim_create_autocmd("BufEnter", {
		group = augroup,
		callback = function()
			if session ~= state.session or not process.is_running() then
				return
			end

			if state.timer and not state.timer:is_closing() then
				state.timer:stop()
			end

			local current_buf = vim.api.nvim_get_current_buf()
			send_content(current_buf)
			send_cursor()
		end,
	})

	vim.api.nvim_create_autocmd("ColorScheme", {
		group = augroup,
		callback = function()
			vim.schedule(function()
				if session ~= state.session then
					return
				end
				send_theme()
			end)
		end,
	})

	vim.api.nvim_create_autocmd("OptionSet", {
		group = augroup,
		pattern = "background",
		callback = function()
			vim.schedule(function()
				if session ~= state.session then
					return
				end
				send_theme()
			end)
		end,
	})

	send_theme()
	send_content(vim.api.nvim_get_current_buf())
	send_cursor()
	utils.notify(string.format("preview started (pid %d)", pid), vim.log.levels.DEBUG)
end

---@return nil
function M.stop()
	if state.stopping then
		utils.notify("preview is already stopping", vim.log.levels.WARN)
		return
	end

	if not process.is_running() then
		utils.notify("preview is not running", vim.log.levels.WARN)
		return
	end

	state.stopping = true
	cleanup_session()

	process.stop()
end

---@param opts? phantasia.Config
---@return boolean
function M.setup(opts)
	local ok, err = config.setup(opts)
	if not ok then
		utils.notify(utils.sanitize_detail(err), vim.log.levels.ERROR)
		return false
	end
	return true
end

return M
