local M = {}
local process = require("phantasia.process")
local theme = require("phantasia.theme")
local config = require("phantasia.config")
local utils = require("phantasia.utils")

local DEBOUNCE_MS = 50
local augroup = vim.api.nvim_create_augroup("phantasia", { clear = true })

local state = {
	timer = nil,
	cursor_key = nil,
	content_key = nil,
	stopping = false,
}

local function cleanup_session()
	vim.api.nvim_clear_autocmds({ group = augroup })

	if state.timer and not state.timer:is_closing() then
		state.timer:stop()
		state.timer:close()
	end
	state.timer = nil
	state.cursor_key = nil
	state.content_key = nil
end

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

local function send_theme()
	if not process.is_running() then
		return
	end

	process.send({
		event = "theme",
		theme = theme.get(),
	}, M.stop)
end

local function on_stderr(data)
	local trimmed = vim.trim(data)
	if trimmed == "" then
		return
	end
	vim.notify("[phantasia] " .. trimmed, vim.log.levels.DEBUG)
end

local function on_exit(code, signal)
	local was_stopping = state.stopping
	state.stopping = false
	cleanup_session()

	if was_stopping then
		vim.notify(
			string.format("[phantasia] stopped (code=%d, signal=%d)", code, signal),
			vim.log.levels.DEBUG
		)
		return
	end
	vim.notify(string.format("[phantasia] exited (code=%d, signal=%d)", code, signal))
end

function M.start()
	if vim.bo.filetype ~= "markdown" then
		vim.notify("[phantasia] not in a markdown file", vim.log.levels.ERROR)
		return
	end

	if process.is_running() then
		vim.notify("[phantasia] already running", vim.log.levels.WARN)
		return
	end

	local binary_path = utils.get_binary_path("phantasia")
	if not binary_path then
		vim.notify("[phantasia] binary not found", vim.log.levels.ERROR)
		return
	end

	local args = {}
	local port = config.get().port
	if port ~= nil then
		args = { "-port", tostring(port) }
	end

	state.timer = vim.uv.new_timer()
	state.cursor_key = nil
	state.content_key = nil
	state.stopping = false

	local pid, spawn_err = process.start({
		binary = binary_path,
		args = args,
		on_exit = on_exit,
		on_stderr = on_stderr,
	})
	if not pid then
		cleanup_session()
		vim.notify("[phantasia] spawn failed: " .. tostring(spawn_err), vim.log.levels.ERROR)
		return
	end

	vim.api.nvim_create_autocmd({ "CursorMoved", "CursorMovedI", "WinScrolled" }, {
		group = augroup,
		callback = send_cursor,
	})

	vim.api.nvim_create_autocmd({ "TextChanged", "TextChangedI", "TextChangedP" }, {
		group = augroup,
		callback = function()
			if not process.is_running() then
				return
			end

			utils.debounce(state.timer, DEBOUNCE_MS, function()
				send_content(vim.api.nvim_get_current_buf())
			end)
		end,
	})

	vim.api.nvim_create_autocmd("BufEnter", {
		group = augroup,
		callback = function()
			if not process.is_running() then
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
			vim.schedule(send_theme)
		end,
	})

	vim.api.nvim_create_autocmd("OptionSet", {
		group = augroup,
		pattern = "background",
		callback = function()
			vim.schedule(send_theme)
		end,
	})

	send_theme()
	send_content(vim.api.nvim_get_current_buf())
	send_cursor()
	vim.notify(string.format("[phantasia] started (pid %d)", pid), vim.log.levels.DEBUG)
end

function M.stop()
	if not process.is_running() or state.stopping then
		vim.notify("[phantasia] not running", vim.log.levels.WARN)
		return
	end

	state.stopping = true
	vim.api.nvim_clear_autocmds({ group = augroup })

	if state.timer and not state.timer:is_closing() then
		state.timer:close()
	end

	process.stop()
end

function M.setup(opts)
	config.setup(opts)

	vim.api.nvim_create_user_command("Phantasia", M.start, {})
	vim.api.nvim_create_user_command("PhantasiaStop", M.stop, {})
end

return M
