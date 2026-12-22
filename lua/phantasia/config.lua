local M = {}

local config = {}

---@param opts table|nil
function M.setup(opts)
	config = opts or {}
end

function M.get()
	return config
end

return M
