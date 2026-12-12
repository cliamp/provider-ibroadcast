package config

import "strings"

type IBroadcastConfig struct {
	ClientID     string // OAuth client ID of the user's iBroadcast app
	ClientSecret string // OAuth client secret; only for an app that needs it
	Bitrate      string // stream bitrate: "128" (default), "96", "192", "256", "320" or "orig"
}

// IsSet reports whether the iBroadcast provider should be shown.
func (c IBroadcastConfig) IsSet() bool { return strings.TrimSpace(c.ClientID) != "" }
