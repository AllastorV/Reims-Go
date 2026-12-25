package reims

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
)

const isolationRestrictSet = "netdev.net0.restrict=on"

func HasIsolationArgs(extra string) bool {
	args, err := ShellArgs(extra)
	if err != nil {
		return false
	}
	args = normalizeOptionArgs(args)
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-set" && args[i+1] == isolationRestrictSet {
			return true
		}
	}
	return false
}

type IsolationIssue struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type IsolationReport struct {
	Isolated bool             `json:"isolated"`
	State    string           `json:"state,omitempty"`
	SSHPorts []int            `json:"ssh_ports"`
	Issues   []IsolationIssue `json:"issues"`
}

var isolationPlainOptions = map[string]bool{
	"-usb": true, "-nodefaults": true, "-no-hpet": true, "-no-reboot": true, "-no-shutdown": true,
	"-enable-kvm": true, "-S": true, "-snapshot": true,
}

var isolationValueOptions = map[string]bool{
	"-machine": true, "-M": true, "-m": true, "-smp": true, "-cpu": true, "-accel": true, "-name": true,
	"-pidfile": true, "-msg": true, "-bios": true, "-boot": true, "-vga": true, "-smbios": true,
	"-rtc": true, "-overcommit": true, "-k": true, "-L": true, "-uuid": true, "-action": true,
	"-sandbox": true, "-loadvm": true, "-fw_cfg": true, "-device": true, "-drive": true, "-blockdev": true,
	"-object": true, "-netdev": true, "-nic": true, "-net": true, "-set": true, "-global": true,
	"-audiodev": true, "-display": true, "-serial": true, "-parallel": true, "-monitor": true,
	"-qmp": true, "-mon": true, "-chardev": true, "-debugcon": true,
}

var isolationBlockedDevices = []string{
	"usb-host", "vfio", "virtio-9p", "vhost-user", "vhost-vsock", "vhost-vdpa", "virtio-vsock", "virtserialport",
	"virtconsole", "usb-serial", "pci-serial", "isa-serial", "isa-debugcon", "usb-redir", "ivshmem", "usb-mtp",
	"ccid-card-passthru", "usb-braille", "virtio-serial", "spapr-vty", "usb-ccid", "vhost-",
}

var isolationBlockedBlockDrivers = map[string]bool{
	"nbd": true, "http": true, "https": true, "ftp": true, "ftps": true, "ssh": true, "iscsi": true,
	"gluster": true, "vvfat": true, "host_device": true, "host_cdrom": true, "nvme": true,
}

func CheckIsolation(command string) (IsolationReport, error) {
	args, err := ShellArgs(command)
	if err != nil {
		return IsolationReport{}, err
	}
	args = normalizeOptionArgs(args)
	rep := IsolationReport{SSHPorts: []int{}, Issues: []IsolationIssue{}}
	add := func(code, format string, a ...any) {
		rep.Issues = append(rep.Issues, IsolationIssue{Code: code, Detail: fmt.Sprintf(format, a...)})
	}
	restricted := false
	backends := 0
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if isolationPlainOptions[arg] {
			continue
		}
		if !isolationValueOptions[arg] {
			add("unknown_option", "%s", arg)
			continue
		}
		if i+1 >= len(args) {
			add("option_value", "%s", arg)
			break
		}
		i++
		value := args[i]
		if strings.HasPrefix(strings.TrimSpace(value), "{") {
			add("json_option", "%s", arg)
			continue
		}
		head := strings.SplitN(value, ",", 2)[0]
		switch arg {
		case "-set":
			switch {
			case value == isolationRestrictSet:
				restricted = true
			case strings.HasPrefix(value, "netdev.net0.ipv6="), strings.HasPrefix(value, "device.") && strings.HasSuffix(strings.SplitN(value, "=", 2)[0], ".mac"):
			default:
				add("set_override", "%s", value)
			}
		case "-netdev":
			backends++
			id := qemuField(value, "id")
			if id != "net0" {
				add("extra_netdev", "%s", id)
				continue
			}
			if !strings.HasPrefix(value, "user,") {
				add("netdev_not_user", "%s", head)
				continue
			}
			for _, part := range qemuFields(value) {
				key, val, _ := strings.Cut(part, "=")
				val = strings.ReplaceAll(val, "\x00", ",")
				switch key {
				case "user", "id", "ipv6", "ipv4", "net", "host", "dhcpstart", "dns", "hostname", "domainname", "dnssearch", "mfr-id", "ipv6-net", "ipv6-host", "ipv6-dns":
				case "restrict":
					restricted = restricted || val == "on" || val == "yes" || val == "true"
				case "hostfwd":
					port, ok := loopbackSSHForward(val)
					if !ok {
						add("hostfwd", "%s", val)
						continue
					}
					rep.SSHPorts = append(rep.SSHPorts, port)
				default:
					add("netdev_option", "%s", key)
				}
			}
		case "-nic", "-net":
			if value != "none" {
				add("legacy_nic", "%s", value)
			}
		case "-device":
			name := head
			if d := qemuField(value, "driver"); d != "" {
				name = d
			}
			for _, blocked := range isolationBlockedDevices {
				if strings.HasPrefix(name, blocked) {
					add("device", "%s", name)
					break
				}
			}
			if c := qemuField(value, "chardev"); c != "" {
				add("device_chardev", "%s", name)
			}
			if n := qemuField(value, "netdev"); n != "" && n != "net0" {
				add("device_netdev", "%s", n)
			}
		case "-global":
			if strings.Contains(value, ".chardev=") || strings.Contains(value, ".netdev=") {
				add("global_channel", "%s", value)
			}
		case "-drive", "-blockdev":
			file := qemuField(value, "file")
			if file == "" && arg == "-blockdev" {
				file = qemuField(value, "filename")
			}
			lower := strings.ToLower(file)
			if strings.Contains(lower, "://") || strings.HasPrefix(lower, "fat:") || strings.HasPrefix(lower, "nbd:") ||
				strings.HasPrefix(lower, `\\.\`) || strings.HasPrefix(lower, "//./") || strings.HasPrefix(lower, "json:") {
				add("drive_source", "%s", strings.SplitN(lower, ":", 2)[0])
			}
			if d := qemuField(value, "driver"); isolationBlockedBlockDrivers[d] {
				add("drive_driver", "%s", d)
			}
			if f := qemuField(value, "format"); isolationBlockedBlockDrivers[f] {
				add("drive_driver", "%s", f)
			}
		case "-object":
			kind := head
			if q := qemuField(value, "qom-type"); q != "" {
				kind = q
			}
			switch {
			case strings.HasPrefix(kind, "filter-"), strings.HasPrefix(kind, "colo"), strings.HasPrefix(kind, "rng-egd"),
				strings.HasPrefix(kind, "can-host"), strings.HasPrefix(kind, "input-linux"):
				add("object", "%s", kind)
			case kind == "memory-backend-file" && qemuField(value, "share") == "on":
				add("object", "%s share=on", kind)
			}
		case "-audiodev":
			if head == "wav" || qemuField(value, "path") != "" {
				add("audiodev", "%s", head)
			}
		case "-display":
			if strings.Contains(value, "vnc") || strings.Contains(value, "spice") || head == "dbus" {
				add("display", "%s", head)
			}
		case "-serial", "-parallel", "-debugcon":
			if value != "none" && !strings.HasPrefix(value, "file:") {
				add("host_char_channel", "%s %s", arg, strings.SplitN(value, ":", 2)[0])
			}
		case "-monitor", "-qmp":
			if value != "none" && !strings.HasPrefix(value, "unix:") {
				add("host_char_channel", "%s %s", arg, strings.SplitN(value, ":", 2)[0])
			}
		case "-chardev":
			if guestNetworkIDs[qemuField(value, "id")] {
				add("guest_tools_channel", "%s", qemuField(value, "id"))
			}
			switch head {
			case "null", "file", "socket":
				if head == "socket" && (qemuField(value, "path") == "" || qemuField(value, "host") != "" || qemuField(value, "port") != "") {
					add("chardev", "socket %s", qemuField(value, "id"))
				}
			default:
				add("chardev", "%s", head)
			}
		}
	}
	if backends == 0 {
		add("no_network", "net0 is missing; SSH control needs a restricted user NIC")
	}
	if backends > 0 && !restricted {
		add("not_restricted", "net0 lacks restrict=on")
	}
	if len(rep.SSHPorts) == 0 {
		add("no_ssh_forward", "no 127.0.0.1 SSH forward on net0")
	}
	rep.Isolated = len(rep.Issues) == 0
	return rep, nil
}

func loopbackSSHForward(rule string) (int, bool) {
	proto, rest, ok := strings.Cut(rule, ":")
	if !ok || proto != "tcp" {
		return 0, false
	}
	hostPart, guestPart, ok := strings.Cut(rest, "-")
	if !ok {
		return 0, false
	}
	hostAddr, hostPort, ok := strings.Cut(hostPart, ":")
	if !ok {
		return 0, false
	}
	addr, err := netip.ParseAddr(hostAddr)
	if err != nil || !addr.IsLoopback() {
		return 0, false
	}
	_, guestPort, ok := strings.Cut(guestPart, ":")
	if !ok || guestPort != "22" {
		return 0, false
	}
	var port int
	if _, err := fmt.Sscanf(hostPort, "%d", &port); err != nil || port < 1 || port > 65535 || fmt.Sprint(port) != hostPort {
		return 0, false
	}
	return port, true
}

func normalizeOptionArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") && len(arg) > 2 {
			arg = arg[1:]
		}
		if strings.HasPrefix(arg, "-") {
			if opt, value, ok := strings.Cut(arg, "="); ok && !strings.Contains(opt, ",") {
				out = append(out, opt, value)
				continue
			}
		}
		out = append(out, arg)
	}
	return out
}

func (c *Client) VerifyIsolatedStart(ctx context.Context, name string) error {
	command, err := c.CommandText(ctx, name)
	if err != nil {
		return fmt.Errorf("isolated VM %s: read generated command: %w", name, err)
	}
	rep, err := CheckIsolation(command)
	if err != nil {
		return fmt.Errorf("isolated VM %s: %w", name, err)
	}
	if !rep.Isolated {
		codes := make([]string, 0, len(rep.Issues))
		for _, issue := range rep.Issues {
			codes = append(codes, issue.Code+": "+issue.Detail)
		}
		return fmt.Errorf("isolated VM %s refused to start: %s", name, strings.Join(codes, "; "))
	}
	return nil
}
