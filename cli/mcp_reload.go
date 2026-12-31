package main

import (
	"context"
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
	if c.closed || c.lead == nil || c.servers.isReloading || time.Since(c.servers.checked) < serverCheckInterval || c.lead.IsAnyoneBusy() {
		return
	}
	if c.life == nil {
		c.life, c.cancelLife = context.WithCancel(context.Background())
	}
	c.servers.checked = time.Now()
	stamp := serverStamp(c.launch.options.Home, c.launch.options.Directory)
	if stamp != c.servers.stamp {
		c.servers.isReloading = true
		lead := c.lead
		ctx := c.life
		c.background.Add(1)
		go func() {
			defer c.background.Done()
			c.reloadServers(ctx, lead, stamp)
		}()
	}
}

func (c *chat) reloadServers(ctx context.Context, lead *agent.Agent, stamp string) {
	err := reloadWithRetry(func() error { return lead.ReloadMCPServersContext(ctx) })
	c.update(func() { c.finishReload(lead, stamp, err) })
}

func reloadWithRetry(reload func() error) error {
	err := reload()
	if errors.Is(err, loop.ErrRunning) {
		err = reload()
	}
	return err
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
