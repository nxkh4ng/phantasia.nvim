local uv = vim.uv or vim.loop
local hrtime = uv.hrtime

local DEFAULT_ITERATIONS = 200
local DEFAULT_WARMUP = 20

---@class phantasia.BenchScenario
---@field name string
---@field setup? fun(ctx: any)
---@field run fun(ctx: any)
---@field teardown? fun(ctx: any)
---@field iterations? integer
---@field warmup? integer

---@param samples number[]
---@param elapsed_ms number
---@param iterations integer
---@return table
local function summarize(samples, elapsed_ms, iterations)
	table.sort(samples)
	local count = #samples
	local median
	if count % 2 == 0 then
		median = (samples[count / 2] + samples[count / 2 + 1]) / 2
	else
		median = samples[(count + 1) / 2]
	end
	local p95 = samples[math.max(1, math.ceil(count * 0.95))]
	local max = samples[count]
	local ops = elapsed_ms > 0 and iterations / (elapsed_ms / 1000) or 0
	return {
		median = median or 0,
		p95 = p95 or 0,
		max = max or 0,
		ops = ops,
	}
end

---@param scenario phantasia.BenchScenario
---@return table? result
---@return string? err
local function run_scenario(scenario)
	local ctx = {}
	local iterations = scenario.iterations or DEFAULT_ITERATIONS
	local warmup = scenario.warmup or DEFAULT_WARMUP
	local samples = {}
	local elapsed_ms = 0

	local function measure()
		if iterations <= 0 then
			error("iterations must be positive")
		end
		if scenario.setup then
			scenario.setup(ctx)
		end
		for _ = 1, math.max(0, warmup) do
			scenario.run(ctx)
		end
		collectgarbage("collect")
		local started = hrtime()
		for i = 1, iterations do
			local t0 = hrtime()
			scenario.run(ctx)
			samples[i] = (hrtime() - t0) / 1e6
		end
		elapsed_ms = (hrtime() - started) / 1e6
	end

	local ok, err = xpcall(measure, debug.traceback)
	local teardown_ok, teardown_err = xpcall(function()
		if scenario.teardown then
			scenario.teardown(ctx)
		end
	end, debug.traceback)

	if not ok then
		return nil, ("scenario %s failed: %s"):format(scenario.name, tostring(err))
	end
	if not teardown_ok then
		return nil, ("scenario %s teardown failed: %s"):format(scenario.name, tostring(teardown_err))
	end
	return summarize(samples, elapsed_ms, iterations), nil
end

---@return phantasia.BenchScenario
local function theme_scenario()
	return {
		name = "theme.get",
		iterations = 2000,
		warmup = 100,
		setup = function(ctx)
			require("phantasia.config").setup({})
			ctx.theme = require("phantasia.theme")
		end,
		run = function(ctx)
			ctx.theme.get()
		end,
		teardown = function(ctx)
			ctx.theme = nil
		end,
	}
end

---@return phantasia.BenchScenario
local function config_scenario()
	return {
		name = "config.get",
		iterations = 10000,
		warmup = 100,
		setup = function(ctx)
			local config = require("phantasia.config")
			config.setup({ port = 0 })
			ctx.config = config
		end,
		run = function(ctx)
			ctx.config.get()
		end,
		teardown = function(ctx)
			ctx.config = nil
		end,
	}
end

---@param line_count integer
---@return string
local function make_markdown(line_count)
	local lines = {}
	for i = 1, line_count do
		lines[i] = ("## Heading %d\n\nParagraph *%d* with `code`."):format(i, i)
	end
	return table.concat(lines, "\n")
end

---@param label string
---@param line_count integer
---@param iterations integer
---@param warmup integer
---@return phantasia.BenchScenario
local function json_scenario(label, line_count, iterations, warmup)
	return {
		name = "json.encode." .. label,
		iterations = iterations,
		warmup = warmup,
		setup = function(ctx)
			ctx.record = {
				event = "content",
				buf = 1,
				path = "/tmp/phantasia-bench.md",
				content = make_markdown(line_count),
			}
		end,
		run = function(ctx)
			vim.json.encode(ctx.record)
		end,
		teardown = function(ctx)
			ctx.record = nil
		end,
	}
end

---@param ctx any
---@param on_send? fun(msg: any)
local function start_fake_session(ctx, on_send)
	ctx.prev_process = package.loaded["phantasia.process"]
	ctx.prev_phantasia = package.loaded["phantasia"]
	ctx.utils = require("phantasia.utils")
	ctx.prev_get_binary_path = ctx.utils.get_binary_path
	ctx.prev_notify = vim.notify
	ctx.prev_buf = vim.api.nvim_get_current_buf()

	local fake = {
		running = false,
		exiting = false,
	}
	function fake.is_running()
		return fake.running or fake.exiting
	end
	function fake.is_exiting()
		return fake.exiting
	end
	function fake.start()
		fake.running = true
		return 1001
	end
	function fake.stop()
		fake.running = false
	end
	function fake.send(msg)
		if on_send then
			on_send(msg)
		end
		return true
	end

	ctx.fake = fake
	package.loaded["phantasia.process"] = fake
	package.loaded["phantasia"] = nil
	rawset(ctx.utils, "get_binary_path", function()
		return "/bin/true"
	end)
	vim.notify = function() end

	local buf = vim.api.nvim_create_buf(true, false)
	ctx.buf = buf
	vim.api.nvim_set_current_buf(buf)
	vim.bo[buf].filetype = "markdown"
	vim.api.nvim_buf_set_lines(buf, 0, -1, false, { "initial" })

	ctx.phantasia = require("phantasia")
	ctx.phantasia.start()
end

---@param ctx any
local function stop_fake_session(ctx)
	if ctx.phantasia then
		ctx.phantasia.stop()
	end
	if ctx.buf and vim.api.nvim_buf_is_valid(ctx.buf) then
		if ctx.prev_buf and vim.api.nvim_buf_is_valid(ctx.prev_buf) then
			vim.api.nvim_set_current_buf(ctx.prev_buf)
		end
		vim.api.nvim_buf_delete(ctx.buf, { force = true })
	end
	if ctx.utils then
		rawset(ctx.utils, "get_binary_path", ctx.prev_get_binary_path)
	end
	package.loaded["phantasia.process"] = ctx.prev_process
	package.loaded["phantasia"] = ctx.prev_phantasia
	vim.notify = ctx.prev_notify
end

---@return phantasia.BenchScenario
local function content_debounce_scenario()
	return {
		name = "content.debounce_event",
		iterations = 5,
		warmup = 0,
		setup = function(ctx)
			ctx.measuring = false
			ctx.send_time = nil
			ctx.tick = 0
			start_fake_session(ctx, function(msg)
				if ctx.measuring and msg.event == "content" then
					ctx.send_time = hrtime()
				end
			end)
		end,
		run = function(ctx)
			ctx.send_time = nil
			ctx.measuring = true
			ctx.tick = ctx.tick + 1
			vim.api.nvim_buf_set_lines(ctx.buf, 0, 1, false, { "line " .. ctx.tick })
			vim.api.nvim_exec_autocmds("TextChanged", { buffer = ctx.buf })
			local ok = vim.wait(1000, function()
				return ctx.send_time ~= nil
			end)
			ctx.measuring = false
			if not ok or not ctx.send_time then
				error("debounce did not send content")
			end
		end,
		teardown = function(ctx)
			ctx.measuring = false
			stop_fake_session(ctx)
		end,
	}
end

---@param label string
---@param line_count integer
---@param iterations integer
---@param warmup integer
---@return phantasia.BenchScenario
local function content_build_scenario(label, line_count, iterations, warmup)
	return {
		name = "content.build." .. label,
		iterations = iterations,
		warmup = warmup,
		setup = function(ctx)
			local lines = {}
			for i = 1, line_count do
				lines[#lines + 1] = ("## Heading %d"):format(i)
				lines[#lines + 1] = ""
				lines[#lines + 1] = ("Paragraph *%d* with `code`."):format(i)
			end
			local buf = vim.api.nvim_create_buf(false, true)
			ctx.buf = buf
			vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
		end,
		run = function(ctx)
			local lines = vim.api.nvim_buf_get_lines(ctx.buf, 0, -1, false)
			return table.concat(lines, "\n")
		end,
		teardown = function(ctx)
			if ctx.buf and vim.api.nvim_buf_is_valid(ctx.buf) then
				vim.api.nvim_buf_delete(ctx.buf, { force = true })
			end
		end,
	}
end

---@return phantasia.BenchScenario
local function cursor_dedupe_scenario()
	return {
		name = "cursor.dedupe_event",
		iterations = 10000,
		warmup = 100,
		setup = function(ctx)
			start_fake_session(ctx)
		end,
		run = function(ctx)
			vim.api.nvim_exec_autocmds("CursorMoved", { buffer = ctx.buf })
		end,
		teardown = function(ctx)
			stop_fake_session(ctx)
		end,
	}
end

local scenarios = {
	theme_scenario(),
	config_scenario(),
	json_scenario("1k", 1000, 100, 20),
	json_scenario("10k", 10000, 20, 5),
	json_scenario("50k", 50000, 5, 2),
	content_debounce_scenario(),
	content_build_scenario("1k", 1000, 100, 20),
	content_build_scenario("10k", 10000, 20, 5),
	content_build_scenario("50k", 50000, 5, 2),
	cursor_dedupe_scenario(),
}

local function fail(message)
	io.stderr:write(message .. "\n")
	io.stderr:flush()
	os.exit(1)
end

local function print_header()
	local version = vim.version()
	local jit_lib = rawget(_G, "jit")
	local jit_text = jit_lib and jit_lib.version or "PUC Lua"
	local platform = jit_lib and (jit_lib.os .. "/" .. jit_lib.arch) or "unknown"
	print(
		("nvim=%d.%d.%d jit=%s %s"):format(
			version.major,
			version.minor,
			version.patch,
			jit_text,
			platform
		)
	)
	print(
		("%-26s %8s %12s %10s %10s %12s"):format(
			"scenario",
			"iters",
			"median_ms",
			"p95_ms",
			"max_ms",
			"ops/s"
		)
	)
end

local function main()
	print_header()
	for _, scenario in ipairs(scenarios) do
		local result, err = run_scenario(scenario)
		if not result then
			fail(err or ("scenario " .. scenario.name .. " failed"))
			return
		end
		local iterations = scenario.iterations or DEFAULT_ITERATIONS
		io.write(
			("%-26s %8d %12.3f %10.3f %10.3f %12.1f\n"):format(
				scenario.name,
				iterations,
				result.median,
				result.p95,
				result.max,
				result.ops
			)
		)
	end
	io.stdout:flush()
end

local ok, err = xpcall(main, debug.traceback)
if not ok then
	fail(tostring(err))
end
