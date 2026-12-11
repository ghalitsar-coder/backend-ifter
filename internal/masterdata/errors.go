package masterdata

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid master data")
	ErrNotFound        = errors.New("record not found in school")
	ErrConflict        = errors.New("record already exists or was changed")
	ErrInvalidRelation = errors.New("related records or dates are invalid for this school")
	ErrPeriodLocked    = errors.New("attendance has been verified for this period")
)
