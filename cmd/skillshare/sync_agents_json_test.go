package main

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestWriteAgentsJSON_ReportsTheErrorThatStoppedTheRun(t *testing.T) {
	out := captureStdout(t, func() {
		_ = writeAgentsJSON(nil, nil, nil, time.Now(), errors.New("cannot discover agents: boom"))
	})
	var got syncAgentsJSONOutput
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if got.Error != "cannot discover agents: boom" {
		t.Errorf("error = %q, want the run's error", got.Error)
	}
}
