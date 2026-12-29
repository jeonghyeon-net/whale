package agent

import (
	"errors"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
)

func (a *Agent) ReloadMCPServers() error {
	a.changes.Lock()
	defer a.changes.Unlock()
	if a.loop.IsRunning() || a.team.isAnyMemberBusy() {
		return loop.ErrRunning
	}
	previous, loaded := a.currentModel().servers, a.team.openServers(a.currentModel().maxOutputBytes)
	if err := a.team.replaceServers(loaded); err != nil {
		loaded.Close()
		return err
	}
	previous.Close()
	return errors.Join(loaded.Problems()...)
}

func (t *team) replaceServers(loaded *mcp.Servers) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if len(t.awakeMembers()) > 0 {
		return loop.ErrRunning
	}
	return t.lead.loop.ChangeModel(func() (loop.Model, []loop.Tool, error) { return t.install(loaded) })
}

func (t *team) install(loaded *mcp.Servers) (loop.Model, []loop.Tool, error) {
	t.opening.Lock()
	defer t.opening.Unlock()
	models := t.modelsWith(loaded)
	next := models[t.lead.currentModel().route]
	if err := t.lead.session.Configure(next.setup); err != nil {
		return nil, nil, err
	}
	t.use(loaded, models)
	return next, t.lead.tools(next), nil
}

func (t *team) modelsWith(loaded *mcp.Servers) map[Route]*model {
	models := map[Route]*model{}
	for route, known := range t.models {
		models[route] = t.equip(*known, loaded)
	}
	return models
}

func (t *team) use(servers *mcp.Servers, models map[Route]*model) {
	t.servers, t.models = servers, models
	t.lead.model.Store(models[t.lead.currentModel().route])
	for _, asleep := range t.members {
		asleep.model = models[asleep.model.route]
	}
}
