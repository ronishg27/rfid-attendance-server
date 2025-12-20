package repo

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
)

type ScanLogRepo interface {
	// Define methods for scan log operations here
	CreateScanLog(ctx context.Context, RFID string, q *my_queries.Query, scanTime time.Time, deviceID string, recognized bool) error
	GetScanLogsByMemberID(ctx context.Context, memberID uuid.UUID, q *my_queries.Query) ([]*tenant.ScanLog, error)
	GetAllScanLogs(ctx context.Context, q *my_queries.Query) ([]*tenant.ScanLog, error)
}
type scanLogRepo struct{}

func NewScanLogRepo() ScanLogRepo {
	return &scanLogRepo{}
}

func (r *scanLogRepo) CreateScanLog(ctx context.Context, RFID string, q *my_queries.Query, scanTime time.Time, deviceID string, recognized bool) error {
	scanLog := &tenant.ScanLog{
		RFIDUID:    RFID,
		ID:         uuid.New(),
		ScannedAt:  scanTime,
		DeviceID:   deviceID,
		Recognized: recognized,
	}

	err := q.ScanLog.WithContext(ctx).Create(scanLog)
	return err
}

func (r *scanLogRepo) GetScanLogsByMemberID(ctx context.Context, memberID uuid.UUID, q *my_queries.Query) ([]*tenant.ScanLog, error) {
	// 1️⃣ Get member RFID
	member, err := q.Member.
		WithContext(ctx).
		Where(q.Member.ID.Eq(memberID)).
		First()

	if err != nil {
		return nil, err
	}
	// 2️⃣ Get scan logs by RFID
	scanLogs, err := q.ScanLog.
		WithContext(ctx).
		Where(q.ScanLog.RFIDUID.Eq(member.RFIDUID)).
		Find()
	return scanLogs, err
}

func (r *scanLogRepo) GetAllScanLogs(ctx context.Context, q *my_queries.Query) ([]*tenant.ScanLog, error) {

	log.Println(q.ScanLog.TableName())
	scanLogs, err := q.ScanLog.
		WithContext(ctx).
		Find()

	return scanLogs, err
}
