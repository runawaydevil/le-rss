package sqlite

import (
	"strings"
)

// MigrateV2 adiciona colunas em bases já criadas com o schema inicial.
func (db *DB) MigrateV2() error {
	alters := []string{
		`ALTER TABLE feeds ADD COLUMN favicon_url TEXT`,
		`ALTER TABLE entries ADD COLUMN content_html TEXT`,
	}
	for _, q := range alters {
		if _, err := db.Exec(q); err != nil {
			msg := strings.ToLower(err.Error())
			if strings.Contains(msg, "duplicate column") {
				continue
			}
			return err
		}
	}
	return nil
}
