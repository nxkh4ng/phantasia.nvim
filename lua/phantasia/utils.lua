local M = {}

local NOTIFY_PREFIX = "[phantasia] "

---@param msg string
---@param level? integer
function M.notify(msg, level)
	vim.notify(NOTIFY_PREFIX .. msg, level)
end

---@param value any
---@return string
function M.sanitize_detail(value)
	local text = (tostring(value):gsub("%s+", " "))
	text = (text:gsub(":", ","))
	return vim.trim(text)
end

---@param name string
---@return string|nil
function M.get_binary_path(name)
	if vim.fn.has("win32") == 1 then
		name = name .. ".exe"
	end

	return vim.api.nvim_get_runtime_file("bin/" .. name, false)[1]
end

---@param timer uv.uv_timer_t
---@param delay_ms integer
---@param fn fun()
function M.debounce(timer, delay_ms, fn)
	if not timer or timer:is_closing() then
		return
	end

	timer:stop()
	timer:start(delay_ms, 0, vim.schedule_wrap(fn))
end

---@param n integer|nil
---@return string|nil
function M.convert_to_hex(n)
	return n and string.format("#%06x", n) or nil
end

return M
