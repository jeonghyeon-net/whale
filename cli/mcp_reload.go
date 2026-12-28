package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

func mcpConfigPaths(home, directory string) []string {
	return []string{
		filepath.Join(home, ".whale", "mcp.json"),
		filepath.Join(directory, ".mcp.json"),
	}
}

func mcpConfigStamp(home, directory string) string {
	stamp := ""
	for _, path := range mcpConfigPaths(home, directory) {
		info, err := os.Stat(path)
		if err != nil {
			stamp += path + ":missing;"
			continue
		}
		stamp += fmt.Sprintf("%s:%d:%d;", path, info.ModTime().UnixNano(), info.Size())
	}
	return stamp
}

func (c *chat) reloadMCPIfChanged(lead *agent.Agent) {
	if lead == nil {
		return
	}
	options := c.launch.options
	stamp := mcpConfigStamp(options.Home, options.Directory)
	c.mutex.Lock()
	if c.mcpReloading || c.lead != lead || c.mcpStamp == stamp {
		c.mutex.Unlock()
		return
	}
	c.mcpReloading = true
	c.mutex.Unlock()
	go func() {
		err := lead.ReloadMCPServers()
		c.update(func() {
			c.mcpReloading = false
			if errors.Is(err, loop.ErrRunning) {
				return
			}
			c.mcpStamp = stamp
			if err != nil {
				c.feed.fail(err)
				return
			}
			c.feed.note(tr("mcp_reloaded"))
		})
	}()
}
