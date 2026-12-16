package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)


func (s *Store) MarkAttendance(ctx context.Context, student Student, similarity float64, now time.Time) (Attendance, bool, error) {
	return s.markAttendance(ctx, 0, student, similarity, now, "face")
}

// MarkAttendanceForUser creates or updates the daily attendance record owned
// by the authenticated account. Different accounts may record the same
// student independently on the same day.
func (s *Store) MarkAttendanceForUser(ctx context.Context, ownerUserID int64, student Student, similarity float64, now time.Time) (Attendance, bool, error) {
	if ownerUserID <= 0 {
		return Attendance{}, false, errors.New("invalid attendance owner")
	}
	return s.markAttendance(ctx, ownerUserID, student, similarity, now, "face")
}

func (s *Store) MarkQRAttendanceForUser(ctx context.Context, ownerUserID int64, student Student, similarity float64, now time.Time) (Attendance, bool, error) {
	if ownerUserID <= 0 {
		return Attendance{}, false, errors.New("invalid attendance owner")
	}
	return s.markAttendance(ctx, ownerUserID, student, similarity, now, "qr")
}

func (s *Store) markAttendance(ctx context.Context, ownerUserID int64, student Student, similarity float64, now time.Time, source string) (Attendance, bool, error) {
	if student.ID <= 0 {
		return Attendance{}, false, errors.New("invalid attendance student")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Attendance{}, false, err
	}
	defer tx.Rollback()

	if ownerUserID > 0 {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE id=?", ownerUserID).Scan(&exists); err != nil {
			return Attendance{}, false, err
		}
		if exists == 0 {
			return Attendance{}, false, errors.New("attendance account is no longer active")
		}
	}

	day := now.Format("2006-01-02")
	nowUnix := now.Unix()
	result, err := tx.ExecContext(ctx,
		"INSERT OR IGNORE INTO attendance(student_id,owner_user_id,day,checked_at,last_seen_at,recognition_count,similarity,checkin_type) VALUES(?,?,?,?,?,?,?,?)",
		student.ID, ownerUserID, day, nowUnix, nowUnix, 1, similarity, source,
	)
	if err != nil {
		return Attendance{}, false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Attendance{}, false, err
	}
	created := affected == 1
	if !created {
		if _, err := tx.ExecContext(ctx,
			"UPDATE attendance SET last_seen_at=?,recognition_count=CASE WHEN recognition_count<1 THEN 2 ELSE recognition_count+1 END,checkin_type=CASE WHEN checkin_type='' OR checkin_type=? THEN ? ELSE 'mixed' END WHERE student_id=? AND day=? AND owner_user_id=?",
			nowUnix, source, source, student.ID, day, ownerUserID,
		); err != nil {
			return Attendance{}, false, err
		}
	}

	var record Attendance
	var checkedAt, lastSeenAt int64
	err = tx.QueryRowContext(ctx, `
        SELECT a.id,s.id,s.student_no,s.name,s.class_name,a.day,a.checked_at,
               COALESCE(NULLIF(a.last_seen_at,0),a.checked_at),
               CASE WHEN a.recognition_count<1 THEN 1 ELSE a.recognition_count END,
               a.similarity,a.checkin_type
        FROM attendance a JOIN students s ON s.id=a.student_id
        WHERE a.student_id=? AND a.day=? AND a.owner_user_id=?`, student.ID, day, ownerUserID,
	).Scan(
		&record.ID, &record.StudentID, &record.StudentNo, &record.Name, &record.ClassName,
		&record.Day, &checkedAt, &lastSeenAt, &record.RecognitionCount, &record.Similarity, &record.CheckinType,
	)
	if err != nil {
		return Attendance{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Attendance{}, false, err
	}
	record.CheckedAt = time.Unix(checkedAt, 0).In(now.Location()).Format("2006-01-02 15:04:05")
	record.LastSeenAt = time.Unix(lastSeenAt, 0).In(now.Location()).Format("2006-01-02 15:04:05")
	return record, created, nil
}

func (s *Store) ListAttendance(ctx context.Context, day string) ([]Attendance, error) {
	return s.listAttendance(ctx, day, nil)
}

func (s *Store) ListAttendanceForUser(ctx context.Context, ownerUserID int64, day string) ([]Attendance, error) {
	if ownerUserID <= 0 {
		return nil, errors.New("invalid attendance owner")
	}
	return s.listAttendance(ctx, day, &ownerUserID)
}

func (s *Store) listAttendance(ctx context.Context, day string, ownerUserID *int64) ([]Attendance, error) {
	day = strings.TrimSpace(day)
	if day == "" {
		day = time.Now().Format("2006-01-02")
	}
	query := `
        SELECT a.id,s.id,s.student_no,s.name,s.class_name,a.day,a.checked_at,
               COALESCE(NULLIF(a.last_seen_at,0),a.checked_at),
               CASE WHEN a.recognition_count<1 THEN 1 ELSE a.recognition_count END,
               a.similarity,a.checkin_type,
               COUNT(snap.id)
        FROM attendance a JOIN students s ON s.id=a.student_id
        LEFT JOIN attendance_snapshots snap ON snap.attendance_id=a.id
        WHERE a.day=?`
	args := []any{day}
	if ownerUserID != nil {
		query += " AND a.owner_user_id=?"
		args = append(args, *ownerUserID)
	}
	query += " GROUP BY a.id,s.id ORDER BY a.checked_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Attendance, 0)
	for rows.Next() {
		var record Attendance
		var checkedAt, lastSeenAt int64
		var snapshotCount int
		if err := rows.Scan(
			&record.ID, &record.StudentID, &record.StudentNo, &record.Name, &record.ClassName,
			&record.Day, &checkedAt, &lastSeenAt, &record.RecognitionCount, &record.Similarity,
			&record.CheckinType, &snapshotCount,
		); err != nil {
			return nil, err
		}
		record.SnapshotCount = snapshotCount
		record.SnapshotAvailable = snapshotCount > 0
		record.CheckedAt = time.Unix(checkedAt, 0).Format("2006-01-02 15:04:05")
		record.LastSeenAt = time.Unix(lastSeenAt, 0).Format("2006-01-02 15:04:05")
		out = append(out, record)
	}
	return out, rows.Err()
}

func (s *Store) AttendanceSeatBoard(ctx context.Context, className, day string) (AttendanceBoard, error) {
	return s.AttendanceSeatBoardAt(ctx, className, day, time.Now())
}

func (s *Store) AttendanceSeatBoardAt(ctx context.Context, className, day string, now time.Time) (AttendanceBoard, error) {
	className = strings.TrimSpace(className)
	if className == "" {
		return AttendanceBoard{}, errors.New("请选择班级")
	}
	day = strings.TrimSpace(day)
	if day == "" {
		day = now.Format("2006-01-02")
	}
	if _, err := time.ParseInLocation("2006-01-02", day, now.Location()); err != nil {
		return AttendanceBoard{}, errors.New("日期格式不正确")
	}

	var class Class
	loadClass := func() error {
		return s.db.QueryRowContext(ctx, `
			SELECT c.id,c.name,c.sort_order,c.seat_rows,c.seats_per_row,c.late_after,c.attendance_deadline,COUNT(s.id)
			FROM classes c
			LEFT JOIN students s ON TRIM(s.class_name)=c.name
			WHERE c.name=?
			GROUP BY c.id,c.name,c.sort_order,c.seat_rows,c.seats_per_row,c.late_after,c.attendance_deadline`, className,
		).Scan(
			&class.ID, &class.Name, &class.SortOrder, &class.SeatRows, &class.SeatsPerRow,
			&class.LateAfter, &class.Deadline, &class.StudentCount,
		)
	}
	err := loadClass()
	if errors.Is(err, sql.ErrNoRows) {
		if syncErr := s.syncExistingClasses(ctx); syncErr != nil {
			return AttendanceBoard{}, fmt.Errorf("sync student classes: %w", syncErr)
		}
		err = loadClass()
	}
	if errors.Is(err, sql.ErrNoRows) {
		return AttendanceBoard{}, errors.New("班级不存在")
	}
	if err != nil {
		return AttendanceBoard{}, err
	}

	lateTime, hasLate := classClock(day, class.LateAfter, now.Location())
	deadlineTime, hasDeadline := classClock(day, class.Deadline, now.Location())
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.id,s.student_no,s.name,s.class_name,s.seat_no,
		       CASE WHEN a.id IS NULL THEN 0 ELSE 1 END,
		       COALESCE(a.checked_at,0),
		       COALESCE(NULLIF(a.last_seen_at,0),a.checked_at,0),
		       COALESCE(a.recognition_count,0),
		       COALESCE(a.similarity,0)
		FROM students s
		LEFT JOIN (
			SELECT student_id,day,COUNT(*) AS id,MIN(checked_at) AS checked_at,
			       MAX(COALESCE(NULLIF(last_seen_at,0),checked_at)) AS last_seen_at,
			       SUM(CASE WHEN recognition_count<1 THEN 1 ELSE recognition_count END) AS recognition_count,
			       MAX(similarity) AS similarity
			FROM attendance
			WHERE day=?
			GROUP BY student_id,day
		) a ON a.student_id=s.id AND a.day=?
		WHERE TRIM(s.class_name)=?
		ORDER BY CASE WHEN s.seat_no>0 THEN 0 ELSE 1 END,s.seat_no,s.student_no,s.id`,
		day, day, className,
	)
	if err != nil {
		return AttendanceBoard{}, err
	}
	defer rows.Close()

	board := AttendanceBoard{Day: day, Class: class, Students: make([]SeatAttendance, 0)}
	assignedSeats := 0
	for rows.Next() {
		var item SeatAttendance
		var signed int
		var checkedAt, lastSeenAt int64
		if err := rows.Scan(
			&item.StudentID, &item.StudentNo, &item.Name, &item.ClassName, &item.SeatNo,
			&signed, &checkedAt, &lastSeenAt, &item.RecognitionCount, &item.Similarity,
		); err != nil {
			return AttendanceBoard{}, err
		}
		item.Signed = signed == 1
		if item.SeatNo > 0 {
			assignedSeats++
		} else {
			board.Unassigned++
		}
		if item.Signed {
			board.Signed++
			checked := time.Unix(checkedAt, 0).In(now.Location())
			lastSeen := time.Unix(lastSeenAt, 0).In(now.Location())
			item.CheckedAt = checked.Format("15:04:05")
			item.LastSeenAt = lastSeen.Format("15:04:05")
			if item.RecognitionCount < 1 {
				item.RecognitionCount = 1
			}
			if hasLate && checked.After(lateTime) {
				item.Status = "late"
				board.Late++
			} else {
				item.Status = "signed"
				board.OnTime++
			}
		} else {
			board.Unsigned++
			if hasDeadline && !now.Before(deadlineTime) {
				item.Status = "absent"
				board.Absent++
			} else {
				item.Status = "waiting"
				board.Waiting++
			}
		}
		board.Students = append(board.Students, item)
	}
	if err := rows.Err(); err != nil {
		return AttendanceBoard{}, err
	}
	board.Total = len(board.Students)
	capacity := class.SeatRows * class.SeatsPerRow
	if capacity > assignedSeats {
		board.EmptySeats = capacity - assignedSeats
	}
	return board, nil
}

func classClock(day, clock string, location *time.Location) (time.Time, bool) {
	clock = strings.TrimSpace(clock)
	if clock == "" {
		return time.Time{}, false
	}
	value, err := time.ParseInLocation("2006-01-02 15:04", day+" "+clock, location)
	if err != nil {
		return time.Time{}, false
	}
	return value, true
}

func (s *Store) CountStudents(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM students").Scan(&n)
	return n, err
}
