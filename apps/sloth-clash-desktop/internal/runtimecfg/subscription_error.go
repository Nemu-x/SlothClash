package runtimecfg

import (
	"errors"
	"net/url"
)

// HideSubscriptionURL reduces the address in a net/http error to scheme and
// host. A subscription URL is a credential, and the error goes to the UI and
// the log. The cause stays matchable. asked is the URL of the request: the
// error of a refused relative redirect has no host of its own.
func HideSubscriptionURL(err error, asked *url.URL) error {
	var ue *url.Error
	if !errors.As(err, &ue) {
		return err
	}
	at := asked
	if u, perr := url.Parse(ue.URL); perr == nil && u.Host != "" {
		at = u
	}
	return &url.Error{Op: ue.Op, URL: at.Scheme + "://" + at.Host, Err: ue.Err}
}
