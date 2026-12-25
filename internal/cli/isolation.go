package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Nwflower/reims-go/internal/config"
	"github.com/Nwflower/reims-go/internal/i18n"
	"github.com/Nwflower/reims-go/internal/macos/reims"
	rt "github.com/Nwflower/reims-go/internal/runtime"
)

var errNotIsolated = errors.New("VM is not isolated")

func cmdVMIsolation(cfg *config.Config, loc i18n.Locale, args []string) error {
	if len(args) != 1 || args[0] == "" {
		return errors.New("usage: reims-go vm isolation <name>")
	}
	active, err := rt.ResolveActive(cfg)
	if err != nil {
		return fmt.Errorf("%s", i18n.T(loc, "err.runtime_not_installed"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := reims.NewClient(cfg, *active)
	vm, err := c.Show(ctx, args[0])
	if err != nil {
		return err
	}
	command, err := c.CommandText(ctx, vm.Name)
	if err != nil {
		return err
	}
	rep, err := reims.CheckIsolation(command)
	if err != nil {
		return err
	}
	rep.State = vm.State
	if !reims.HasIsolationArgs(vm.ExtraArgs) {
		rep.Isolated = false
		rep.Issues = append(rep.Issues, reims.IsolationIssue{Code: "not_saved", Detail: "extra args lack -set netdev.net0.restrict=on"})
	}
	if err := printJSON(rep); err != nil {
		return err
	}
	if !rep.Isolated {
		return errNotIsolated
	}
	return nil
}
