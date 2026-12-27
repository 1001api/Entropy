package config

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Preserve integer IDs through response capture and world reloads.
func DecodeJSON(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(v); err != nil {
		return err
	}
	if len(bytes.TrimSpace(b[d.InputOffset():])) > 0 {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}

func LoadData(path string) ([]map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	bad := fmt.Errorf("%s: invalid or empty dataset", path)
	var rows []map[string]any
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		records, e := csv.NewReader(bytes.NewReader(b)).ReadAll()
		if e != nil || len(records) < 2 {
			return nil, bad
		}
		for _, record := range records[1:] {
			row := map[string]any{}
			for i, key := range records[0] {
				if strings.TrimSpace(key) == "" || row[key] != nil {
					return nil, bad
				}
				row[key] = record[i]
			}
			rows = append(rows, row)
		}
	case ".json":
		err = DecodeJSON(b, &rows)
	case ".yaml", ".yml":
		err = decode(b, &rows)
	default:
		return nil, bad
	}
	if err != nil || len(rows) == 0 {
		return nil, bad
	}
	for _, row := range rows {
		if len(row) == 0 {
			return nil, bad
		}
	}
	return rows, nil
}

func (c *Config) loadData(path string, d document) error {
	if d.Population.Accounts != "" {
		c.Accounts = relative(path, d.Population.Accounts)
		rows, e := LoadData(c.Accounts)
		if e != nil {
			return e
		}
		emails := map[string]bool{}
		for _, r := range rows {
			email, _ := r["email"].(string)
			password, _ := r["password"].(string)
			if strings.TrimSpace(email) == "" || password == "" || emails[email] {
				return fmt.Errorf("%s: accounts require distinct emails and nonempty passwords", c.Accounts)
			}
			emails[email] = true
		}
		c.Imported = rows
	}
	for name, file := range d.Datasets {
		if !namePattern.MatchString(name) {
			return fmt.Errorf("%s: invalid dataset name", path)
		}
		rows, e := LoadData(relative(path, file))
		if e != nil {
			return e
		}
		c.Data[name] = rows
	}
	return nil
}
