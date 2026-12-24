package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerTools attaches every sandbox tool schema and its handler to the MCP server.
// Each workspace tool requires `sandbox_id` so multiple agents can share one /mcp/sandbox
// endpoint concurrently without colliding.
func registerTools(s *server.MCPServer, h *SandboxMCPHandler) {
	s.AddTool(
		mcp.NewTool("create_sandbox",
			mcp.WithDescription("Create an isolated Docker or Kubernetes sandbox and optionally clone a Git repository."),
			mcp.WithString("repo_url", mcp.Description("Git repository URL to clone into /workspace")),
			mcp.WithString("branch", mcp.Description("Branch to clone (optional)")),
			mcp.WithString("provider", mcp.Description("Sandbox runtime: 'docker' (default) or 'k8s'")),
			mcp.WithString("image", mcp.Description("Container image override (optional)")),
			mcp.WithNumber("memory_mb", mcp.Description("Memory limit in MB (optional, min 64)")),
		),
		h.CreateSandbox,
	)

	s.AddTool(
		mcp.NewTool("destroy_sandbox",
			mcp.WithDescription("Destroy a running sandbox and remove its container/pod."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox to destroy")),
		),
		h.DestroySandbox,
	)

	s.AddTool(
		mcp.NewTool("get_file_tree",
			mcp.WithDescription("Return the directory tree of /workspace inside the sandbox."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
		),
		h.GetFileTree,
	)

	s.AddTool(
		mcp.NewTool("list_files",
			mcp.WithDescription("List files in a directory inside /workspace."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
			mcp.WithString("dir", mcp.Description("Relative directory path inside /workspace (defaults to '.')")),
		),
		h.ListFiles,
	)

	s.AddTool(
		mcp.NewTool("read_file",
			mcp.WithDescription("Read the full contents of a file inside /workspace."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Relative file path inside /workspace")),
		),
		h.ReadFile,
	)

	s.AddTool(
		mcp.NewTool("search_code",
			mcp.WithDescription("Search repository code in /workspace using ripgrep."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
			mcp.WithString("query", mcp.Required(), mcp.Description("Text or regex pattern to search for")),
		),
		h.SearchCode,
	)

	s.AddTool(
		mcp.NewTool("apply_patch",
			mcp.WithDescription("Apply a unified git diff patch to /workspace inside the sandbox."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
			mcp.WithString("patch", mcp.Required(), mcp.Description("Unified diff patch content")),
		),
		h.ApplyPatch,
	)

	s.AddTool(
		mcp.NewTool("run_tests",
			mcp.WithDescription("Execute a test or build command inside /workspace and return stdout, stderr, and exit_code."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
			mcp.WithString("command", mcp.Required(), mcp.Description("Shell command to run (e.g. 'pytest', 'go test ./...')")),
		),
		h.RunTests,
	)

	s.AddTool(
		mcp.NewTool("get_git_diff",
			mcp.WithDescription("Return the current git diff of /workspace (including newly added files)."),
			mcp.WithString("sandbox_id", mcp.Required(), mcp.Description("ID of the sandbox")),
		),
		h.GetGitDiff,
	)
}
