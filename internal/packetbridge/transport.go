package packetbridge

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Nwflower/reims-go/internal/networkmsg"
)

// RequireUnixEndpoint 禁止通过 TCP 恢复旧通道，包括同时残留路径和端口的混合配置。
func RequireUnixEndpoint(socketPath string, legacyPort int) error {
	if strings.TrimSpace(socketPath) == "" || legacyPort != 0 {
		return networkmsg.Error("legacy_transport", nil)
	}
	return nil
}

func RemoveStaleSocket(socketPath string) error {
	if !filepath.IsAbs(socketPath) {
		return networkmsg.Error("legacy_transport", nil)
	}
	fi, err := os.Lstat(socketPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Mode().IsRegular() || fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return networkmsg.Error("legacy_transport", fmt.Errorf("%s is not a socket", socketPath))
	}
	return os.Remove(socketPath)
}
