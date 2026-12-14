package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func SaveHandoff(path string, record HandoffContext) error {
	if record.SessionID == "" || record.UserID == "" || record.Tenant == "" {
		return errors.New("session_and_user_required")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = json.NewEncoder(f).Encode(record); err != nil {
		return err
	}
	return f.Sync()
}
func LoadHandoff(path string, identity Identity) (HandoffContext, error) {
	f, err := os.Open(path)
	if err != nil {
		return HandoffContext{}, err
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 1024), 1<<20)
	var found HandoffContext
	ok := false
	for scan.Scan() {
		var row HandoffContext
		if err = json.Unmarshal(scan.Bytes(), &row); err != nil {
			return HandoffContext{}, fmt.Errorf("invalid_handoff_record: %w", err)
		}
		if row.SessionID == identity.SessionID && row.UserID == identity.UserID && row.Tenant == identity.Tenant {
			found = row
			ok = true
		}
	}
	if err = scan.Err(); err != nil {
		return HandoffContext{}, err
	}
	if !ok {
		return HandoffContext{}, os.ErrNotExist
	}
	return found, nil
}
