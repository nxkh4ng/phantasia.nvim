-- Make plugin itself available.
vim.cmd([[let &rtp.=','.getcwd()]])

-- Only configure mini.test in headless runs.
if #vim.api.nvim_list_uis() == 0 then
	vim.cmd("set rtp+=deps/mini.test")
	require("mini.test").setup()
end
