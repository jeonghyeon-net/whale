package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestChangedServersAreReloaded(t *testing.T) {
	c := chatIn(t)
	c.lead = startLead(t, c)
	c.servers.stamp = serverStamp(c.launch.options.Home, c.launch.options.Directory)
	c.reloadChangedServers()
	want(t, c.servers.isReloading, false)
	write(t, filepath.Join(c.launch.options.Directory, ".mcp.json"), []byte(`{"mcpServers":{}}`))
	c.servers.checked = {}
	c.reloadChangedServers()
	eventually(t, c, func() bool { return !c.servers.isReloading })
	want(t, strings.Contains(visible(c.feed.takeNew(80, false)), say.mcpReloaded), true)
	want(t, c.servers.stamp, serverStamp(c.launch.options.Home, c.launch.options.Directory))
}
