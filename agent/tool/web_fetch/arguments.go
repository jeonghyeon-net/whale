package web_fetch

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
)

type arguments struct {
	URL           string `json:"url"`
	IdleTimeoutMS int64  `json:"idle_timeout_ms"`
}

func parseArguments(data jsontext.Value) (arguments, error) {
	var parsed arguments
	if err := json.Unmarshal(data, &parsed); err != nil {
		return parsed, fmt.Errorf("invalid arguments: %w", err)
	}
	parsed.URL = strings.TrimSpace(parsed.URL)
	return parsed, parsed.validate()
}

func (a arguments) validate() error {
	address, err := url.Parse(a.URL)
	if err != nil {
		return err
	}
	if !isWeb(address) {
		return errors.New("url must start with http:// or https:// and name a host")
	}
	return nil
}

func isWeb(address *url.URL) bool {
	return address.Host != "" && (address.Scheme == "http" || address.Scheme == "https")
}

const defaultIdleTimeout = 30 * time.Second

func (a arguments) idleTimeout() time.Duration {
	longest := math.MaxInt64 / int64(time.Millisecond)
	milliseconds := min(max(a.IdleTimeoutMS, 0), longest)
	return cmp.Or(time.Duration(milliseconds)*time.Millisecond, defaultIdleTimeout)
}
