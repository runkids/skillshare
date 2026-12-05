package sync

type EntryClass string

const EntryModifiedCopy EntryClass = "modified_copy"

type EntryChange struct {
	Target      string     `json:"target"`
	Entry       string     `json:"entry"`
	Step        string     `json:"step"`
	Class       EntryClass `json:"class"`
	Reason      string     `json:"reason"`
	Fingerprint string     `json:"-"`
}
type DiscardEntry struct{ Target, Entry, Fingerprint string }
