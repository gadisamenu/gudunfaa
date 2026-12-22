// Command ctl runs operator tasks:
//
//	ctl migrate                   apply database migrations
//	ctl set-role <email> <role>   change a user's role (contributor, reviewer, admin)
//	ctl export <full|public> <file> write an export file (F25)
//	ctl import <file>             load a full export into an empty archive (F25)
package main

import (
	"fmt"
	"log/slog"
	"os"

	"hambaa/internal/app"
	"hambaa/internal/identity"
	"hambaa/migrations"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("ctl failed", "err", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ctl migrate | set-role <email> <role> | export <full|public> <file> | import <file>")
	}
	ctx, stop, cfg, pool, err := app.Bootstrap()
	defer stop()
	if err != nil {
		return err
	}
	defer pool.Close()

	switch args[0] {
	case "migrate":
		if err := migrations.Up(ctx, pool); err != nil {
			return err
		}
		slog.Info("migrations applied")
		return nil

	case "set-role":
		if len(args) != 3 {
			return fmt.Errorf("usage: ctl set-role <email> <role>")
		}
		a, err := app.New(cfg, pool, app.Options{})
		if err != nil {
			return err
		}
		if err := a.Identity.SetRole(ctx, args[1], identity.Role(args[2])); err != nil {
			return err
		}
		slog.Info("role updated", "email", args[1], "role", args[2])
		return nil

	case "export":
		if len(args) != 3 || (args[1] != "full" && args[1] != "public") {
			return fmt.Errorf("usage: ctl export <full|public> <file>")
		}
		a, err := app.New(cfg, pool, app.Options{})
		if err != nil {
			return err
		}
		f, err := os.OpenFile(args[2], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		counts, err := a.Exports.WriteExport(ctx, f, args[1])
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(args[2])
			return err
		}
		slog.Info("export written", "file", args[2], "counts", counts)
		return nil

	case "import":
		if len(args) != 2 {
			return fmt.Errorf("usage: ctl import <file>")
		}
		a, err := app.New(cfg, pool, app.Options{})
		if err != nil {
			return err
		}
		f, err := os.Open(args[1])
		if err != nil {
			return err
		}
		defer f.Close()
		counts, err := a.Exports.Import(ctx, f)
		if err != nil {
			return err
		}
		slog.Info("import finished", "counts", counts)
		return nil
	}
	return fmt.Errorf("unknown command %q", args[0])
}
