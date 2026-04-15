package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/gitnix/gitnix/internal/domain/contract"
)

func writeEnvelope(output io.Writer, asJSON bool, envelope contract.Envelope) error {
	if asJSON {
		encoder := json.NewEncoder(output)
		encoder.SetIndent("", "  ")
		return encoder.Encode(envelope)
	}

	if envelope.OK {
		if _, err := fmt.Fprintf(output, "%s: ok\n", envelope.Command); err != nil {
			return err
		}
		if len(envelope.Data) == 0 {
			_, err := fmt.Fprintln(output, "{}")
			return err
		}
		return writeSortedData(output, envelope.Data)
	}

	if _, err := fmt.Fprintf(output, "%s: failed\n", envelope.Command); err != nil {
		return err
	}

	if envelope.Error == nil {
		_, err := fmt.Fprintln(output, "error: unknown")
		return err
	}

	if _, err := fmt.Fprintf(output, "error: %s (%s)\n", envelope.Error.Message, envelope.Error.Code); err != nil {
		return err
	}
	if envelope.Error.Hint != "" {
		if _, err := fmt.Fprintf(output, "hint: %s\n", envelope.Error.Hint); err != nil {
			return err
		}
	}
	return nil
}

func writeSortedData(output io.Writer, data map[string]any) error {
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		payload, err := json.Marshal(data[key])
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(output, "%s: %s\n", key, string(payload)); err != nil {
			return err
		}
	}
	return nil
}
