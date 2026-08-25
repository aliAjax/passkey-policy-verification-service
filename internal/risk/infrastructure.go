package risk

type WebhookNotifier struct{ URL string }

func (n WebhookNotifier) Enabled() bool { return n.URL != "" }
