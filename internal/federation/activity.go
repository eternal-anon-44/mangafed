package federation

// Activity represents the core ActivityStreams payload sent between servers.
type Activity struct {
	Context []string    `json:"@context"`
	ID      string      `json:"id"`
	Type    string      `json:"type"`  // e.g., "Follow", "Announce", "Create", "Undo"
	Actor   string      `json:"actor"` // The URL of the user performing the action
	Object  interface{} `json:"object"` // The target of the action (a URL or nested object)
}