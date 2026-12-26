local M = {}
local utils = require("phantasia.utils")

---@class phantasia.Config
---@field port? integer

---@class phantasia.InternalConfig
---@field port integer

---@type phantasia.InternalConfig
local DEFAULT_CONFIG = {
	port = 0,
}

---@type phantasia.InternalConfig
local config = vim.deepcopy(DEFAULT_CONFIG)

---@param value any
---@return boolean
local function valid_port(value)
	if type(value) ~= "number" then
		return false
	end
	if value % 1 ~= 0 then
		return false
	end
	return value >= 0 and value <= 65535
end

---@param opts? phantasia.Config
---@return boolean ok
---@return string? err
function M.setup(opts)
	local ok = pcall(vim.validate, "configuration", opts, "table", true)
	if not ok then
		return false, "configuration must be a table"
	end

	if opts then
		for key in pairs(opts) do
			if DEFAULT_CONFIG[key] == nil then
				local safe_key = utils.sanitize_detail(key)
				return false, 'unknown configuration option "' .. safe_key .. '"'
			end
		end
	end

	local merged = vim.tbl_deep_extend("force", vim.deepcopy(DEFAULT_CONFIG), opts or {})

	ok = pcall(vim.validate, "port", merged.port, valid_port)
	if not ok then
		return false, "invalid port, must be an integer from 0 to 65535"
	end

	config = merged
	return true
end

---@return phantasia.InternalConfig
function M.get()
	return vim.deepcopy(config)
end

return M
