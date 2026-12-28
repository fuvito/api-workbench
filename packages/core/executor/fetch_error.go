package executor

import (
	"fmt"
	"net/url"
)

// FetchError puts what happened in plain words before the error of reading a file from address. An
// error it does not know is returned as it is. The original stays in the chain and in the text.
func FetchError(address string, err error) error {
	known := Explain(err)
	u, parseErr := url.Parse(address)
	if known == nil || parseErr != nil || u.Host == "" {
		return err
	}
	switch known.Kind {
	case ExplainRefused:
		return fmt.Errorf("the server at %s did not answer: check that it is running (%w)", u.Host, err)
	case ExplainNameNotFound:
		return fmt.Errorf("the server name %s could not be looked up: check its spelling and your network (%w)", u.Hostname(), err)
	case ExplainTimeout:
		return fmt.Errorf("the server at %s did not answer in time (%w)", u.Host, err)
	case ExplainTLS:
		return fmt.Errorf("a secure connection to %s could not be set up (%w)", u.Host, err)
	}
	return err
}
