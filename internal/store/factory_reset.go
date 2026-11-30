package store

import "context"

// ResetFactory removes all school data, accounts, cameras, attendance
// photographs, recognition statistics and persisted application overrides.
// The executable, model files, runtime libraries, TLS identity and service
// configuration live outside the store and are intentionally preserved.
func (s *Store) ResetFactory(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, table := range []string{
		"attendance_snapshots",
		"attendance",
		"face_samples_archive",
		"face_samples",
		"students",
		"classes",
		"recognition_stats_seen",
		"cameras",
		"auth_sessions",
		"users",
		"app_settings",
	} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sqlite_sequence
		WHERE name IN (
			'attendance_snapshots','attendance','face_samples_archive','face_samples',
			'students','classes','recognition_stats_seen','cameras','auth_sessions','users'
		)`); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	// The attendance rows are already gone. This second step removes the
	// corresponding JPEG files from the dedicated snapshot directory.
	_, err = s.ClearAttendanceSnapshots(ctx)
	return err
}
