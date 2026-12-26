vim.api.nvim_create_user_command("Phantasia", function()
	require("phantasia").start()
end, { desc = "Start phantasia preview" })

vim.api.nvim_create_user_command("PhantasiaStop", function()
	require("phantasia").stop()
end, { desc = "Stop phantasia preview" })
