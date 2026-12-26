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

T["command exists without loading phantasia module"] = function()
	eq(child.lua_get([[vim.fn.exists(":Phantasia")]]), 2)
	eq(child.lua_get([[vim.fn.exists(":PhantasiaStop")]]), 0)
	eq(child.lua_get([[package.loaded["phantasia"] == nil]]), true)
end

T["command with no subcommand notifies usage"] = function()
	child.lua([[
		_G.test_notes = {}
		vim.notify = function(msg, level)
			table.insert(_G.test_notes, { msg = msg, level = level })
		end
	]])

	child.cmd("Phantasia")

	eq(child.lua_get([[#_G.test_notes]]), 1)
	eq(
		child.lua_get([[_G.test_notes[1].msg]]),
		"[phantasia] usage, Phantasia start or Phantasia stop"
	)
	eq(child.lua_get([[package.loaded["phantasia"] == nil]]), true)
end

T["command completion suggests subcommands"] = function()
	eq(child.lua_get([[vim.fn.getcompletion("Phantasia ", "cmdline")]]), { "start", "stop" })
	eq(child.lua_get([[vim.fn.getcompletion("Phantasia sto", "cmdline")]]), { "stop" })
end

T["invoking command loads module lazily"] = function()
	child.lua([[
		_G.test_notes = {}
		vim.notify = function(msg, level)
			table.insert(_G.test_notes, { msg = msg, level = level })
		end
	]])

	eq(child.lua_get([[package.loaded["phantasia"] == nil]]), true)

	child.cmd("Phantasia start")

	eq(child.lua_get([[package.loaded["phantasia"] ~= nil]]), true)
	eq(child.lua_get([[_G.test_notes[1].msg]]), "[phantasia] preview requires a Markdown buffer")
end

T["Phantasia stop loads module and reports not running"] = function()
	child.lua([[
		_G.test_notes = {}
		vim.notify = function(msg, level)
			table.insert(_G.test_notes, { msg = msg, level = level })
		end
	]])

	child.cmd("Phantasia stop")

	eq(child.lua_get([[package.loaded["phantasia"] ~= nil]]), true)
	eq(child.lua_get([[_G.test_notes[1].msg]]), "[phantasia] preview is not running")
	eq(child.lua_get([[_G.test_notes[1].level]]), child.lua_get([[vim.log.levels.WARN]]))
end

T["sourcing plugin file keeps existing config"] = function()
	child.lua([[require("phantasia").setup({ port = 8080 })]])
	eq(child.lua_get([[require("phantasia.config").get().port]]), 8080)

	child.cmd("runtime plugin/phantasia.lua")

	eq(child.lua_get([[require("phantasia.config").get().port]]), 8080)
	eq(child.lua_get([[vim.fn.exists(":Phantasia")]]), 2)
end

T["setup in init persists after plugin scripts load"] = function()
	local init = vim.fn.tempname() .. ".lua"
	vim.fn.writefile({
		"vim.opt.rtp:append(" .. vim.inspect(vim.fn.getcwd()) .. ")",
		"assert(require('phantasia').setup({ port = 8080 }))",
	}, init)
	MiniTest.finally(function()
		vim.fn.delete(init)
	end)

	child.restart({ "-u", init })

	eq(child.lua_get([[require("phantasia.config").get().port]]), 8080)
	eq(child.lua_get([[vim.fn.exists(":Phantasia")]]), 2)
end

return T
