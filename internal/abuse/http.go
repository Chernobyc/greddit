package abuse

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/securitylog"
)

// ProxyTrust identifies the socket peers authorized to set X-Real-IP.
type ProxyTrust []netip.Prefix

func ParseProxyTrust(values []string) (ProxyTrust, error) {
	var peers ProxyTrust
	for _, value := range values {
		if addr, err := netip.ParseAddr(value); err == nil && addr.Zone() == "" {
			addr = addr.Unmap()
			peers = append(peers, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil || prefix.Addr().Is4In6() {
			return nil, fmt.Errorf("invalid trusted proxy address or CIDR %q", value)
		}
		peers = append(peers, prefix.Masked())
	}
	return peers, nil
}

func (peers ProxyTrust) SourceIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return "unknown"
	}
	addr = addr.WithZone("").Unmap()
	for _, peer := range peers {
		if !peer.Contains(addr) {
			continue
		}
		values := r.Header.Values("X-Real-IP")
		if len(values) == 1 {
			if forwarded, err := netip.ParseAddr(values[0]); err == nil && forwarded.Zone() == "" {
				return forwarded.Unmap().String()
			}
		}
		break
	}
	return addr.String()
}

// TooManyRequests communicates the retry delay without disclosing the key.
func TooManyRequests(c *echo.Context, wait time.Duration) error {
	securitylog.Event(c, "rate_limit", "denied", "quota_exhausted", 0)
	minutes := (wait + time.Minute - 1) / time.Minute
	c.Response().Header().Set("Retry-After", strconv.FormatInt(int64(minutes)*60, 10))
	c.Response().Header().Set("Cache-Control", "no-store")
	return echo.NewHTTPError(http.StatusTooManyRequests, "Too many requests. Wait before trying again.")
}
