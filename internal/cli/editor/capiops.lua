-- Starts `cops lsp` in the projects of capiops: errors, completion
-- (Ctrl+Space), help (K) and jumps (gd). Made by `cops lsp nvim`.

-- A project has the directory .capiops, or the two files that `init` creates.
local function project(bufnr)
  return vim.fs.root(bufnr, function(name, path)
    return name == ".capiops"
      or (name == "hosts.yaml" and vim.uv.fs_stat(vim.fs.joinpath(path, "config.yaml")) ~= nil)
  end)
end

return {
  {
    "neovim/nvim-lspconfig",
    opts = {
      servers = {
        capiops = {
          mason = false,
          cmd = { "cops", "lsp" },
          filetypes = { "yaml" },
          root_dir = function(bufnr, on_dir)
            local dir = project(bufnr)
            if dir then
              on_dir(dir)
            end
          end,
        },
        -- The general YAML server takes tasks/*.yaml for Ansible, so it stays
        -- out of these projects. Nothing changes in the others.
        yamlls = {
          root_dir = function(bufnr, on_dir)
            if not project(bufnr) then
              on_dir(vim.fs.root(bufnr, ".git"))
            end
          end,
        },
      },
    },
  },
  {
    "saghen/blink.cmp",
    optional = true,
    opts = {
      sources = {
        providers = {
          -- The YAML snippets are for Kubernetes and only get in the way here.
          snippets = {
            enabled = function()
              return vim.bo.filetype ~= "yaml" or not project(0)
            end,
          },
        },
      },
    },
  },
}
