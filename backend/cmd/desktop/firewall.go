package main

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/JPLuker/Montessori/backend/internal/server"
)

// The .deb's installer opens these ports to the local network when a
// firewall is on, and Montessori installed that way only uses these ports.
var (
	packagedPorts    = []int{18080, 18081, 18082, 18083}
	packagedTLSPorts = []int{18443, 18444, 18445}
)

// firewallMarker is written by the .deb's installer and names the firewalls it
// opened Montessori's ports in ("ufw", "firewalld"), one a line.
const firewallMarker = "/var/lib/montessori/firewall"

// firewallCheck tells the dashboard when this computer's firewall is likely to
// stop phones and TVs reaching Montessori, and the one command that lets them in.
// It can only see whether a firewall is on, not its rules (reading those needs
// an administrator), so it trusts the installer's note that the ports are open.
func firewallCheck(port, tlsPort int) func() server.Firewall {
	return func() server.Firewall {
		if runtime.GOOS != "linux" {
			return server.Firewall{}
		}
		name := activeFirewall()
		if name == "" {
			return server.Firewall{}
		}
		opened := false
		if note, err := os.ReadFile(firewallMarker); err == nil && slices.Contains(strings.Fields(string(note)), name) {
			opened = packaged != "" && contains(packagedPorts, port) && contains(packagedTLSPorts, tlsPort)
		}
		network := localNetwork()
		ports := strconv.Itoa(port) + "," + strconv.Itoa(tlsPort)
		command := "sudo ufw allow from " + network + " to any port " + ports + " proto tcp"
		if name == "firewalld" {
			rule := func(p int) string {
				return " --add-rich-rule='rule family=ipv4 source address=" + network + " port port=" + strconv.Itoa(p) + " protocol=tcp accept'"
			}
			command = "sudo firewall-cmd --permanent" + rule(port) + rule(tlsPort) + " && sudo firewall-cmd --reload"
		}
		return server.Firewall{Name: name, Opened: opened, Command: command}
	}
}

// localNetwork is the private address range this computer's Wi-Fi address is in.
func localNetwork() string {
	if a := lanAddress().To4(); a != nil {
		switch {
		case a[0] == 10:
			return "10.0.0.0/8"
		case a[0] == 172 && a[1]&0xf0 == 16:
			return "172.16.0.0/12"
		}
	}
	return "192.168.0.0/16"
}

// activeFirewall names the firewall that's on, or "".
func activeFirewall() string {
	if conf, err := os.ReadFile("/etc/ufw/ufw.conf"); err == nil {
		for _, line := range strings.Split(string(conf), "\n") {
			if strings.TrimSpace(strings.ReplaceAll(line, " ", "")) == "ENABLED=yes" {
				return "ufw"
			}
		}
	}
	if _, err := exec.LookPath("firewall-cmd"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "firewall-cmd", "--state").Output()
		if err == nil && strings.TrimSpace(string(out)) == "running" {
			return "firewalld"
		}
	}
	return ""
}

func contains(list []int, n int) bool {
	for _, v := range list {
		if v == n {
			return true
		}
	}
	return false
}
