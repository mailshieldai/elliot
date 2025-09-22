package utils

import (
    "net"
    "net/url"
    "regexp"
    "strings"
)

var domainRegex = regexp.MustCompile(`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[A-Za-z]{2,63}$`)

// ValidateTargetDomain validates a domain or full URL and returns the hostname.
func ValidateTargetDomain(input string) (string, bool) {
    in := strings.TrimSpace(strings.ToLower(input))
    if in == "" {
        return "", false
    }
    // Allow full URL; extract host
    if strings.Contains(in, "://") {
        u, err := url.Parse(in)
        if err != nil || u.Host == "" {
            return "", false
        }
        host := u.Hostname()
        if isValidDomain(host) || net.ParseIP(host) != nil {
            return host, true
        }
        return "", false
    }
    // Domain or IP
    if net.ParseIP(in) != nil {
        return in, true
    }
    if isValidDomain(in) {
        return in, true
    }
    return "", false
}

func isValidDomain(d string) bool {
    if len(d) < 3 || len(d) > 255 {
        return false
    }
    return domainRegex.MatchString(d)
}

