package services

import (
	"context"
	"time"

	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"github.com/ronishg27/rfid_attendance/repo"
)

type ScanLogService interface {
	// Define methods related to scan log management here
	LogScan(ctx context.Context, q *my_queries.Query, rfid string, scanTime time.Time, deviceID string, recognized bool) error
	FetchAllScanLog(ctx context.Context, q *my_queries.Query) ([]*tenant.ScanLog, error)
}

type scanLogService struct {
	// Add dependencies like repositories if needed
	scanLogRepo repo.ScanLogRepo
}

func NewScanLogService(scanLogRepo repo.ScanLogRepo) ScanLogService {
	return &scanLogService{
		scanLogRepo: scanLogRepo,
	}
}

func (s *scanLogService) LogScan(ctx context.Context, q *my_queries.Query, rfid string, scanTime time.Time, deviceID string, recognized bool) error {
	// Implement methods for scan log management here
	err := s.scanLogRepo.CreateScanLog(ctx, rfid, q, scanTime, deviceID, recognized)
	return err
}

func (s *scanLogService) FetchAllScanLog(ctx context.Context, q *my_queries.Query) ([]*tenant.ScanLog, error) {
	return s.scanLogRepo.GetAllScanLogs(ctx, q)

}
