package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

const serverCheckInterval = time.Second

type serverWatch struct {
	stamp       string
	checked     time.Time
	isReloading bool
}

func serverStamp(home, directory string) string {
	return fileStamp(filepath.Join(home, ".whale", "mcp.json")) + " " + fileStamp(filepath.Join(directory, ".mcp.json"))
}

func fileStamp(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprint(info.ModTime().UnixNano(), info.Size())
}

func (c *chat) reloadChangedServers() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.lead == nil || c.servers.isReloading || time.Since(c.servers.checked) < serverCheckInterval || c.lead.IsAnyoneBusy() {
		return
	}
	c.servers.checked = time.Now()
	stamp := serverStamp(c.launch.options.Home, c.launch.options.Directory)
	if stamp != c.servers.stamp {
		c.servers.isReloading = true
		go c.reloadServers(c.lead, stamp)
	}
}

func (c *chat) reloadServers(lead *agent.Agent, stamp string) {
	err := lead.ReloadMCPServers()
	if err != nil && !errors.Is(err, loop.ErrRunning) {
		err = lead.ReloadMCPServers()
	}
	c.update(func() { c.finishReload(lead, stamp, err) })
}

func (c *chat) finishReload(lead *agent.Agent, stamp string, err error) {
	if c.lead != lead {
		return
	}
	c.servers.isReloading = false
	if errors.Is(err, loop.ErrRunning) {
		return
	}
	c.servers.stamp = stamp
	if err != nil {
		c.feed.fail(err)
		return
	}
	c.feed.note(say.mcpReloaded)
}
