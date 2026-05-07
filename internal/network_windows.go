//go:build windows

package internal

import (
	"fmt"
	"hash/fnv"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Microsoft/hcsshim"
)

type NetworkOptions struct {
	Name    string
	Driver  string
	Subnet  string
	Gateway string
	Bridge  string
}

type NetworkAttachment struct {
	IP                 string
	HostInterface      string
	ContainerInterface string
}

func NetworksDir() string {
	return filepath.Join(StoreRoot(), "networks")
}

func CreateNetwork(name string) error {
	return CreateNetworkWithOptions(NetworkOptions{Name: name, Driver: "host-shared"})
}

func defaultComposeNetworkOptions(name string) NetworkOptions {
	hash := hashString(name)
	second := 64 + int(hash%64)
	third := int((hash / 64) % 256)
	return NetworkOptions{
		Name:    name,
		Driver:  "nat",
		Subnet:  fmt.Sprintf("10.%d.%d.0/24", second, third),
		Gateway: fmt.Sprintf("10.%d.%d.1/24", second, third),
		Bridge:  defaultBridgeName(name),
	}
}

func defaultBridgeName(name string) string {
	bridge := "dockan-" + safeTag(name)
	if len(bridge) > 15 {
		bridge = bridge[:15]
	}
	return bridge
}

func CreateNetworkWithOptions(opts NetworkOptions) error {
	if opts.Driver == "" {
		opts.Driver = "host-shared"
	}
	if opts.Subnet == "" {
		opts.Subnet = "10.89.0.0/24"
	}
	if opts.Gateway == "" {
		opts.Gateway = "10.89.0.1/24"
	}
	if opts.Bridge == "" {
		opts.Bridge = defaultBridgeName(opts.Name)
	}
	if err := validateNetworkName(opts.Name); err != nil {
		return err
	}
	if opts.Name == HostNetwork {
		return fmt.Errorf("le réseau %s est intégré", HostNetwork)
	}
	switch opts.Driver {
	case "host-shared", "nat", "transparent":
	default:
		return fmt.Errorf("driver réseau Windows invalide: %s", opts.Driver)
	}
	if opts.Driver != "host-shared" {
		if _, _, err := net.ParseCIDR(opts.Subnet); err != nil {
			return fmt.Errorf("subnet invalide: %s", opts.Subnet)
		}
		if ip, _, err := net.ParseCIDR(opts.Gateway); err != nil || ip == nil {
			return fmt.Errorf("gateway invalide: %s", opts.Gateway)
		}
	}
	path := filepath.Join(NetworksDir(), opts.Name+".conf")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("réseau déjà existant: %s", opts.Name)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	hnsID := ""
	if opts.Driver != "host-shared" {
		network, err := createHNSNetwork(opts)
		if err != nil {
			return err
		}
		hnsID = network.Id
	}
	return WriteMeta(path, map[string]string{
		"name":    opts.Name,
		"driver":  opts.Driver,
		"subnet":  opts.Subnet,
		"gateway": opts.Gateway,
		"bridge":  opts.Bridge,
		"hnsID":   hnsID,
		"created": time.Now().Format(time.RFC3339),
	})
}

func ListNetworks() error {
	fmt.Printf("%-20s %-14s %-18s %s\n", "NAME", "DRIVER", "SUBNET", "HNS")
	fmt.Printf("%-20s %-14s %-18s %s\n", HostNetwork, "host-shared", "-", "-")
	entries, err := os.ReadDir(NetworksDir())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		meta, err := ParseMeta(filepath.Join(NetworksDir(), entry.Name()))
		if err != nil {
			continue
		}
		fmt.Printf("%-20s %-14s %-18s %s\n", meta["name"], meta["driver"], dash(meta["subnet"]), dash(meta["bridge"]))
	}
	return nil
}

func PrintNetworkDoctor() error {
	fmt.Println("Dockan Windows network doctor")
	fmt.Printf("  hns:              %s\n", serviceAvailability("hns"))
	fmt.Printf("  administrateur:   %s\n", availabilityBool(isRootUser()))
	fmt.Println()
	return ListNetworks()
}

func ListNetworkHosts(name string) error {
	fmt.Printf("%-20s %-20s %-18s %s\n", "NETWORK", "NAME", "IP", "IMAGE")
	containers, err := LoadContainers()
	if err != nil {
		return err
	}
	for _, container := range containers {
		if name != "" && container.Network != name {
			continue
		}
		network := container.Network
		if network == "" {
			network = HostNetwork
		}
		fmt.Printf("%-20s %-20s %-18s %s\n", network, container.Name, "-", container.Image)
	}
	return nil
}

func WriteNetworkHosts(name string) error {
	return nil
}

func RefreshNetwork(name string) error {
	if name == "" || name == HostNetwork {
		return fmt.Errorf("network refresh attend un réseau Dockan non-host")
	}
	if _, err := loadNetwork(name); err != nil {
		return err
	}
	fmt.Printf("Réseau rafraîchi: %s\n", name)
	return nil
}

func RemoveNetwork(name string) error {
	if err := validateNetworkName(name); err != nil {
		return err
	}
	if name == HostNetwork {
		return fmt.Errorf("le réseau host intégré ne peut pas être supprimé")
	}
	path := filepath.Join(NetworksDir(), name+".conf")
	meta, _ := ParseMeta(path)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("réseau introuvable: %s", name)
	}
	if hnsID := meta["hnsID"]; hnsID != "" {
		if network, err := hcsshim.GetHNSNetworkByID(hnsID); err == nil {
			_, _ = network.Delete()
		}
	} else if meta["driver"] != "" && meta["driver"] != "host-shared" {
		if network, err := hcsshim.GetHNSNetworkByName(name); err == nil {
			_, _ = network.Delete()
		}
	}
	return os.Remove(path)
}

func EnableNetwork(name string) error {
	meta, err := loadNetwork(name)
	if err != nil {
		return err
	}
	if meta["driver"] == "host-shared" {
		fmt.Printf("Réseau host-shared actif: %s\n", name)
		return nil
	}
	if _, err := hnsNetworkFromMeta(meta); err != nil {
		return err
	}
	fmt.Printf("Réseau HNS actif: %s\n", name)
	return nil
}

func DisableNetwork(name string) error {
	if _, err := loadNetwork(name); err != nil {
		return err
	}
	fmt.Printf("Réseau désactivé: %s\n", name)
	return nil
}

func IsBridgeNetwork(name string) bool {
	if name == "" || name == HostNetwork {
		return false
	}
	meta, err := loadNetwork(name)
	return err == nil && meta["driver"] != "host-shared"
}

func prepareDetachedNetwork(name string) (map[string]string, bool, error) {
	if name == "" || name == HostNetwork {
		return nil, false, nil
	}
	meta, err := loadNetwork(name)
	if err != nil {
		return nil, false, err
	}
	return meta, meta["driver"] != "host-shared", nil
}

func AttachBridgeNetwork(containerName string, pid int, meta map[string]string) (NetworkAttachment, error) {
	endpoint, err := createHNSEndpointForContainer(containerName, meta)
	if err != nil {
		return NetworkAttachment{}, err
	}
	return NetworkAttachment{IP: endpoint.IPAddress.String(), HostInterface: endpoint.Id, ContainerInterface: endpoint.Name}, nil
}

func CleanupContainerNetwork(meta map[string]string) error {
	if meta == nil || meta["endpointID"] == "" {
		return nil
	}
	if endpoint, err := hcsshim.GetHNSEndpointByID(meta["endpointID"]); err == nil {
		_, _ = endpoint.Delete()
	}
	return nil
}

func AllocateContainerAddress(networkName, containerName, subnetCIDR, gatewayCIDR string) (string, string, error) {
	_, network, err := net.ParseCIDR(subnetCIDR)
	if err != nil {
		return "", "", fmt.Errorf("subnet invalide: %s", subnetCIDR)
	}
	gatewayIP, _, err := net.ParseCIDR(gatewayCIDR)
	if err != nil {
		return "", "", fmt.Errorf("gateway invalide: %s", gatewayCIDR)
	}
	base := network.IP.To4()
	if base == nil || gatewayIP.To4() == nil {
		return "", "", fmt.Errorf("seul IPv4 est supporté")
	}
	host := uint32(10 + hashString(networkName+"/"+containerName)%200)
	ip := addIPv4(base, host)
	if ip.Equal(gatewayIP) {
		ip = addIPv4(base, host+1)
	}
	ones, _ := network.Mask.Size()
	return fmt.Sprintf("%s/%d", ip.String(), ones), gatewayIP.String(), nil
}

func loadNetwork(name string) (map[string]string, error) {
	if err := validateNetworkName(name); err != nil {
		return nil, err
	}
	if name == HostNetwork {
		return map[string]string{"name": HostNetwork, "driver": "host-shared"}, nil
	}
	return ParseMeta(filepath.Join(NetworksDir(), name+".conf"))
}

func createHNSNetwork(opts NetworkOptions) (*hcsshim.HNSNetwork, error) {
	hnsType := "NAT"
	if opts.Driver == "transparent" {
		hnsType = "Transparent"
	}
	gatewayIP, _, _ := net.ParseCIDR(opts.Gateway)
	network := &hcsshim.HNSNetwork{
		Name: opts.Name,
		Type: hnsType,
		Subnets: []hcsshim.Subnet{
			{
				AddressPrefix:  opts.Subnet,
				GatewayAddress: gatewayIP.String(),
			},
		},
	}
	created, err := network.Create()
	if err == nil {
		return created, nil
	}
	if existing, findErr := hcsshim.GetHNSNetworkByName(opts.Name); findErr == nil {
		return existing, nil
	}
	return nil, fmt.Errorf("création réseau HNS %s: %w", opts.Name, err)
}

func hnsNetworkFromMeta(meta map[string]string) (*hcsshim.HNSNetwork, error) {
	if meta["hnsID"] != "" {
		if network, err := hcsshim.GetHNSNetworkByID(meta["hnsID"]); err == nil {
			return network, nil
		}
	}
	if meta["name"] != "" {
		if network, err := hcsshim.GetHNSNetworkByName(meta["name"]); err == nil {
			return network, nil
		}
	}
	opts := NetworkOptions{
		Name:    meta["name"],
		Driver:  meta["driver"],
		Subnet:  meta["subnet"],
		Gateway: meta["gateway"],
		Bridge:  meta["bridge"],
	}
	return createHNSNetwork(opts)
}

func createHNSEndpointForContainer(containerName string, meta map[string]string) (*hcsshim.HNSEndpoint, error) {
	network, err := hnsNetworkFromMeta(meta)
	if err != nil {
		return nil, err
	}
	ipCIDR, gateway, err := AllocateContainerAddress(meta["name"], containerName, meta["subnet"], meta["gateway"])
	if err != nil {
		return nil, err
	}
	ip, ipNet, err := net.ParseCIDR(ipCIDR)
	if err != nil {
		return nil, err
	}
	ones, _ := ipNet.Mask.Size()
	endpoint := &hcsshim.HNSEndpoint{
		Name:               "dockan-" + safeTag(containerName),
		VirtualNetwork:     network.Id,
		VirtualNetworkName: network.Name,
		IPAddress:          ip,
		PrefixLength:       uint8(ones),
		GatewayAddress:     gateway,
	}
	created, err := network.CreateEndpoint(endpoint)
	if err != nil {
		return nil, fmt.Errorf("création endpoint HNS %s: %w", containerName, err)
	}
	return created, nil
}

func cleanupHNSEndpoint(endpoint *hcsshim.HNSEndpoint) {
	if endpoint == nil {
		return
	}
	_, _ = endpoint.Delete()
}

func applyHNSPortMappings(endpoint *hcsshim.HNSEndpoint, ports []string) error {
	if endpoint == nil || len(ports) == 0 {
		return nil
	}
	for _, published := range ports {
		hostPort, containerPort, err := splitPublishedPort(published)
		if err != nil {
			return err
		}
		host, err := strconv.Atoi(hostPort)
		if err != nil || host < 1 || host > 65535 {
			return fmt.Errorf("port host invalide: %s", hostPort)
		}
		container, err := strconv.Atoi(containerPort)
		if err != nil || container < 1 || container > 65535 {
			return fmt.Errorf("port container invalide: %s", containerPort)
		}
		if _, err := hcsshim.AddLoadBalancer([]hcsshim.HNSEndpoint{*endpoint}, false, "", "", 6, uint16(container), uint16(host)); err != nil {
			return fmt.Errorf("publication port %s: %w", published, err)
		}
	}
	return nil
}

func addIPv4(base net.IP, host uint32) net.IP {
	ip := append(net.IP(nil), base.To4()...)
	value := uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
	value += host
	return net.IPv4(byte(value>>24), byte(value>>16), byte(value>>8), byte(value))
}

func hashString(value string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(value))
	return h.Sum32()
}

func vethName(prefix, containerName string) string {
	name := prefix + safeTag(containerName)
	if len(name) > 15 {
		name = name[:15]
	}
	return name
}

func dash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}
