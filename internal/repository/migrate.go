package repository

import (
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

var upMigrationRx = regexp.MustCompile(`^\d+_.+_up\.sql$`)

func Migration(db *sql.DB, path string) error {
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	var migrationFileNames []string
	for _, file := range files {
		if !file.IsDir() && upMigrationRx.MatchString(file.Name()) {
			migrationFileNames = append(migrationFileNames, file.Name())
		}
	}

	slices.Sort(migrationFileNames)

	for _, migrationFileName := range migrationFileNames {
		sqlBytes, err := os.ReadFile(filepath.Join(path, migrationFileName))
		if err != nil {
			return err
		}
		_, err = db.Exec(string(sqlBytes))
		if err != nil {
			return err
		}
	}

	return nil
}
