package libcore

import (
	"net"
	"slices"
	"sync"

	tun "github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"
	"github.com/sagernet/sing/common/x/list"
)

// Android owns the default route, so the kernel cannot discover it: NETLINK_ROUTE is unavailable
// to apps and the VPN itself is the system default. The VpnService network callback pushes the
// current upstream in through UpdateDefaultInterface instead.
//
// Reporting nil is not free: NetworkManager.dispatchInterfaceUpdateLocked puts the kernel into
// pauseManager.NetworkPause() and returns early, so until a real interface arrives the kernel stays
// paused and never runs its own network-change handling.
//
// A single instance outlives box restarts, which keeps the last known interface available for the
// next Start; sing-box unregisters its callback when the box stops, so nothing leaks across them.
var defaultInterfaceMonitorInstance = &platformInterfaceMonitor{}

type platformInterfaceMonitor struct {
	access           sync.RWMutex
	defaultInterface *control.Interface
	callbacks        list.List[tun.DefaultInterfaceUpdateCallback]
	myInterfaces     []string
}

func (m *platformInterfaceMonitor) Start() error {
	return nil
}

// Close keeps the callbacks: they belong to whoever registered them and are removed through
// UnregisterCallback when that box stops.
func (m *platformInterfaceMonitor) Close() error {
	return nil
}

func (m *platformInterfaceMonitor) DefaultInterface() *control.Interface {
	m.access.RLock()
	defer m.access.RUnlock()
	return m.defaultInterface
}

func (m *platformInterfaceMonitor) OverrideAndroidVPN() bool {
	return false
}

func (m *platformInterfaceMonitor) AndroidVPNEnabled() bool {
	return false
}

func (m *platformInterfaceMonitor) RegisterCallback(callback tun.DefaultInterfaceUpdateCallback) *list.Element[tun.DefaultInterfaceUpdateCallback] {
	m.access.Lock()
	defer m.access.Unlock()
	return m.callbacks.PushBack(callback)
}

func (m *platformInterfaceMonitor) UnregisterCallback(element *list.Element[tun.DefaultInterfaceUpdateCallback]) {
	m.access.Lock()
	defer m.access.Unlock()
	m.callbacks.Remove(element)
}

func (m *platformInterfaceMonitor) RegisterMyInterface(interfaceName string) {
	m.access.Lock()
	defer m.access.Unlock()
	if !slices.Contains(m.myInterfaces, interfaceName) {
		m.myInterfaces = append(m.myInterfaces, interfaceName)
	}
}

func (m *platformInterfaceMonitor) MyInterfaces() []string {
	m.access.RLock()
	defer m.access.RUnlock()
	return slices.Clone(m.myInterfaces)
}

func (m *platformInterfaceMonitor) update(newInterface *control.Interface) {
	m.access.Lock()
	if !tun.InterfaceChanged(m.defaultInterface, newInterface) {
		m.access.Unlock()
		return
	}
	m.defaultInterface = newInterface
	callbacks := make([]tun.DefaultInterfaceUpdateCallback, 0, m.callbacks.Len())
	for element := m.callbacks.Front(); element != nil; element = element.Next() {
		callbacks = append(callbacks, element.Value)
	}
	m.access.Unlock()

	for _, callback := range callbacks {
		callback(newInterface, 0)
	}
}

// UpdateDefaultInterface publishes the upstream the VPN is running over. An empty name means the
// default network was lost. index and mtu come from java.net.NetworkInterface; zero is accepted,
// the kernel only uses them for logging on this platform.
func UpdateDefaultInterface(name string, index int32, mtu int32) {
	if name == "" {
		defaultInterfaceMonitorInstance.update(nil)
		return
	}
	defaultInterfaceMonitorInstance.update(&control.Interface{
		Name:  name,
		Index: int(index),
		MTU:   int(mtu),
		Flags: net.FlagUp | net.FlagRunning,
	})
}
