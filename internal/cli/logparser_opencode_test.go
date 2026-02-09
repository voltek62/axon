package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseAndFormatOpenCodeLogs(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantStdout string
		wantStderr string
	}{
		{
			name:       "json response",
			input:      `{"response": "Here is the explanation of context in Go."}`,
			wantStdout: "Here is the explanation of context in Go.\n",
			wantStderr: "\n[result] completed\n",
		},
		{
			name:       "empty response field",
			input:      `{"response": ""}`,
			wantStdout: "",
			wantStderr: "\n[result] completed\n",
		},
		{
			name:       "non-JSON passthrough",
			input:      "this is plain text output",
			wantStdout: "this is plain text output\n",
			wantStderr: "",
		},
		{
			name:       "empty input",
			input:      "",
			wantStdout: "",
			wantStderr: "",
		},
		{
			name: "multiline response",
			input: `{
  "response": "Line one.\nLine two.\nLine three."
}`,
			wantStdout: "Line one.\nLine two.\nLine three.\n",
			wantStderr: "\n[result] completed\n",
		},
		{
			name:       "json with extra whitespace",
			input:      `  { "response" : "Hello world" }  `,
			wantStdout: "Hello world\n",
			wantStderr: "\n[result] completed\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := ParseAndFormatOpenCodeLogs(strings.NewReader(tt.input), &stdout, &stderr)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout:\n got: %q\nwant: %q", got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr:\n got: %q\nwant: %q", got, tt.wantStderr)
			}
		})
	}
}
