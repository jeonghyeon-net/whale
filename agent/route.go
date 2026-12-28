package agent

import (
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type Route struct {
	Provider loop.ProviderName
	Model    session.ModelID
	Effort   loop.Effort
}

func ParseRoute(path string, effort loop.Effort) (Route, error) {
	provider, model, isComplete := strings.Cut(path, "/")
	if !isComplete || provider == "" || model == "" {
		return {}, fmt.Errorf("%q must look like <provider>/<model>", path)
	}
	return {Provider: loop.ProviderName(provider), Model: session.ModelID(model), Effort: effort}, nil
}

func (r Route) Path() string { return string(r.Provider) + "/" + string(r.Model) }

func (r Route) String() string {
	if r.Effort == "" {
		return r.Path()
	}
	return r.Path() + " (" + string(r.Effort) + ")"
}
