package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func (s *Store) init(ctx context.Context) error {
	statements := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=10000",
		"PRAGMA foreign_keys=ON",
		`CREATE TABLE IF NOT EXISTS students (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            student_no TEXT NOT NULL UNIQUE,
            name TEXT NOT NULL,
            class_name TEXT NOT NULL DEFAULT '',
            seat_no INTEGER NOT NULL DEFAULT 0,
            created_at INTEGER NOT NULL
        )`,
		`CREATE TABLE IF NOT EXISTS classes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL UNIQUE,
            sort_order INTEGER NOT NULL,
            seat_rows INTEGER NOT NULL DEFAULT 6,
            seats_per_row INTEGER NOT NULL DEFAULT 8,
            late_after TEXT NOT NULL DEFAULT '',
            attendance_deadline TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL
        )`,
		`CREATE TABLE IF NOT EXISTS face_samples (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            student_id INTEGER NOT NULL,
            embedding BLOB NOT NULL,
            label TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL,
            FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE
        )`,
		`CREATE TABLE IF NOT EXISTS attendance (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            student_id INTEGER NOT NULL,
            owner_user_id INTEGER NOT NULL DEFAULT 0,
            day TEXT NOT NULL,
            checked_at INTEGER NOT NULL,
            last_seen_at INTEGER NOT NULL DEFAULT 0,
            recognition_count INTEGER NOT NULL DEFAULT 1,
            similarity REAL NOT NULL,
            FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE,
            UNIQUE(student_id, day, owner_user_id)
        )`,
		`CREATE TABLE IF NOT EXISTS attendance_snapshots (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            attendance_id INTEGER NOT NULL,
            file_name TEXT NOT NULL UNIQUE,
            recognized_at INTEGER NOT NULL,
            FOREIGN KEY(attendance_id) REFERENCES attendance(id) ON DELETE CASCADE
        )`,
		`CREATE TABLE IF NOT EXISTS app_settings (
            key TEXT PRIMARY KEY,
            value TEXT NOT NULL DEFAULT ''
        )`,
		`CREATE TABLE IF NOT EXISTS recognition_stats_seen (
            kind TEXT NOT NULL,
            subject_key TEXT NOT NULL,
            created_at INTEGER NOT NULL,
            PRIMARY KEY(kind, subject_key)
        )`,
		`CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            username TEXT NOT NULL UNIQUE,
            password_hash TEXT NOT NULL,
            is_admin INTEGER NOT NULL DEFAULT 0,
            is_primary_admin INTEGER NOT NULL DEFAULT 0,
            can_edit_students INTEGER NOT NULL DEFAULT 0,
            can_add_students INTEGER NOT NULL DEFAULT 0,
            can_resample_faces INTEGER NOT NULL DEFAULT 0,
            can_arrange_seats INTEGER NOT NULL DEFAULT 0,
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL
        )`,
		`CREATE TABLE IF NOT EXISTS auth_sessions (
            token_hash TEXT PRIMARY KEY,
            user_id INTEGER NOT NULL,
            expires_at INTEGER NOT NULL,
            created_at INTEGER NOT NULL,
            FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
        )`,
		`CREATE TABLE IF NOT EXISTS cameras (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL UNIQUE,
            kind TEXT NOT NULL,
            device_id TEXT NOT NULL DEFAULT '',
            protocol TEXT NOT NULL DEFAULT 'browser',
            stream_url TEXT NOT NULL DEFAULT '',
            snapshot_url TEXT NOT NULL DEFAULT '',
            username TEXT NOT NULL DEFAULT '',
            password TEXT NOT NULL DEFAULT '',
            auth_mode TEXT NOT NULL DEFAULT 'none',
            agent_id TEXT NOT NULL DEFAULT '',
            agent_secret_hash TEXT NOT NULL DEFAULT '',
            width INTEGER NOT NULL DEFAULT 1280,
            height INTEGER NOT NULL DEFAULT 720,
            fps INTEGER NOT NULL DEFAULT 30,
            timeout_ms INTEGER NOT NULL DEFAULT 3000,
            tls_insecure INTEGER NOT NULL DEFAULT 0,
            is_default INTEGER NOT NULL DEFAULT 0,
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL
        )`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize database: %w", err)
		}
	}
	if err := s.migrateAttendanceSnapshots(ctx); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "users", "can_edit_settings", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "users", "is_primary_admin", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	// Existing installations had exactly one bootstrap administrator. Preserve
	// that account as the immutable primary administrator when upgrading.
	if _, err := s.db.ExecContext(ctx, `
		UPDATE users
		SET is_primary_admin=1
		WHERE id=(SELECT id FROM users WHERE is_admin=1 ORDER BY id ASC LIMIT 1)
		  AND NOT EXISTS (SELECT 1 FROM users WHERE is_primary_admin=1)
	`); err != nil {
		return fmt.Errorf("backfill primary administrator: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE users SET is_admin=1 WHERE is_primary_admin=1"); err != nil {
		return fmt.Errorf("preserve primary administrator role: %w", err)
	}
	if err := s.ensureColumn(ctx, "students", "seat_no", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "classes", "seat_rows", "INTEGER NOT NULL DEFAULT 6"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "classes", "seats_per_row", "INTEGER NOT NULL DEFAULT 8"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "classes", "late_after", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "classes", "attendance_deadline", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "attendance", "last_seen_at", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "attendance", "recognition_count", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE attendance SET last_seen_at=checked_at WHERE last_seen_at=0"); err != nil {
		return fmt.Errorf("backfill attendance last_seen_at: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE attendance SET recognition_count=1 WHERE recognition_count<1"); err != nil {
		return fmt.Errorf("backfill attendance recognition_count: %w", err)
	}
	if err := s.migrateAttendanceAccountScope(ctx); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "cameras", "agent_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "cameras", "agent_secret_hash", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.migrateFaceSamples(ctx); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "attendance", "checkin_type", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "face_samples", "original_photo", "BLOB"); err != nil {
		return err
	}
	if err := s.ensureColumn(ctx, "face_samples", "model_version", "TEXT NOT NULL DEFAULT 'sface-v1'"); err != nil {
		return err
	}
	if err := s.syncExistingClasses(ctx); err != nil {
		return err
	}
	for _, statement := range []string{
		"CREATE INDEX IF NOT EXISTS idx_face_samples_student ON face_samples(student_id, created_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_auth_sessions_user ON auth_sessions(user_id, expires_at)",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_users_single_primary_admin ON users(is_primary_admin) WHERE is_primary_admin=1",
		"CREATE INDEX IF NOT EXISTS idx_attendance_day ON attendance(day, checked_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_attendance_owner_day ON attendance(owner_user_id,day,checked_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_attendance_snapshots_recorded ON attendance_snapshots(attendance_id,recognized_at DESC,id DESC)",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_students_class_seat ON students(class_name,seat_no) WHERE seat_no > 0",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_cameras_default ON cameras(is_default) WHERE is_default=1",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_cameras_agent_id ON cameras(agent_id) WHERE agent_id <> ''",
	} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize database index: %w", err)
		}
	}
	return nil
}




func (s *Store) migrateAttendanceAccountScope(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, "PRAGMA table_info(attendance)")
	if err != nil {
		return err
	}
	hasOwnerUserID := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return err
		}
		if strings.EqualFold(name, "owner_user_id") {
			hasOwnerUserID = true
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if hasOwnerUserID {
		return nil
	}

	// Existing attendance belongs to the original primary administrator.
	// If setup has not happened yet, owner 0 is claimed by the first admin
	// inside CreateInitialAdmin after the account is created.
	if _, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
		return fmt.Errorf("disable foreign keys for attendance migration: %w", err)
	}
	defer func() {
		_, _ = s.db.ExecContext(context.Background(), "PRAGMA foreign_keys=ON")
	}()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `CREATE TABLE attendance_account_scope_new (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		owner_user_id INTEGER NOT NULL DEFAULT 0,
		day TEXT NOT NULL,
		checked_at INTEGER NOT NULL,
		last_seen_at INTEGER NOT NULL DEFAULT 0,
		recognition_count INTEGER NOT NULL DEFAULT 1,
		similarity REAL NOT NULL,
		FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE,
		UNIQUE(student_id,day,owner_user_id)
	)`); err != nil {
		return fmt.Errorf("create account-scoped attendance table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO attendance_account_scope_new(
			id,student_id,owner_user_id,day,checked_at,last_seen_at,recognition_count,similarity
		)
		SELECT a.id,a.student_id,
		       COALESCE((SELECT id FROM users WHERE is_primary_admin=1 ORDER BY id LIMIT 1),0),
		       a.day,a.checked_at,COALESCE(NULLIF(a.last_seen_at,0),a.checked_at),
		       CASE WHEN a.recognition_count<1 THEN 1 ELSE a.recognition_count END,
		       a.similarity
		FROM attendance a
	`); err != nil {
		return fmt.Errorf("copy legacy attendance records: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE attendance"); err != nil {
		return fmt.Errorf("replace legacy attendance table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "ALTER TABLE attendance_account_scope_new RENAME TO attendance"); err != nil {
		return fmt.Errorf("activate account-scoped attendance table: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit attendance account-scope migration: %w", err)
	}
	return nil
}

func (s *Store) migrateAttendanceSnapshots(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, "PRAGMA table_info(attendance_snapshots)")
	if err != nil { return err }
	hasID, hasRecognizedAt := false, false
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		switch strings.ToLower(name) {
		case "id": hasID = true
		case "recognized_at": hasRecognizedAt = true
		}
	}
	if err := rows.Close(); err != nil { return err }
	if hasID && hasRecognizedAt { return nil }

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil { return err }
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "ALTER TABLE attendance_snapshots RENAME TO attendance_snapshots_legacy"); err != nil {
		return fmt.Errorf("rename legacy attendance snapshots: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "CREATE TABLE attendance_snapshots (id INTEGER PRIMARY KEY AUTOINCREMENT, attendance_id INTEGER NOT NULL, file_name TEXT NOT NULL UNIQUE, recognized_at INTEGER NOT NULL, FOREIGN KEY(attendance_id) REFERENCES attendance(id) ON DELETE CASCADE)"); err != nil {
		return fmt.Errorf("create attendance snapshot timeline: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO attendance_snapshots(attendance_id,file_name,recognized_at) SELECT attendance_id,file_name,created_at*1000000000 FROM attendance_snapshots_legacy"); err != nil {
		return fmt.Errorf("preserve legacy attendance snapshot: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE attendance_snapshots_legacy"); err != nil {
		return fmt.Errorf("drop legacy attendance snapshots: %w", err)
	}
	return tx.Commit()
}

func (s *Store) ensureColumn(ctx context.Context, table, column, definition string) error {
	rows, err := s.db.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			return err
		}
		if strings.EqualFold(name, column) {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+column+" "+definition); err != nil {
		return fmt.Errorf("add %s.%s: %w", table, column, err)
	}
	return nil
}

func (s *Store) migrateFaceSamples(ctx context.Context) error {
	var schema string
	if err := s.db.QueryRowContext(ctx,
		"SELECT sql FROM sqlite_master WHERE type='table' AND name='face_samples'",
	).Scan(&schema); err != nil {
		return fmt.Errorf("inspect face_samples: %w", err)
	}

	upper := strings.ToUpper(schema)
	if strings.Contains(upper, "UNIQUE") {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		if _, err := tx.ExecContext(ctx, `CREATE TABLE face_samples_migrated (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            student_id INTEGER NOT NULL,
            embedding BLOB NOT NULL,
            label TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL,
            FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE
        )`); err != nil {
			return fmt.Errorf("create migrated face_samples: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO face_samples_migrated(id,student_id,embedding,label,created_at) SELECT id,student_id,embedding,'',created_at FROM face_samples",
		); err != nil {
			return fmt.Errorf("copy face_samples: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "DROP TABLE face_samples"); err != nil {
			return fmt.Errorf("replace face_samples: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "ALTER TABLE face_samples_migrated RENAME TO face_samples"); err != nil {
			return fmt.Errorf("rename face_samples: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return nil
	}

	rows, err := s.db.QueryContext(ctx, "PRAGMA table_info(face_samples)")
	if err != nil {
		return err
	}
	hasLabel := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		if strings.EqualFold(name, "label") {
			hasLabel = true
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if !hasLabel {
		if _, err := s.db.ExecContext(ctx, "ALTER TABLE face_samples ADD COLUMN label TEXT NOT NULL DEFAULT ''"); err != nil {
			return fmt.Errorf("add face sample label: %w", err)
		}
	}
	return nil
}

func (s *Store) syncExistingClasses(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT TRIM(class_name) FROM students WHERE TRIM(class_name) <> '' ORDER BY TRIM(class_name)")
	if err != nil {
		return fmt.Errorf("list existing student classes: %w", err)
	}
	defer rows.Close()

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, name := range names {
		if _, err := s.db.ExecContext(ctx, `
			INSERT OR IGNORE INTO classes(name,sort_order,created_at)
			VALUES(?, COALESCE((SELECT MAX(sort_order)+1 FROM classes), 1), ?)`,
			name, time.Now().Unix(),
		); err != nil {
			return fmt.Errorf("sync class %q: %w", name, err)
		}
	}
	return nil
}



// ActivateFaceModel archives embeddings generated by other model spaces before
// removing them from the active table. Student records, classes, attendance,
// cameras and accounts remain untouched.
func (s *Store) ActivateFaceModel(ctx context.Context, modelVersion string) error {
	if strings.TrimSpace(modelVersion) == "" {
		return fmt.Errorf("face model version is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS face_samples_archive (
			id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			embedding BLOB NOT NULL,
			label TEXT NOT NULL DEFAULT '',
			model_version TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			archived_at INTEGER NOT NULL,
			PRIMARY KEY(id, model_version)
		)`); err != nil {
		return fmt.Errorf("create historical face archive: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO face_samples_archive(id,student_id,embedding,label,model_version,created_at,archived_at)
		SELECT id,student_id,embedding,label,model_version,created_at,?
		FROM face_samples WHERE model_version<>?`, time.Now().Unix(), modelVersion); err != nil {
		return fmt.Errorf("archive old face embeddings: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM face_samples WHERE model_version<>?", modelVersion); err != nil {
		return fmt.Errorf("remove old face embeddings from active index: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
