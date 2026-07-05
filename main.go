package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
)

type InterfaceInfo struct {
	Name         string   `json:"name"`
	HardwareAddr string   `json:"mac"`
	MTU          int      `json:"mtu"`
	Up           bool     `json:"up"`
	Loopback     bool     `json:"loopback"`
	Addresses    []string `json:"addresses"`
}

func main() {
	fmt.Println("=== Network Utility ===")

	interfaces := getInterfaces()

	fmt.Println("\nInterfaces")
	fmt.Println("---------------------------------------")

	for _, i := range interfaces {
		fmt.Printf("Name      : %s\n", i.Name)
		fmt.Printf("MAC       : %s\n", i.HardwareAddr)
		fmt.Printf("MTU       : %d\n", i.MTU)
		fmt.Printf("Up        : %v\n", i.Up)
		fmt.Printf("Loopback  : %v\n", i.Loopback)

		fmt.Println("Addresses:")
		for _, addr := range i.Addresses {
			fmt.Printf("  - %s\n", addr)
		}

		fmt.Println("---------------------------------------")
	}

	fmt.Println("\nARP Cache")
	runCommand(arpCommand())

	fmt.Println("\nRouting Table")
	runCommand(routeCommand())

	if len(os.Args) > 1 {
		host := os.Args[1]

		fmt.Printf("\nDNS Lookup: %s\n", host)

		ips, err := net.LookupHost(host)
		if err != nil {
			fmt.Println(err)
		} else {
			for _, ip := range ips {
				fmt.Println(" ", ip)
			}
		}
	}

	saveJSON(interfaces)
}

func getInterfaces() []InterfaceInfo {
	var list []InterfaceInfo

	ifaces, err := net.Interfaces()
	if err != nil {
		return list
	}

	for _, iface := range ifaces {

		info := InterfaceInfo{
			Name:         iface.Name,
			HardwareAddr: iface.HardwareAddr.String(),
			MTU:          iface.MTU,
			Up:           iface.Flags&net.FlagUp != 0,
			Loopback:     iface.Flags&net.FlagLoopback != 0,
		}

		addrs, _ := iface.Addrs()

		for _, addr := range addrs {
			info.Addresses = append(info.Addresses, addr.String())
		}

		list = append(list, info)
	}

	return list
}

func saveJSON(data []InterfaceInfo) {
	file, err := os.Create("interfaces.json")
	if err != nil {
		return
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	enc.Encode(data)

	fmt.Println("\nSaved interface information to interfaces.json")
}

func arpCommand() *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("arp", "-a")
	}

	return exec.Command("ip", "neigh")
}

func routeCommand() *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("route", "print")
	}

	return exec.Command("ip", "route")
}

func runCommand(cmd *exec.Cmd) {
	out, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(out))
}