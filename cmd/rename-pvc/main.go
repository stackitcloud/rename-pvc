package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	rename "github.com/stackitcloud/rename-pvc/pkg/renamepvc"
	"k8s.io/cli-runtime/pkg/genericiooptions"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	ctx, ctxCancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer ctxCancel()

	root := rename.NewCmdRenamePVC(genericiooptions.IOStreams{In: os.Stdin, Out: os.Stdout, ErrOut: os.Stderr})
	return root.ExecuteContext(ctx)
}
