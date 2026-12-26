local M = {}
local utils = require("phantasia.utils")

---@class phantasia.Theme
---@field background string
---@field fg string|vim.NIL
---@field bg string|vim.NIL
---@field selection_fg string|vim.NIL
---@field selection_bg string|vim.NIL
---@field groups table<string, string|vim.NIL>

---@type table<string, string>
local COLOR_GROUPS = {
	h1 = "@markup.heading.1.markdown",
	h2 = "@markup.heading.2.markdown",
	h3 = "@markup.heading.3.markdown",
	h4 = "@markup.heading.4.markdown",
	h5 = "@markup.heading.5.markdown",
	h6 = "@markup.heading.6.markdown",

	link = "@markup.link.markdown_inline",
	link_url = "@markup.link.url.markdown_inline",
	link_label = "@markup.link.label.markdown_inline",

	code_block = "@markup.raw.block.markdown",
	code_inline = "@markup.raw.markdown_inline",

	list = "@markup.list.markdown",
	list_checked = "@markup.list.checked.markdown",
	list_unchecked = "@markup.list.unchecked.markdown",

	quote = "@markup.quote.markdown",
	table_heading = "@markup.heading.markdown",

	diagnostic_info = "DiagnosticInfo",
	diagnostic_hint = "DiagnosticHint",
	diagnostic_ok = "DiagnosticOk",
	diagnostic_warn = "DiagnosticWarn",
	diagnostic_error = "DiagnosticError",
}

---@param name string
---@return string|nil
local function get_fg(name)
	local hl = vim.api.nvim_get_hl(0, { name = name, link = false })
	return utils.convert_to_hex(hl.fg)
end

---@param normal table
---@return string|nil
---@return string|nil
local function selection(normal)
	local hl = vim.api.nvim_get_hl(0, { name = "Visual", link = false })
	local fg, bg = hl.fg, hl.bg

	if hl.reverse then
		fg, bg = bg or normal.bg, fg or normal.fg
	end

	return utils.convert_to_hex(fg), utils.convert_to_hex(bg)
end

---@return phantasia.Theme
function M.get()
	local normal = vim.api.nvim_get_hl(0, { name = "Normal", link = false })
	local selection_fg, selection_bg = selection(normal)
	local groups = vim.empty_dict()

	for key, name in pairs(COLOR_GROUPS) do
		groups[key] = get_fg(name) or vim.NIL
	end

	return {
		background = vim.o.background,
		fg = utils.convert_to_hex(normal.fg) or vim.NIL,
		bg = utils.convert_to_hex(normal.bg) or vim.NIL,
		selection_fg = selection_fg or vim.NIL,
		selection_bg = selection_bg or vim.NIL,
		groups = groups,
	}
end

return M
