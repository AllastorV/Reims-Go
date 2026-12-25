package reims

import (
	"slices"
	"testing"
)

func isolationCodes(t *testing.T, command string) ([]string, IsolationReport) {
	t.Helper()
	rep, err := CheckIsolation(command)
	if err != nil {
		t.Fatal(err)
	}
	codes := []string{}
	for _, issue := range rep.Issues {
		codes = append(codes, issue.Code)
	}
	return codes, rep
}

func TestCheckIsolationAcceptsRestrictedLoopbackSSH(t *testing.T) {
	base := "qemu -netdev user,id=net0,ipv6=off,hostfwd=tcp:127.0.0.1:2326-:22 -device virtio-net-pci,netdev=net0 "
	for _, command := range []string{
		base + "-set netdev.net0.restrict=on",
		base + "-set netdev.net0.restrict=on -serial file:C:/vms/a/serial.log -monitor none -serial none",
		"qemu -netdev user,id=net0,ipv6=off,restrict=on,hostfwd=tcp:127.0.0.1:2326-:22 -device virtio-net-pci,netdev=net0",
	} {
		codes, rep := isolationCodes(t, command)
		if !rep.Isolated || len(codes) != 0 || !slices.Equal(rep.SSHPorts, []int{2326}) {
			t.Fatalf("%q: report %+v", command, rep)
		}
	}
}

func TestCheckIsolationRejectsLeaks(t *testing.T) {
	restricted := " -set netdev.net0.restrict=on"
	for command, want := range map[string]string{
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22":                                                       "not_restricted",
		"qemu -netdev user,id=net0,hostfwd=tcp::2326-:22" + restricted:                                                   "hostfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:0.0.0.0:2326-:22" + restricted:                                            "hostfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:5900" + restricted:                                        "hostfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22,guestfwd=tcp:10.0.2.100:80-cmd:nc" + restricted:        "guestfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22,smb=C:\\share" + restricted:                            "netdev_service",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -netdev user,id=rgx-aaaaaaaaaaaaaaaa" + restricted:     "extra_netdev",
		"qemu -netdev stream,id=net0,server=off" + restricted:                                                            "netdev_not_user",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -fsdev local,id=f" + restricted:                        "shared_fs",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device virtio-9p-pci,fsdev=f" + restricted:            "shared_fs",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device usb-host,vendorid=1" + restricted:              "passthrough",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device virtserialport,chardev=c" + restricted:         "guest_channel",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -chardev socket,id=reimstools-out,path=x" + restricted: "guest_tools_channel",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -object filter-dump,id=d,netdev=net0" + restricted:     "net_filter",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -nic user" + restricted:                                "legacy_nic",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -set netdev.net0.restrict=off":                         "netdev_override",
		"qemu -netdev user,id=net0" + restricted:                                                                         "no_ssh_forward",
		"qemu -nic none":                                                                                                 "no_network",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 --set netdev.net0.restrict=off" + restricted:           "netdev_override",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -set=netdev.net0.restrict=off" + restricted:            "netdev_override",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 --netdev user,id=x" + restricted:                       "extra_netdev",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -serial tcp:127.0.0.1:4444" + restricted:               "host_char_channel",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -readconfig x.cfg" + restricted:                        "opaque_option",
	} {
		codes, rep := isolationCodes(t, command)
		if rep.Isolated || !slices.Contains(codes, want) {
			t.Fatalf("%q: want %s, got %v", command, want, codes)
		}
	}
}

func TestIsolationArgsSurviveNetworkRebuild(t *testing.T) {
	extra := "-netdev user,id=net0,ipv6=off -device virtio-net-pci,netdev=net0 -set netdev.net0.restrict=on -m 8G"
	out, err := BuildNetworkExtra(extra, "off")
	if err != nil {
		t.Fatal(err)
	}
	if !HasIsolationArgs(out) {
		t.Fatalf("restriction dropped: %q", out)
	}
	if stripped := StripIsolationArgs(out); HasIsolationArgs(stripped) || stripped != "-m 8G" {
		t.Fatalf("strip = %q", stripped)
	}
}
