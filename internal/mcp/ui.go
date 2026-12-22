package mcp

import (
	_ "embed"
	"errors"
	"regexp"
	"strings"
)

const (
	photoBoxURI = "ui://closet/foto-v1.html"
	uiMIMEType  = "text/html;profile=mcp-app"
)

//go:embed ui/foto.html
var photoBox string

// The official MCP Apps browser client, inlined so the photo box loads
// nothing from the network and runs under Claude's default sandbox policy.
//
//go:embed ui/vendor/ext-apps-1.7.5.js
var extApps string

var exportList = regexp.MustCompile(`export\s*\{([^{}]*)\};?\s*$`)
var appExport = regexp.MustCompile(`(?:^|,)\s*([\w$]+) as App\s*(?:,|$)`)

// photoBoxHTML puts the client in the page. An inline module can't be
// imported, so its export list becomes a global.
func photoBoxHTML() (string, error) {
	loc := exportList.FindStringSubmatchIndex(extApps)
	if loc == nil {
		return "", errors.New("ext-apps bundle: export list not found")
	}
	m := appExport.FindStringSubmatch(extApps[loc[2]:loc[3]])
	if m == nil {
		return "", errors.New("ext-apps bundle: App export not found")
	}
	client := extApps[:loc[0]] + "\nglobalThis.McpApp=" + m[1] + ";"
	if strings.Contains(strings.ToLower(client), "</script") {
		return "", errors.New("ext-apps bundle: can't be inlined")
	}
	return strings.Replace(photoBox, "/*EXT_APPS*/", client, 1), nil
}
