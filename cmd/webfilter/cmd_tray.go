package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"time"

	"github.com/gogpu/systray"
	"github.com/spf13/cobra"

	"github.com/yjlion/gowebfilter/internal/app"
	"github.com/yjlion/gowebfilter/internal/config"
)

func newTrayCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tray",
		Short: "Run an optional desktop system tray controller",
	}
	f := addConfigFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return runTray(f.settingsPath)
	}
	return cmd
}

func runTray(settingsPath string) error {
	hideOwnConsoleWindow()

	if err := config.BootstrapRuntimeFiles(settingsPath); err != nil {
		return err
	}
	settings, err := config.LoadSettings(settingsPath)
	if err != nil {
		return err
	}
	mgmtAddr := net.JoinHostPort(loopbackHost(settings.MgmtHost), fmt.Sprint(settings.MgmtPort))
	// The scheme follows mgmt_tls: this URL is handed to a browser, and
	// http:// against a TLS listener produces an unreadable error page.
	mgmtURL := app.MgmtURL(settings, loopbackHost(settings.MgmtHost), false)

	tray := systray.New()
	menu := systray.NewMenu()
	menu.Add("Open Management UI", func() { _ = openTarget(mgmtURL) })

	// If nothing is already listening on the mgmt port - no Windows service
	// running, no separately-started `webfilter run`/`mgmt` - "Open
	// Management UI" would just open a dead link, and the tray would be
	// pure chrome around nothing. So the tray runs the proxy + management
	// server itself in-process in that case, same as `webfilter run`.
	// Skipped when something's already there so the tray doesn't fight an
	// existing service/process for the ports. Never cancelled: the tray has
	// no quit menu item, so the embedded server runs for the tray's
	// lifetime.
	if !mgmtReachable(mgmtAddr) {
		ctx := context.Background()
		go func() {
			if err := runProxyAndMgmt(ctx, settingsPath); err != nil {
				tray.ShowNotification("WebFilter Proxy failed to start", err.Error())
			}
		}()
	}

	tray.SetIcon(defaultTrayIcon()).
		SetTooltip("WebFilter Proxy").
		SetMenu(menu).
		OnClick(func() { _ = openTarget(mgmtURL) }).
		Show()
	return tray.Run()
}

// mgmtReachable does a quick TCP dial to see whether something (a Windows
// service, or a separately-running `webfilter run`/`mgmt`) is already
// serving the management API, so the tray knows whether it needs to start
// its own copy of the proxy + management server.
func mgmtReachable(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func loopbackHost(host string) string {
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		return "127.0.0.1"
	default:
		return host
	}
}

func openTarget(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}

// defaultTrayIcon is a 64x64 globe (blue disc with meridian/parallel grid
// lines), matching the "web filter proxy" branding better than an arbitrary
// solid color block. Regenerate with scripts/gen_tray_icon.go if it needs
// tweaking.
func defaultTrayIcon() []byte {
	data, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAEAAAABACAYAAACqaXHeAAAFbElEQVR4nOxbXWhcRRSe3UYEf+g+qFTrT2k0Igazog0I0kZshfrimvrQN1Psi2gw0PhibSnW+GKEFVFfTLu+9aVJ+lKFKE3BiphKNiKKaQOxEhOUwtY//EFWTpNzPTuZmXvOvTO7cbffLGTm3rlzzvfNuXNn7p1kVYuj5QVow0wozD0wsX7mcC5/rP3dnqVPjub//uXH3G/fz+T/+fPXHJz/6q0n4I/qGvy4cu1tXeWrrr+psuHhPeXdc89Odh2olNu/2HEJ2wqBDGZ84pn9x+9QB5cKXw5v7/t98Zs8ktTR2X8Cs4qKoae9f70zoF7ZMD4ytOs7PLYmBRg9ObWtuNg9cHF6rEDJAFG97ILr2rEPzvb0Pr7lNJbXhABA/PXZTYc+feGGHjxGieqEODBdQ49BymQymYYKAKF+bvNTRVOPI2zHOeC0uffl0U1pbo3EAuxrn316onChODP8aM7kpIuABK426Lmk0ZDoMbjj+MajH+78uuQiT+E6Fwduu9VqtYr5YALAI23L0LfTP5x6u8/VM3rv+IKpTV0E8BHLXgWAhnf33j6pP9ZM5G0OJoXExuaz2ysSEbIhyNM6vmFrO6kILAGS9Dy3DhdSeyAC5lMJAAOehDytFwouG9KB0SkAPOpgwLMZcIFbT4IktoED5kUCwCQHnvOSXuXW8wGureHzd5WAC5bZE6GtI5kx2wyPa7wRoL3PmSgZD8Lc/sDJhUkXWWpIN2g65xM2O3jcBNsiyvg+ABY2Si3UNBialA+YfEQOT+58cNLU4avGAOj9n8+fMa7qXImKVS9IbQI3zFsjoLjYPaDUWKwhmygcsdJCf0fg8pNimZs6bR0DYLT87NK6edqYiVCcoUYizl99+VwbAQeXCmrfRiwlMmI6FwISezURAxyH1JvGMQDe4WG+WaFzjASAxQNMeam6XEjr+wTXNkbK5y915OlCKRJg5nAuj3n9Ii6k9dMgjS3KNRIA3ttjvtlBuUYCwEcLzDc7KNfoKQBfbJQ6g8VE9x/3fvQNtMu9LZa53lgrAHyuwryp8dD3ZRritrLNN8o1mgjd+/x41dWIixxe46oTAhy7WEcHrg7bbJXrTSYUdB7IEd4WgQhZ/UQrJRAha1OqFRJEQHQLrLv6ukpn/4kcRoIeEf9XgXQe+hgQDYIPFX86he8B8CLbstOGeosk9Y3WXzUIws4M/T1AHCndAb1cT0jE33YkO475SADYlnJxWhWwLDGKxCVO+EBSu8BVqSO1U2HYk4P5ZgflGgkAG5Iw3+ygXCMBYDfWNTffUzaFmDQk64E0vtGdZ5EA8Ltv8KNSkntKWt8npLYv7zjDgi4AbEXDbNNC4xjNA2yfxEwK03Baa7BFBPqMz3+rAJzPYiZDWNfmgG+Y7OExyeexVQLQWaHJiA3UOKd+GkhsmWZ/9jFgBS92zB+yNWJDaNKhbLZp5csJwmTrSGa8s/+/sUAXoRGE46D7SGHqfestgJ/Jpv5YXzbtBXQZajRox8SFv1MA3F4CGyJpQ9SACVg3rl5ScH3hkLeOAZjemOt4/5ZHniuFIpMGXJ9c5GMFgN/EroU9dIpMlXWBW0+CELZjBYDfsdELPd2vzbJEqEe0uGxwQ18kACweJCJI6viElDxbAKkIIaIAbdnaTkJeJACKMLX/7vsfG721FCcC9zwHEhsS8mIBMMHAOHjnuT6TAyGjwNRmGvKJBcBHJOy3MTniclIKbrtJyMdOhLgJVpAr+/BW9RR10tSDLtiu9UHcqwC23dnotI2IC6Zr6DEf5L0LgAnWEe+92jtv+ygRJwKtC08d2Nfjk3RwAWiCDUm2f16gQsCnObrw8t3TaxbVFWD5CuqMfwcATSbzJay29rYAAAAASUVORK5CYII=")
	return data
}
