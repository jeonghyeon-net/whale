package agent

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
)

func (a *Agent) ReloadMCPServers() error {
	return a.ReloadMCPServersContext(context.Background())
}

func (a *Agent) ReloadMCPServersContext(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := lockContext(ctx, &a.changes); err != nil {
		return err
	}
	defer a.changes.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if a.loop.IsRunning() || a.team.isAnyMemberBusy() {
		return loop.ErrRunning
	}
	previous := a.currentModel().servers
	loaded := a.team.openServers(ctx)
	if err := ctx.Err(); err != nil {
		loaded.Close()
		return err
	}
	if err := a.team.replaceServers(ctx, loaded); err != nil {
		loaded.Close()
		return err
	}
	previous.Close()
	return errors.Join(loaded.Problems()...)
}

func lockContext(ctx context.Context, mutex *sync.Mutex) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for {
		if mutex.TryLock() {
			if err := ctx.Err(); err != nil {
				mutex.Unlock()
				return err
			}
			return nil
		}
		timer := time.NewTimer(time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (t *team) replaceServers(ctx context.Context, loaded *mcp.Servers) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := lockContext(ctx, &t.opening); err != nil {
		return err
	}
	defer t.opening.Unlock()
	t.mutex.Lock()
	if len(t.awakeMembers()) > 0 {
		t.mutex.Unlock()
		return loop.ErrRunning
	}
	t.mutex.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	models := t.modelsWith(loaded)
	next := t.renewed(t.lead.currentModel(), models, loaded)
	return t.lead.loop.ChangeModel(func() (loop.Model, []loop.Tool, error) {
		t.mutex.Lock()
		if err := ctx.Err(); err != nil {
			t.mutex.Unlock()
			return nil, nil, err
		}
		if len(t.awakeMembers()) > 0 {
			t.mutex.Unlock()
			return nil, nil, loop.ErrRunning
		}
		t.reloading = true
		t.reloaded = make(chan struct{})
		t.mutex.Unlock()
		previousSetup := t.lead.currentModel().setup
		err := t.lead.session.Configure(next.setup)
		if err == nil && ctx.Err() != nil {
			err = errors.Join(ctx.Err(), t.lead.session.Configure(previousSetup))
		}
		t.mutex.Lock()
		if err != nil {
			t.reloading = false
			close(t.reloaded)
			t.reloaded = nil
			t.mutex.Unlock()
			return nil, nil, err
		}
		t.use(next, loaded, models)
		t.reloading = false
		close(t.reloaded)
		t.reloaded = nil
		t.mutex.Unlock()
		return next, t.lead.tools(next), nil
	})
}

func (t *team) modelsWith(loaded *mcp.Servers) map[Route]*model {
	models := map[Route]*model{}
	for route, known := range t.models {
		models[route] = t.equip(*known, loaded)
	}
	return models
}

func (t *team) renewed(held *model, models map[Route]*model, loaded *mcp.Servers) *model {
	if known := models[held.route]; known != nil {
		return known
	}
	equipped := t.equip(*held, loaded)
	models[held.route] = equipped
	return equipped
}

func (t *team) use(next *model, servers *mcp.Servers, models map[Route]*model) {
	t.servers, t.models = servers, models
	t.lead.model.Store(next)
	for _, asleep := range t.members {
		asleep.model = t.renewed(asleep.model, models, servers)
	}
}
