package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

// OpenCodeResponse represents the JSON output from opencode -f json.
type OpenCodeResponse struct {
	Response string `json:"response"`
}

// ParseAndFormatOpenCodeLogs reads JSON output from opencode -f json
// and writes formatted output: the response goes to stdout, status info
// goes to stderr. Non-JSON content is passed through to stdout as-is.
func ParseAndFormatOpenCodeLogs(r io.Reader, stdout, stderr io.Writer) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("reading logs: %w", err)
	}

	if len(data) == 0 {
		return nil
	}

	var response OpenCodeResponse
	if err := json.Unmarshal(data, &response); err != nil {
		// Not valid JSON; pass through as-is.
		fmt.Fprintf(stdout, "%s\n", data)
		return nil
	}

	if response.Response != "" {
		fmt.Fprintf(stdout, "%s\n", response.Response)
	}

	fmt.Fprintf(stderr, "\n[result] completed\n")

	return nil
}
