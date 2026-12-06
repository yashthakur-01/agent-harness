package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Switch between Docker and K8s by swapping this constructor:
	sb, err := sandbox.NewK8sSandbox(sandbox.Config{
		Image:    "agent-sandbox:v1",
		MemoryMB: 512,
	})
	if err != nil {
		log.Fatalf("NewK8sSandbox failed: %v", err)
	}

	fmt.Println("1. Creating sandbox...")
	if err := sb.Create(ctx); err != nil {
		log.Fatalf("Create failed: %v", err)
	}
	defer func() {
		fmt.Println("8. Destroying sandbox...")
		if err := sb.Destroy(context.Background()); err != nil {
			log.Printf("Destroy failed: %v", err)
		}
	}()

	mgr := sandbox.NewSandboxManager(sb)

	repoURL := "https://github.com/yashthakur-01/AMIEDD"
	fmt.Printf("2. Cloning %s into /workspace...\n", repoURL)
	if err := mgr.CloneRepository(ctx, repoURL, ""); err != nil {
		log.Fatalf("CloneRepository failed: %v", err)
	}

	fmt.Println("3. Getting file tree...")
	tree, err := mgr.GetFileTree(ctx)
	if err != nil {
		log.Fatalf("GetFileTree failed: %v", err)
	}
	fmt.Println(tree)

	fmt.Println("4. Listing files...")
	files, err := mgr.ListFiles(ctx, ".")
	if err != nil {
		log.Fatalf("ListFiles failed: %v", err)
	}
	fmt.Println(files)

	fmt.Println("5. Searching for 'blood' in codebase...")
	matches, err := mgr.SearchCode(ctx, "blood")
	if err != nil {
		log.Fatalf("SearchCode failed: %v", err)
	}
	fmt.Println(matches)

	fmt.Println("6. Reading README.md (if present)...")
	if readme, err := mgr.ReadFile(ctx, "README.md"); err != nil {
		fmt.Printf("   Could not read README.md: %v\n", err)
	} else {
		fmt.Println(readme)
	}

	fmt.Println("7. Applying a sample patch and checking git diff...")
	samplePatch := `--- /dev/null
+++ b/SANDBOX_TEST.md
@@ -0,0 +1 @@
+Edited inside autonomous sandbox
`
	if err := mgr.ApplyPatch(ctx, samplePatch); err != nil {
		log.Fatalf("ApplyPatch failed: %v", err)
	}

	diff, err := mgr.GetGitDiff(ctx)
	if err != nil {
		log.Fatalf("GetGitDiff failed: %v", err)
	}
	fmt.Printf("Git Diff:\n%s\n", diff)
}
