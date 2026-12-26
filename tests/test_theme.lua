local MiniTest = require("mini.test")
local new_set = MiniTest.new_set
local eq = MiniTest.expect.equality

local child = MiniTest.new_child_neovim()

local T = new_set({
	hooks = {
		pre_case = function()
			child.restart({ "-u", "scripts/minimal_init.lua" })
		end,
		post_once = child.stop,
	},
})

T["returns background and highlight groups"] = function()
	child.lua([[
		vim.o.background = "light"
		vim.api.nvim_set_hl(0, "@markup.heading.1.markdown", { fg = 0x112233 })
		_G.theme = require("phantasia.theme").get()
	]])

	eq(child.lua_get([[_G.theme.background]]), "light")
	eq(child.lua_get([[_G.theme.groups.h1]]), "#112233")
	eq(child.lua_get([[vim.json.encode(_G.theme.groups):sub(1, 1) == "{"]]), true)
end

T["missing highlight color is encoded as vim.NIL"] = function()
	child.lua([[
		vim.api.nvim_set_hl(0, "@markup.heading.1.markdown", {})
		_G.theme = require("phantasia.theme").get()
	]])

	eq(child.lua_get([[_G.theme.groups.h1 == vim.NIL]]), true)
end

T["reverse selection swaps foreground and background"] = function()
	child.lua([[
		vim.api.nvim_set_hl(0, "Normal", { fg = 0x112233, bg = 0x445566 })
		vim.api.nvim_set_hl(0, "Visual", { fg = 0x778899, bg = 0xaabbcc, reverse = true })
		_G.theme = require("phantasia.theme").get()
	]])

	eq(child.lua_get([[_G.theme.selection_fg]]), "#aabbcc")
	eq(child.lua_get([[_G.theme.selection_bg]]), "#778899")
end

return T
