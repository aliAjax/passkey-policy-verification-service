package audit

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

func ExportJSONL(w io.Writer, events []Event) error {
	bw := bufio.NewWriter(w)
	for _, e := range events {
		line, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("marshal audit event: %w", err)
		}
		if _, err := bw.Write(line); err != nil {
			return fmt.Errorf("write audit event: %w", err)
		}
		if err := bw.WriteByte('\n'); err != nil {
			return fmt.Errorf("write audit delimiter: %w", err)
		}
	}
	if err := bw.Flush(); err != nil {
		return fmt.Errorf("flush audit export: %w", err)
	}
	return nil
}

func ImportJSONL(r io.Reader, limit int) ([]Event, error) {
	scanner := bufio.NewScanner(io.LimitReader(r, 16<<20))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	events := make([]Event, 0)
	for scanner.Scan() {
		if limit > 0 && len(events) >= limit {
			return nil, fmt.Errorf("audit import limit exceeded")
		}
		var e Event
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("decode audit event: %w", err)
		}
		events = append(events, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan audit import: %w", err)
	}
	return events, nil
}
