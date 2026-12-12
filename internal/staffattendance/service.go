package staffattendance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

var (
	ErrInvalidDate     = errors.New("attendance date is invalid or in the future")
	ErrInvalidPeriod   = errors.New("attendance month or year is invalid")
	ErrInvalidStatus   = errors.New("staff attendance status is invalid")
	ErrInvalidNote     = errors.New("attendance note is too long")
	ErrInvalidRevision = errors.New("staff attendance revision is required and must be nonnegative")
	ErrConflict        = errors.New("staff attendance changed since it was displayed")
	ErrNotFound        = errors.New("active staff or school not found")
	ErrPeriodLocked    = errors.New("staff attendance recap is locked")
)

type Record struct {
	Date     string     `json:"tanggal"`
	Status   string     `json:"status"`
	Method   string     `json:"metode"`
	Note     *string    `json:"keterangan"`
	CheckIn  *time.Time `json:"jam_masuk"`
	CheckOut *time.Time `json:"jam_pulang"`
}

type DailyRow struct {
	Inactive     bool    `json:"inactive"`
	StaffID      int64   `json:"staff_id"`
	Name         string  `json:"nama"`
	PeriodLocked bool    `json:"period_locked"`
	Revision     int64   `json:"revision"`
	Attendance   *Record `json:"attendance"`
}

type DailyAttendance struct {
	Date     string     `json:"tanggal"`
	Today    string     `json:"today"`
	TimeZone string     `json:"time_zone"`
	Staff    []DailyRow `json:"staff"`
}

type PersonalHistory struct {
	Month    int      `json:"bulan"`
	Year     int      `json:"tahun"`
	TimeZone string   `json:"time_zone"`
	Records  []Record `json:"records"`
}

type ManualInput struct {
	Date     string  `json:"tanggal"`
	Status   string  `json:"status"`
	Note     *string `json:"keterangan"`
	Revision *int64  `json:"revision"`
}

type Repository interface {
	SchoolTimeZone(ctx context.Context, schoolID int64) (string, error)
	ListDaily(ctx context.Context, schoolID int64, date time.Time) ([]DailyRow, error)
	PutManual(ctx context.Context, schoolID, userID, staffID int64, date time.Time, input ManualInput) (DailyRow, error)
	ListPersonal(ctx context.Context, schoolID, userID int64, start, end time.Time) ([]Record, error)
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Daily(ctx context.Context, schoolID int64, value string) (DailyAttendance, error) {
	local, err := s.localTime(ctx, schoolID)
	if err != nil {
		return DailyAttendance{}, err
	}
	today := local.Format(time.DateOnly)
	if value == "" {
		value = today
	}
	date, err := parseDate(value, today)
	if err != nil {
		return DailyAttendance{}, err
	}
	staff, err := s.repo.ListDaily(ctx, schoolID, date)
	if err != nil {
		return DailyAttendance{}, fmt.Errorf("list staff daily attendance: %w", err)
	}
	return DailyAttendance{Date: value, Today: today, TimeZone: local.Location().String(), Staff: staff}, nil
}

func (s *Service) PutManual(ctx context.Context, schoolID, userID, staffID int64, input ManualInput) (DailyRow, error) {
	if input.Revision == nil || *input.Revision < 0 {
		return DailyRow{}, ErrInvalidRevision
	}
	switch input.Status {
	case "hadir", "terlambat", "izin", "sakit", "alpa":
	default:
		return DailyRow{}, ErrInvalidStatus
	}
	if input.Note != nil {
		note := strings.TrimSpace(*input.Note)
		if len([]rune(note)) > 500 {
			return DailyRow{}, ErrInvalidNote
		}
		input.Note = nil
		if note != "" {
			input.Note = &note
		}
	}
	local, err := s.localTime(ctx, schoolID)
	if err != nil {
		return DailyRow{}, err
	}
	date, err := parseDate(input.Date, local.Format(time.DateOnly))
	if err != nil {
		return DailyRow{}, err
	}
	row, err := s.repo.PutManual(ctx, schoolID, userID, staffID, date, input)
	if err != nil {
		return DailyRow{}, fmt.Errorf("save staff daily attendance: %w", err)
	}
	return row, nil
}

func (s *Service) Personal(ctx context.Context, schoolID, userID int64, month, year int) (PersonalHistory, error) {
	local, err := s.localTime(ctx, schoolID)
	if err != nil {
		return PersonalHistory{}, err
	}
	if month == 0 && year == 0 {
		month, year = int(local.Month()), local.Year()
	}
	if month < 1 || month > 12 || year < 1 || year > 9999 {
		return PersonalHistory{}, ErrInvalidPeriod
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	records, err := s.repo.ListPersonal(ctx, schoolID, userID, start, start.AddDate(0, 1, 0))
	if err != nil {
		return PersonalHistory{}, fmt.Errorf("list personal staff attendance: %w", err)
	}
	return PersonalHistory{Month: month, Year: year, TimeZone: local.Location().String(), Records: records}, nil
}

func (s *Service) localTime(ctx context.Context, schoolID int64) (time.Time, error) {
	zone, err := s.repo.SchoolTimeZone(ctx, schoolID)
	if database.IsNotFound(err) {
		return time.Time{}, ErrNotFound
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read staff attendance time zone: %w", err)
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, fmt.Errorf("load staff attendance time zone: %w", err)
	}
	return s.now().In(location), nil
}

func parseDate(value, today string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Year() < 1 || date.Format(time.DateOnly) != value || value > today {
		return time.Time{}, ErrInvalidDate
	}
	return date, nil
}
