local MiniTest = require("mini.test")
local new_set = MiniTest.new_set
local eq = MiniTest.expect.equality

local child = MiniTest.new_child_neovim()

local function setup_fake_process()
	child.lua([[
		local fake = {
			running = false,
			exiting = false,
			starts = 0,
			sends = {},
			exits = {},
		}

		function fake.is_running()
			return fake.running or fake.exiting
		end

		function fake.is_exiting()
			return fake.exiting
		end

		function fake.start(opts)
			fake.running = true
			fake.starts = fake.starts + 1
			fake.exits[fake.starts] = opts.on_exit
			return 1000 + fake.starts
		end

		function fake.stop()
			fake.running = false
		end

		function fake.send(msg)
			table.insert(fake.sends, msg)
			return true
		end

		package.loaded["phantasia.process"] = fake
		local utils = require("phantasia.utils")
		utils.get_binary_path = function()
			return "/bin/true"
		end
		_G.fake_process = fake
		_G.phantasia = require("phantasia")
	]])
end

local T = new_set({
	hooks = {
		pre_case = function()
			child.restart({ "-u", "scripts/minimal_init.lua" })
		end,
		post_once = child.stop,
	},
})

T["stale exit callback does not clean newer session"] = function()
	setup_fake_process()
	child.lua([[
		vim.bo.filetype = "markdown"
		phantasia.start()
	]])
	eq(child.lua_get([[fake_process.starts]]), 1)

	child.lua([[
		fake_process.running = false
		phantasia.start()
	]])
	eq(child.lua_get([[fake_process.starts]]), 2)

	local autocmds_before = child.lua_get([[
		#vim.api.nvim_get_autocmds({ group = "phantasia" })
	]])
	eq(autocmds_before > 0, true)

	child.lua([[
		_G.notes = {}
		vim.notify = function(msg)
			table.insert(_G.notes, msg)
		end
		fake_process.exits[1](1, 0)
	]])

	eq(child.lua_get([[#_G.notes]]), 0)
	eq(child.lua_get([[#vim.api.nvim_get_autocmds({ group = "phantasia" })]]), autocmds_before)
end

T["debounce sends content of buffer captured at event time"] = function()
	setup_fake_process()
	child.lua([[
		vim.bo.filetype = "markdown"
		_G.buf_a = vim.api.nvim_get_current_buf()
		vim.api.nvim_buf_set_lines(_G.buf_a, 0, -1, false, { "alpha" })
		phantasia.start()
		fake_process.sends = {}
	]])
	local buf_a = child.lua_get([[_G.buf_a]])

	child.lua([[
		_G.buf_b = vim.api.nvim_create_buf(true, false)
		vim.bo[_G.buf_b].filetype = "markdown"
	]])
	local buf_b = child.lua_get([[_G.buf_b]])

	child.lua([[
		vim.api.nvim_buf_set_lines(_G.buf_a, 0, -1, false, { "alpha changed" })
		vim.api.nvim_exec_autocmds("TextChanged", { buffer = _G.buf_a })
		vim.cmd("noautocmd buffer " .. _G.buf_b)
		vim.wait(150, function()
			return #fake_process.sends > 0
		end)
	]])

	local content_sends = {}
	for _, send in ipairs(child.lua_get([[fake_process.sends]])) do
		if send.event == "content" then
			table.insert(content_sends, send)
		end
	end

	eq(#content_sends, 1)
	eq(content_sends[1].buf, buf_a)
	eq(content_sends[1].content, "alpha changed")
	eq(child.lua_get([[vim.api.nvim_get_current_buf()]]), buf_b)
end

T["stop reports already stopping"] = function()
	setup_fake_process()
	child.lua([[
		vim.bo.filetype = "markdown"
		phantasia.start()
		_G.notes = {}
		vim.notify = function(msg, level)
			table.insert(_G.notes, { msg = msg, level = level })
		end
		phantasia.stop()
		phantasia.stop()
	]])

	eq(child.lua_get([[#_G.notes]]), 1)
	eq(child.lua_get([[_G.notes[1].msg]]), "[phantasia] preview is already stopping")
	eq(child.lua_get([[_G.notes[1].level]]), child.lua_get([[vim.log.levels.WARN]]))
end

T["start reports stopping while exiting"] = function()
	setup_fake_process()
	child.lua([[
		vim.bo.filetype = "markdown"
		phantasia.start()
		fake_process.exiting = true
		_G.notes = {}
		vim.notify = function(msg, level)
			table.insert(_G.notes, { msg = msg, level = level })
		end
		phantasia.start()
	]])

	eq(child.lua_get([[#_G.notes]]), 1)
	eq(child.lua_get([[_G.notes[1].msg]]), "[phantasia] preview is stopping")
	eq(child.lua_get([[_G.notes[1].level]]), child.lua_get([[vim.log.levels.WARN]]))
	eq(child.lua_get([[fake_process.starts]]), 1)
end

T["unexpected exit notifies at error level"] = function()
	setup_fake_process()
	child.lua([[
		vim.bo.filetype = "markdown"
		phantasia.start()
		_G.notes = {}
		vim.notify = function(msg, level)
			table.insert(_G.notes, { msg = msg, level = level })
		end
		fake_process.exits[1](1, 0)
	]])

	eq(child.lua_get([[#_G.notes]]), 1)
	eq(
		child.lua_get([[_G.notes[1].msg]]),
		"[phantasia] preview exited unexpectedly (code 1, signal 0)"
	)
	eq(child.lua_get([[_G.notes[1].level]]), child.lua_get([[vim.log.levels.ERROR]]))
end

T["process closes handle and blocks start while exiting"] = function()
	child.lua([[
		_G.lifecycle_result = (function()
			local process = require("phantasia.process")

			local function count_process_handles()
				local count = 0
				vim.uv.walk(function(handle)
					if handle:get_type() == "process" then
						count = count + 1
					end
				end)
				return count
			end

			local baseline = count_process_handles()
			local exited = false
			local running_during_exit = nil
			local start_ok_during_exit = nil
			local start_err_during_exit = nil

			local pid, err = process.start({
				binary = vim.v.progpath,
				args = { "--headless", "-u", "NONE", "+qa" },
				on_exit = function()
					exited = true
					running_during_exit = process.is_running()
					start_ok_during_exit, start_err_during_exit = process.start({
						binary = vim.v.progpath,
						args = { "--headless", "-u", "NONE", "+qa" },
					})
				end,
			})
			assert(pid, err)

			vim.wait(2000, function()
				return exited
			end)
			vim.wait(500, function()
				return count_process_handles() == baseline
			end)

			return {
				pid_ok = pid ~= nil,
				exited = exited,
				running_during_exit = running_during_exit,
				start_ok_during_exit = start_ok_during_exit,
				start_err_during_exit = start_err_during_exit,
				handles_after = count_process_handles(),
				baseline = baseline,
			}
		end)()
	]])
	local result = child.lua_get([[_G.lifecycle_result]])

	eq(result.pid_ok, true)
	eq(result.exited, true)
	eq(result.running_during_exit, true)
	eq(result.start_ok_during_exit, nil)
	eq(result.start_err_during_exit, "already running")
	eq(result.handles_after, result.baseline)
end

return T
