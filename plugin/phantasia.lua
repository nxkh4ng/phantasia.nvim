local subcommands = {
	start = function()
		require("phantasia").start()
	end,
	stop = function()
		require("phantasia").stop()
	end,
}

vim.api.nvim_create_user_command("Phantasia", function(opts)
	local subcommand_key = opts.fargs[1]
	local subcommand = subcommands[subcommand_key]
	if not subcommand then
		require("phantasia.utils").notify(
			"usage, Phantasia start or Phantasia stop",
			vim.log.levels.WARN
		)
		return
	end
	subcommand()
end, {
	nargs = "?",
	desc = "Control phantasia preview",
	complete = function(arg_lead)
		local matches = {}
		for name in pairs(subcommands) do
			if vim.startswith(name, arg_lead) then
				table.insert(matches, name)
			end
		end
		table.sort(matches)
		return matches
	end,
})
