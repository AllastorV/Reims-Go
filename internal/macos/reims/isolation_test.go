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
		base + "-set netdev.net0.restrict=on -nodefaults -machine q35 -m 8G -smp 4 -cpu host -accel whpx -display gtk -audiodev dsound,id=snd0 -device virtio-net-pci,netdev=net0 -drive id=d,if=none,file=C:/vms/a/disk.qcow2 -device nvme,drive=d -qmp unix:C:/vms/a/qmp.sock,server=on,wait=off -pidfile C:/vms/a/qemu.pid",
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
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22":                                                         "not_restricted",
		"qemu -netdev user,id=net0,hostfwd=tcp::2326-:22" + restricted:                                                     "hostfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:0.0.0.0:2326-:22" + restricted:                                              "hostfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:5900" + restricted:                                          "hostfwd",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22,guestfwd=tcp:10.0.2.100:80-cmd:nc" + restricted:          "netdev_option",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22,smb=C:\\share" + restricted:                              "netdev_option",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -netdev user,id=rgx-aaaaaaaaaaaaaaaa" + restricted:       "extra_netdev",
		"qemu -netdev stream,id=net0,server=off" + restricted:                                                              "netdev_not_user",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -fsdev local,id=f" + restricted:                          "unknown_option",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device virtio-9p-pci,fsdev=f" + restricted:              "device",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device usb-host,vendorid=1" + restricted:                "device",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device virtserialport,chardev=c" + restricted:           "device",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -chardev socket,id=reimstools-out,path=x" + restricted:   "guest_tools_channel",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -object filter-dump,id=d,netdev=net0" + restricted:       "object",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -nic user" + restricted:                                  "legacy_nic",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -set netdev.net0.restrict=off":                           "set_override",
		"qemu -netdev user,id=net0" + restricted:                                                                           "no_ssh_forward",
		"qemu -nic none":                                                                                                   "no_network",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 --set netdev.net0.restrict=off" + restricted:             "set_override",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -set=netdev.net0.restrict=off" + restricted:              "set_override",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 --netdev user,id=x" + restricted:                         "extra_netdev",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -serial tcp:127.0.0.1:4444" + restricted:                 "host_char_channel",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -readconfig x.cfg" + restricted:                          "unknown_option",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -vnc 0.0.0.0:0" + restricted:                             "unknown_option",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -display vnc=:0" + restricted:                            "display",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -audiodev wav,id=a,path=x.wav" + restricted:              "audiodev",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device vhost-vsock-pci,guest-cid=3" + restricted:        "device",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device driver=usb-host,vendorid=1" + restricted:         "device",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device pci-serial,chardev=c" + restricted:               "device_chardev",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -device {\"driver\":\"usb-host\"}" + restricted:          "json_option",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -object qom-type=filter-mirror,netdev=net0" + restricted: "object",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -drive file=fat:rw:C:/x,if=none" + restricted:            "drive_source",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -blockdev driver=nbd,node-name=n" + restricted:           "drive_driver",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -chardev socket,id=c,host=127.0.0.1,port=1" + restricted: "chardev",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -qmp tcp:127.0.0.1:4444" + restricted:                    "host_char_channel",
		"qemu -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2326-:22 -global isa-serial.chardev=c" + restricted:               "global_channel",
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
	for _, form := range []string{"--set netdev.net0.restrict=on", "-set=netdev.net0.restrict=on"} {
		if !HasIsolationArgs(form) {
			t.Fatalf("%q not detected", form)
		}
	}
}
