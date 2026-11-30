package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"text/tabwriter"

	"github.com/ivin-titus/devtether/internal/daemon"
	"github.com/ivin-titus/devtether/internal/netutil"
	"github.com/spf13/cobra"
)

// ErrDaemonNotRunning identifies a status request made while no daemon is reachable.
var ErrDaemonNotRunning = errors.New("DevTether daemon is not running")

// withRootDaemonHint appends a recovery hint when an IPC operation fails
// because the user does not have permissions to access the socket (e.g. they
// ran the daemon with sudo, but are now checking status as a standard user).
func withRootDaemonHint(err error) error {
	if err == nil {
		return nil
	}
	if netutil.IsPermissionError(err) {
		return fmt.Errorf("%w; a root-owned daemon appears to be running in your runtime directory; rerun with sudo", err)
	}
	return err
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the running daemon's status",
	Long: `Queries the DevTether IPC socket to fetch real-time metrics from the running daemon.
Displays a table with:
  - PID: The process ID of the daemon
  - Uptime: Duration the daemon has been running
  - Routes: Total number of active routes
  - Heap: Memory allocated by the daemon (in MB)
  - Config: The absolute devtether.yaml file the daemon loaded
  - Proxy/DNS: The listener addresses actually bound by the daemon
  - Fallback: Why the proxy is not on its configured port, when applicable

Returns exit code 1 if the daemon is not currently running.`,
	RunE: runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	client := daemon.NewClient()
	status, err := client.Status(cmd.Context())
	if err != nil {
		if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, os.ErrNotExist) {
			// Clean up the socket if it was left behind by an unclean shutdown.
			daemon.CleanStaleSocket()
			return ErrDaemonNotRunning
		}
		return withRootDaemonHint(err)
	}

	renderStatus(os.Stdout, status)
	return nil
}

// renderStatus writes the daemon status table.
func renderStatus(w io.Writer, status *daemon.StatusResponse) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	_, _ = fmt.Fprintln(tw, "FIELD\tVALUE")
	_, _ = fmt.Fprintln(tw, "-----\t-----")
	_, _ = fmt.Fprintf(tw, "PID\t%d\n", status.PID)
	_, _ = fmt.Fprintf(tw, "Uptime\t%s\n", status.Uptime)
	_, _ = fmt.Fprintf(tw, "Routes\t%d\n", status.Routes)
	_, _ = fmt.Fprintf(tw, "Heap\t%.1f MB\n", float64(status.MemAlloc)/(1024*1024))
	loadedConfigPath := status.ConfigPath
	if loadedConfigPath == "" {
		loadedConfigPath = "unknown"
	}
	_, _ = fmt.Fprintf(tw, "Config\t%s\n", loadedConfigPath)
	proxyAddr := status.ProxyAddr
	if proxyAddr == "" {
		proxyAddr = "unknown"
	}
	_, _ = fmt.Fprintf(tw, "Proxy\t%s\n", proxyAddr)
	dnsAddr := status.DNSAddr
	if dnsAddr == "" {
		dnsAddr = "unknown"
	}
	_, _ = fmt.Fprintf(tw, "DNS\t%s\n", dnsAddr)
	if status.ProxyFallbackReason != "" {
		fallback := proxyFallbackNotice(status.ConfiguredProxyPort, status.ProxyAddr, status.ProxyFallbackReason)
		if fallback == "" {
			fallback = status.ProxyFallbackReason
		}
		_, _ = fmt.Fprintf(tw, "Fallback\t%s\n", fallback)
	}
	_ = tw.Flush()
}
