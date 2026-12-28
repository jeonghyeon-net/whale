package ollama

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func checkAccounts(accounts []account) ([]account, error) {
	if len(accounts) == 0 {
		return nil, errors.New(`add at least one account, for example {"accounts":[{"name":"main","api_key":"..."}]}`)
	}
	var problems error
	for i := range accounts {
		problems = errors.Join(problems, accounts[i].complete(), checkName(accounts[:i], accounts[i].Name))
	}
	return accounts, problems
}

func checkName(earlier []account, name loop.AccountName) error {
	if name == "" {
		return fmt.Errorf(`account %d needs a "name"`, len(earlier)+1)
	}
	if slices.ContainsFunc(earlier, func(other account) bool { return other.Name == name }) {
		return fmt.Errorf("the account name %q is used twice, choose another one", name)
	}
	return nil
}

func (a *account) complete() error {
	if a.APIKey == "" && a.URL == "" {
		return fmt.Errorf(`account %q needs an "api_key", or "url": %q to use the local Ollama`, a.Name, localURL)
	}
	if a.URL == "" {
		a.URL = cloudURL
	}
	address, err := url.Parse(a.URL)
	if err != nil || address.Host == "" || (address.Scheme != "http" && address.Scheme != "https") {
		return fmt.Errorf(`the "url" of account %q must look like %q`, a.Name, localURL)
	}
	a.URL = strings.TrimRight(a.URL, "/")
	return nil
}
