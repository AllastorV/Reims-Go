package reims

import (
	"fmt"
	"net/netip"
	"strings"
)

const isolationRestrictSet = "netdev.net0.restrict=on"

func StripIsolationArgs(extra string) string {
	args, err := ShellArgs(extra)
	if err != nil {
		return extra
	}
	clean := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "-set" && i+1 < len(args) && args[i+1] == isolationRestrictSet {
			i++
			continue
		}
		clean = append(clean, args[i])
	}
	return JoinShellArgs(clean)
}

func HasIsolationArgs(extra string) bool {
	args, err := ShellArgs(extra)
	if err != nil {
		return false
	}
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
	SSHPorts []int            `json:"ssh_ports"`
	Issues   []IsolationIssue `json:"issues"`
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
	for i := 0; i < len(args); i++ {
		arg := args[i]
		value := ""
		if i+1 < len(args) {
			value = args[i+1]
		}
		switch {
		case arg == "-set" && strings.HasPrefix(value, "netdev."):
			if value == isolationRestrictSet {
				restricted = true
			} else if strings.HasPrefix(value, "netdev.net0.") && !strings.HasPrefix(value, "netdev.net0.ipv6=") {
				add("netdev_override", "%s", value)
			}
			i++
		case arg == "-netdev":
			i++
			backends++
			id := qemuField(value, "id")
			if id != "net0" {
				add("extra_netdev", "%s", id)
				continue
			}
			if !strings.HasPrefix(value, "user,") {
				add("netdev_not_user", "%s", strings.SplitN(value, ",", 2)[0])
				continue
			}
			for _, part := range qemuFields(value) {
				key, val, _ := strings.Cut(part, "=")
				switch key {
				case "restrict":
					restricted = restricted || val == "on" || val == "yes" || val == "true"
				case "guestfwd":
					add("guestfwd", "%s", strings.ReplaceAll(val, "\x00", ","))
				case "hostfwd":
					port, ok := loopbackSSHForward(strings.ReplaceAll(val, "\x00", ","))
					if !ok {
						add("hostfwd", "%s", strings.ReplaceAll(val, "\x00", ","))
						continue
					}
					rep.SSHPorts = append(rep.SSHPorts, port)
				case "smb", "tftp", "bootfile":
					add("netdev_service", "%s", key)
				}
			}
		case arg == "-nic" || arg == "-net":
			if value != "none" {
				add("legacy_nic", "%s", value)
			}
			i++
		case arg == "-fsdev" || arg == "-virtfs":
			add("shared_fs", "%s", arg)
			i++
		case arg == "-device":
			i++
			driverName := strings.SplitN(value, ",", 2)[0]
			switch {
			case strings.HasPrefix(driverName, "virtio-9p"), strings.HasPrefix(driverName, "vhost-user"):
				add("shared_fs", "%s", driverName)
			case driverName == "usb-host", strings.HasPrefix(driverName, "vfio"):
				add("passthrough", "%s", driverName)
			case driverName == "virtserialport", driverName == "virtconsole":
				add("guest_channel", "%s", driverName)
			}
		case arg == "-object":
			i++
			if strings.HasPrefix(value, "filter-") {
				add("net_filter", "%s", strings.SplitN(value, ",", 2)[0])
			}
		case arg == "-chardev":
			i++
			if guestNetworkIDs[qemuField(value, "id")] {
				add("guest_tools_channel", "%s", qemuField(value, "id"))
			}
		case arg == "-serial" || arg == "-parallel" || arg == "-monitor" || arg == "-debugcon":
			i++
			if value != "none" && !strings.HasPrefix(value, "file:") {
				add("host_char_channel", "%s %s", arg, strings.SplitN(value, ":", 2)[0])
			}
		case arg == "-readconfig" || arg == "-plugin" || arg == "-add-fd":
			add("opaque_option", "%s", arg)
			i++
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
