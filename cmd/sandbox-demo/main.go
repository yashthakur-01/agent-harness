package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

func main() {

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// var sb sandbox.Sandbox = sandbox.NewDockerSandbox(sandbox.Config{
	// 	Image:    "alpine:latest",
	// 	MemoryMB: 512,
	// })

	sb, err := sandbox.NewK8sSandbox(sandbox.Config{
		Image:    "alpine:latest",
		MemoryMB: 256,
	})
	if err != nil {
		log.Fatalf("NewK8sSandbox failed: %v", err)
	}

	fmt.Println("createing sandbox")

	err = sb.Create(ctx)

	if err != nil {
		log.Fatalf("error occured creating sandbox: %v", err)
	}

	defer func() {
		fmt.Println("deleting sandbox")
		if err := sb.Destroy(context.Background()); err != nil {
			log.Printf("destroy failed: %v", err)
		}
	}()

	fmt.Println("writing command in the sandbox")

	res, err := sb.Exec(ctx, []string{"sh", "-c", "echo 'hello from inside docker' > /tmp/test.txt"})

	if err != nil {
		log.Fatalf("exec 1 failed: %v", err)
	}
	fmt.Printf("ExitCode=%d \n", res.ExitCode)

	fmt.Println("3. Reading that file back...")
	res, err = sb.Exec(ctx, []string{"cat", "/tmp/test.txt"})
	if err != nil {
		log.Fatalf("Exec 2 failed: %v", err)
	}
	fmt.Printf("   ExitCode=%d | Stdout=%q\n", res.ExitCode, res.Stdout)
}
