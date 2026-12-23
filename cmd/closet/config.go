package main

import (
	"cmp"
	"errors"
	"net"
	"strings"
)

type config struct {
	addr       string
	siteAddr   string
	dataDir    string
	teamDomain string
	aud        string
	siteAud    string
	publicURL  string
	uploads    bool
	noAuth     bool
}

func loadConfig(get func(string) string) (config, error) {
	or := func(k, def string) string { return cmp.Or(get(k), def) }
	c := config{
		addr:       or("CLOSET_MCP_ADDR", "127.0.0.1:8081"),
		siteAddr:   or("CLOSET_SITE_ADDR", "127.0.0.1:8080"),
		dataDir:    dataDir(get),
		teamDomain: get("CLOSET_ACCESS_TEAM_DOMAIN"),
		aud:        get("CLOSET_ACCESS_AUD"),
		siteAud:    get("CLOSET_SITE_ACCESS_AUD"),
		publicURL:  or("CLOSET_PUBLIC_URL", "http://127.0.0.1:8081"),
		uploads:    get("CLOSET_UPLOAD_LINKS") == "1",
		noAuth:     get("CLOSET_INSECURE_NO_AUTH") == "1",
	}
	if c.addr == c.siteAddr {
		return c, errors.New("CLOSET_SITE_ADDR and CLOSET_MCP_ADDR must be different")
	}
	if c.noAuth {
		for _, addr := range []string{c.addr, c.siteAddr} {
			host, _, err := net.SplitHostPort(addr)
			if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
				return c, errors.New("CLOSET_INSECURE_NO_AUTH=1 only works on loopback addresses such as 127.0.0.1:8081")
			}
		}
		return c, nil
	}
	if !strings.HasPrefix(c.teamDomain, "https://") || c.aud == "" || c.siteAud == "" {
		return c, errors.New("set CLOSET_ACCESS_TEAM_DOMAIN (https://<team>.cloudflareaccess.com), CLOSET_ACCESS_AUD and CLOSET_SITE_ACCESS_AUD")
	}
	return c, nil
}

func dataDir(get func(string) string) string { return cmp.Or(get("CLOSET_DATA_DIR"), "data") }
