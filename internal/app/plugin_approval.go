package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Nwflower/reims-go/internal/plugin"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var errHighRiskNotConfirmed = errors.New("high-risk permission approval was not confirmed")

func (a *App) confirmHighRiskDialog(title, message string) (bool, error) {
	if a.ctx == nil {
		return false, errors.New("high-risk approval needs the desktop window")
	}
	answer, err := wailsRuntime.MessageDialog(a.ctx, wailsRuntime.MessageDialogOptions{
		Type:          wailsRuntime.QuestionDialog,
		Title:         title,
		Message:       message,
		Buttons:       []string{"Yes", "No"},
		DefaultButton: "No",
		CancelButton:  "No",
	})
	if err != nil {
		return false, err
	}
	return answer == "Yes", nil
}

func (a *App) confirmHighRiskApproval(mgr *plugin.Manager, id string) error {
	info, ok := mgr.Registry().Info(id)
	if !ok {
		return fmt.Errorf("plugin %q not found", id)
	}
	names := []string{}
	for _, p := range info.Permissions {
		if p.Level == plugin.PermHigh {
			names = append(names, p.Name)
		}
	}
	if len(names) == 0 {
		for _, p := range info.Permissions {
			names = append(names, p.Name)
		}
	}
	message := fmt.Sprintf("Plugin %s (%s, %s) asks for:\n\n%s\n\nA native plugin runs with your full Windows account. Allow?", id, info.Source, info.Trust, strings.Join(names, "\n"))
	ok, err := a.confirmHighRiskDialog("Approve plugin permissions", message)
	if err != nil {
		return err
	}
	if !ok {
		return errHighRiskNotConfirmed
	}
	return nil
}
