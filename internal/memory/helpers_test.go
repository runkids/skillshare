package memory

// recallHits is Recall for tests that only look at the hits.
func recallHits(root, query string, limit int, history History) ([]Hit, error) {
	results, err := Recall(root, query, limit, history)
	return results.Hits, err
}

func archivedText(date, reason, body string) string {
	return "---\nstatus: deprecated\nx-skillshare-archived-at: \"" + date + "\"\nx-skillshare-archive-reason: \"" + reason + "\"\n---\n" + body
}
