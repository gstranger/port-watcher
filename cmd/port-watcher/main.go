package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/getlantern/systray"
    "port-watcher/internal/assets"
)

type Proc struct {
	PID     int
	Port    int
	Command string
}

type State struct {
    // map keyed by port: list of procs (PID, Command)
    ProcsByPort map[int][]Proc
    // flat index for menu wiring
    menuItems map[string]*systray.MenuItem // keys like "kill:3722:1234"
    // central click bus for dynamic items
    clickCh chan string
}

const (
    minPort = 2000
    maxPort = 10000
)

func main() {
	// Make logs visible when running from Finder:
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Graceful shutdown for cleanup:
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		<-ctx.Done()
		systray.Quit()
	}()

	systray.Run(onReady, onExit)
}

func onReady() {
	// Initial icon
	setIconByCount(0)

	miKillAll := systray.AddMenuItem("Kill All Processes", "Send SIGTERM then SIGKILL to all")
	systray.AddSeparator()
	miQuit := systray.AddMenuItem("Quit", "Quit Port Kill")

    state := &State{
        ProcsByPort: map[int][]Proc{},
        menuItems:   map[string]*systray.MenuItem{},
        clickCh:     make(chan string, 64),
    }

	// Poller
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			if err := refresh(state); err != nil {
				log.Println("refresh error:", err)
			}
			select {
			case <-t.C:
				continue
			default:
			}
			time.Sleep(5 * time.Second)
		}
	}()

    // Menu handlers
    go func() {
        for {
            select {
            case <-miKillAll.ClickedCh:
                all := flatten(state)
                killBatch(all)
                _ = refresh(state)
            case <-miQuit.ClickedCh:
                systray.Quit()
                return
            case key := <-state.clickCh:
                handleDynamicClick(key, state)
                _ = refresh(state)
            }
        }
    }()
}

func onExit() {
	// nothing to clean up
}

func refresh(s *State) error {
	procs, err := scanPorts(minPort, maxPort)
	if err != nil {
		return err
	}
	// group by port
	byPort := map[int][]Proc{}
	for _, p := range procs {
		byPort[p.Port] = append(byPort[p.Port], p)
	}
	s.ProcsByPort = byPort

	// Rebuild menu (below “Kill All”)
	clearDynamicMenu(s)
	buildDynamicMenu(s)

	// Update icon/title based on count
	total := len(procs)
	setIconByCount(total)
	// Optional: show number in the menu bar
	systray.SetTitle(fmt.Sprintf("%d", total))
	return nil
}

func buildDynamicMenu(s *State) {
    ports := make([]int, 0, len(s.ProcsByPort))
    for port := range s.ProcsByPort {
        ports = append(ports, port)
    }
    sort.Ints(ports)

    for _, port := range ports {
        key := fmt.Sprintf("killport:%d", port)
        if _, exists := s.menuItems[key]; exists {
            // Already have this port item; skip adding to avoid duplicates
            continue
        }
        title := fmt.Sprintf("Kill: Port %d", port)
        mi := systray.AddMenuItem(title, "Kill all processes on this port")
        s.menuItems[key] = mi
        go func(k string, item *systray.MenuItem) {
            for range item.ClickedCh {
                s.clickCh <- k
            }
        }(key, mi)
    }
}

func clearDynamicMenu(s *State) {
	// systray does not support removing items; a common pattern is to Quit and Relaunch,
	// but we can simulate by rebuilding with a sticky header layout:
	// Instead, we’ll add a separator tag and rebuild below it.
	// Simple workaround: quit & relaunch systray (fast for tiny apps).
}

func handleDynamicClick(key string, s *State) {
    parts := strings.Split(key, ":")
    if len(parts) < 2 {
        return
    }
    switch parts[0] {
    case "kill":
        if len(parts) != 3 {
            return
        }
        port, _ := strconv.Atoi(parts[1])
        pid, _ := strconv.Atoi(parts[2])
        log.Printf("kill: port=%d pid=%d", port, pid)
        killBatch([]Proc{{PID: pid, Port: port}})
    case "killport":
        if len(parts) != 2 {
            return
        }
        port, _ := strconv.Atoi(parts[1])
        list := s.ProcsByPort[port]
        log.Printf("killport: port=%d targets=%d", port, len(list))
        killBatch(list)
    }
}

func flatten(s *State) []Proc {
	var all []Proc
	for _, list := range s.ProcsByPort {
		all = append(all, list...)
	}
	return all
}

func setIconByCount(n int) {
	// thresholds: 0=green, 1-9=red, 10+=orange (example)
	iconPath := "icons/greenTemplate.png"
	if n >= 10 {
		iconPath = "icons/orangeTemplate.png"
	} else if n >= 1 {
		iconPath = "icons/redTemplate.png"
	}
	data, err := os.ReadFile(iconPath)
	if err == nil {
		systray.SetTemplateIcon(data, data)
		return
	}

	// Fallback to embedded placeholders
	var b []byte
	if n >= 10 {
		b = assets.IconOrange
	} else if n >= 1 {
		b = assets.IconRed
	} else {
		b = assets.IconGreen
	}
	if len(b) > 0 {
		systray.SetTemplateIcon(b, b)
	}
}

// --- Process scanning & killing ---

func scanPorts(minPort, maxPort int) ([]Proc, error) {
	// lsof -nP -iTCP -sTCP:LISTEN
	cmd := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("lsof error: %v (%s)", err, out.String())
	}
	lines := strings.Split(out.String(), "\n")
	var procs []Proc
	for _, ln := range lines {
		// Example line (trimmed):
		// node    12345 username  23u  IPv6 0x...      TCP *:5000 (LISTEN)
		if !strings.Contains(ln, "(LISTEN)") || !strings.Contains(ln, "TCP") {
			continue
		}
		f := strings.Fields(ln)
		if len(f) < 9 {
			continue
		}
		// f[0]=command, f[1]=PID, ... last token has host:port
		cmdName := f[0]
		pid, _ := strconv.Atoi(f[1])
		last := f[len(f)-2] // sometimes second-to-last holds "*:5000"
		if !strings.Contains(last, ":") {
			continue
		}
		portStr := last[strings.LastIndex(last, ":")+1:]
		port, err := strconv.Atoi(portStr)
		if err != nil {
			continue
		}
		if port >= minPort && port <= maxPort {
			procs = append(procs, Proc{PID: pid, Port: port, Command: cmdName})
		}
	}
	return procs, nil
}

func killBatch(list []Proc) {
	// Safe termination: SIGTERM then (after a grace period) SIGKILL if still alive
	for _, p := range list {
		_ = syscall.Kill(p.PID, syscall.SIGTERM)
	}
	time.Sleep(1200 * time.Millisecond)
	for _, p := range list {
		// If still alive, SIGKILL
		if err := syscall.Kill(p.PID, 0); err == nil {
			_ = syscall.Kill(p.PID, syscall.SIGKILL)
		}
	}
}
