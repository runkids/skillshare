package plugin

// EnvForTest is what the plugin commands set for an account.
func (a Account) EnvForTest() []string { return a.env() }
