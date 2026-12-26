local MiniTest = require("mini.test")
local new_set = MiniTest.new_set
local eq = MiniTest.expect.equality

local config = require("phantasia.config")

local T = new_set({
	hooks = {
		pre_case = function()
			config.setup({})
		end,
	},
})

T["default config"] = function()
	eq(config.get().port, 0)
end

T["accepts valid port"] = function()
	eq(config.setup({ port = 8080 }), true)
	eq(config.get().port, 8080)
end

T["accepts port boundaries"] = function()
	eq(config.setup({ port = 0 }), true)
	eq(config.get().port, 0)

	eq(config.setup({ port = 65535 }), true)
	eq(config.get().port, 65535)
end

T["rejects invalid config"] = function()
	---@type { opts: any, err: string }[]
	local cases = {
		{
			opts = "not a table",
			err = "configuration must be a table",
		},
		{
			opts = { port = "8080" },
			err = "invalid port, must be an integer from 0 to 65535",
		},
		{
			opts = { port = -1 },
			err = "invalid port, must be an integer from 0 to 65535",
		},
		{
			opts = { port = 65536 },
			err = "invalid port, must be an integer from 0 to 65535",
		},
		{
			opts = { port = 1.5 },
			err = "invalid port, must be an integer from 0 to 65535",
		},
		{
			opts = { port = true },
			err = "invalid port, must be an integer from 0 to 65535",
		},
		{
			opts = { prot = 8080 },
			err = 'unknown configuration option "prot"',
		},
	}

	for _, case in ipairs(cases) do
		local ok, err = config.setup(case.opts)
		eq(ok, false)
		eq(err, case.err)
	end
end

T["keeps previous config on error"] = function()
	eq(config.setup({ port = 8080 }), true)

	local ok, err = config.setup({ port = -1 })
	eq(ok, false)
	eq(err, "invalid port, must be an integer from 0 to 65535")
	eq(config.get().port, 8080)
end

T["get returns a copy"] = function()
	eq(config.setup({ port = 8080 }), true)

	local current = config.get()
	current.port = 9999
	eq(config.get().port, 8080)
end

T["sanitizes unknown option names"] = function()
	local ok, err = config.setup({ ["a:b"] = 1 })
	eq(ok, false)
	eq(err, 'unknown configuration option "a,b"')
end

T["public setup notifies with prefix and no colon"] = function()
	local phantasia = require("phantasia")
	local original_notify = vim.notify
	MiniTest.finally(function()
		vim.notify = original_notify
	end)

	local notes = {}
	---@diagnostic disable-next-line: duplicate-set-field
	vim.notify = function(msg, level)
		table.insert(notes, { msg = msg, level = level })
	end

	local ok = phantasia.setup({ port = "bad" })

	eq(ok, false)
	eq(#notes, 1)
	eq(notes[1].msg, "[phantasia] invalid port, must be an integer from 0 to 65535")
	eq(notes[1].level, vim.log.levels.ERROR)

	local _, colon_count = notes[1].msg:gsub(":", "")
	eq(colon_count, 0)
end

return T
