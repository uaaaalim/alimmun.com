package httpapi

import (
	"fmt"
	"net/http"
	"net/netip"
)

func ClientIP(r *http.Request) (string, error) {
	ip, err := netip.ParseAddr(r.Header.Get("X-Real-IP"))
	if err != nil {
		return "", fmt.Errorf("missing or invalid X-Real-IP")
	}
	return ip.Unmap().String(), nil
}
