package application

import (
	"fmt"
	"net/url"
	"strings"
)

// CheckBaseURL refuses an address requests cannot be sent to, such as localhost:8090 without
// http://. A {{variable}} is only known when the run starts, so it is left alone. name is what the
// user calls the setting.
func CheckBaseURL(name, raw string) error {
	if strings.Contains(raw, "{{") {
		return nil
	}
	u, err := url.Parse(raw)
	if err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return nil
	}
	return fmt.Errorf("%s %q must be a full http or https address, for example http://localhost:8080", name, raw)
}
