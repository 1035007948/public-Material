package services

import (
	"charity-material-service/src/models"
	"charity-material-service/src/repositories"
	"charity-material-service/src/schemas"
	"database/sql"
	"fmt"
	"time"
)

type StatisticsService struct {
	batchRepo     *repositories.MaterialBatchRepository
	sortingRepo   *repositories.SortingListRepository
	packageRepo   *repositories.MaterialPackageRepository
	quotaRepo     *repositories.CommunityQuotaRepository
	voucherRepo   *repositories.ReceiptVoucherRepository
	differenceRepo *repositories.DifferenceSheetRepository
	snapshotRepo  *repositories.StatisticsSnapshotRepository
	auditRepo     *repositories.AuditLogRepository
}

func NewStatisticsService(db *sql.DB) *StatisticsService {
	return &StatisticsService{
		batchRepo:     repositories.NewMaterialBatchRepository(db),
		sortingRepo:   repositories.NewSortingListRepository(db),
		packageRepo:   repositories.NewMaterialPackageRepository(db),
		quotaRepo:     repositories.NewCommunityQuotaRepository(db),
		voucherRepo:   repositories.NewReceiptVoucherRepository(db),
		differenceRepo: repositories.NewDifferenceSheetRepository(db),
		snapshotRepo:  repositories.NewStatisticsSnapshotRepository(db),
		auditRepo:     repositories.NewAuditLogRepository(db),
	}
}

func (s *StatisticsService) GetAccuracyStatistics(req *schemas.StatisticsQueryRequest) (*schemas.AccuracyStatisticsResponse, error) {
	response := &schemas.AccuracyStatisticsResponse{
		ByBatch:       []schemas.StatisticsItem{},
		ByResponsible: []schemas.StatisticsItem{},
	}

	sortingLists, err := s.sortingRepo.GetAll()
	if err != nil {
		return nil, err
	}

	batchMap := make(map[int64]*schemas.StatisticsItem)
	responsibleMap := make(map[string]*schemas.StatisticsItem)

	for _, list := range sortingLists {
		if list.TotalPackages > 0 {
			response.TotalSorted += list.TotalPackages
			response.CorrectSorted += list.SortedPackages

			if item, exists := batchMap[list.BatchID]; exists {
				item.Value += list.AccuracyRate
				item.Count++
			} else {
				batchMap[list.BatchID] = &schemas.StatisticsItem{
					Key:   fmt.Sprintf("batch_%d", list.BatchID),
					Value: list.AccuracyRate,
					Count: 1,
				}
			}

			if item, exists := responsibleMap[list.ResponsiblePerson]; exists {
				item.Value += list.AccuracyRate
				item.Count++
			} else {
				responsibleMap[list.ResponsiblePerson] = &schemas.StatisticsItem{
					Key:   list.ResponsiblePerson,
					Value: list.AccuracyRate,
					Count: 1,
				}
			}
		}
	}

	if response.TotalSorted > 0 {
		response.AccuracyRate = float64(response.CorrectSorted) / float64(response.TotalSorted) * 100
	}

	for _, item := range batchMap {
		if item.Count > 0 {
			item.Value = item.Value / float64(item.Count)
		}
		response.ByBatch = append(response.ByBatch, *item)
	}

	for _, item := range responsibleMap {
		if item.Count > 0 {
			item.Value = item.Value / float64(item.Count)
		}
		response.ByResponsible = append(response.ByResponsible, *item)
	}

	return response, nil
}

func (s *StatisticsService) GetCompletionStatistics(req *schemas.StatisticsQueryRequest) (*schemas.CompletionStatisticsResponse, error) {
	response := &schemas.CompletionStatisticsResponse{
		ByCommunity: []schemas.StatisticsItem{},
		ByDate:      []schemas.StatisticsItem{},
	}

	quotas, err := s.quotaRepo.GetAll()
	if err != nil {
		return nil, err
	}

	communityMap := make(map[string]*schemas.StatisticsItem)

	for _, quota := range quotas {
		response.TotalQuota += quota.AllocatedQuantity
		response.CompletedQuota += quota.ReceivedQuantity

		if item, exists := communityMap[quota.CommunityName]; exists {
			item.Value += float64(quota.ReceivedQuantity) / float64(quota.AllocatedQuantity) * 100
			item.Count++
		} else {
			if quota.AllocatedQuantity > 0 {
				communityMap[quota.CommunityName] = &schemas.StatisticsItem{
					Key:   quota.CommunityName,
					Value: float64(quota.ReceivedQuantity) / float64(quota.AllocatedQuantity) * 100,
					Count: 1,
				}
			}
		}
	}

	if response.TotalQuota > 0 {
		response.CompletionRate = float64(response.CompletedQuota) / float64(response.TotalQuota) * 100
	}

	for _, item := range communityMap {
		response.ByCommunity = append(response.ByCommunity, *item)
	}

	return response, nil
}

func (s *StatisticsService) GetSatisfactionStatistics(req *schemas.StatisticsQueryRequest) (*schemas.SatisfactionStatisticsResponse, error) {
	response := &schemas.SatisfactionStatisticsResponse{
		ByCommunity: []schemas.StatisticsItem{},
		ByBatch:     []schemas.StatisticsItem{},
	}

	quotas, err := s.quotaRepo.GetAll()
	if err != nil {
		return nil, err
	}

	communityMap := make(map[string]*schemas.StatisticsItem)
	batchMap := make(map[int64]*schemas.StatisticsItem)

	for _, quota := range quotas {
		response.TotalAllocated += quota.AllocatedQuantity
		response.TotalReceived += quota.ReceivedQuantity

		if item, exists := communityMap[quota.CommunityName]; exists {
			item.Value += float64(quota.ReceivedQuantity)
			item.Count++
		} else {
			communityMap[quota.CommunityName] = &schemas.StatisticsItem{
				Key:   quota.CommunityName,
				Value: float64(quota.ReceivedQuantity),
				Count: 1,
			}
		}

		if item, exists := batchMap[quota.BatchID]; exists {
			item.Value += float64(quota.ReceivedQuantity)
			item.Count++
		} else {
			batchMap[quota.BatchID] = &schemas.StatisticsItem{
				Key:   fmt.Sprintf("batch_%d", quota.BatchID),
				Value: float64(quota.ReceivedQuantity),
				Count: 1,
			}
		}
	}

	if response.TotalAllocated > 0 {
		response.SatisfactionRate = float64(response.TotalReceived) / float64(response.TotalAllocated) * 100
	}

	for _, item := range communityMap {
		response.ByCommunity = append(response.ByCommunity, *item)
	}

	for _, item := range batchMap {
		response.ByBatch = append(response.ByBatch, *item)
	}

	return response, nil
}

func (s *StatisticsService) SaveSnapshot(snapshotType, metricName string, value float64, batchID, communityID int64, sourceIDs string) error {
	snapshot := &models.StatisticsSnapshot{
		SnapshotCode: fmt.Sprintf("SNAP-%s-%s-%d", snapshotType, metricName, time.Now().UnixNano()),
		SnapshotType: snapshotType,
		SnapshotDate: time.Now().Format("2006-01-02"),
		BatchID:      batchID,
		CommunityID:  communityID,
		MetricName:   metricName,
		MetricValue:  value,
		Dimension:    fmt.Sprintf("%s_%s", snapshotType, metricName),
		SourceCount:  1,
		SourceIDs:    sourceIDs,
	}

	return s.snapshotRepo.Create(snapshot)
}

func (s *StatisticsService) CreateAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
	log := &models.AuditLog{
		LogCode:     fmt.Sprintf("LOG-%s-%d-%d", entityType, entityID, time.Now().UnixNano()),
		ActionType:  actionType,
		EntityType:  entityType,
		EntityID:    entityID,
		EntityCode:  entityCode,
		Operator:    operator,
		OperateTime: time.Now().Format("2006-01-02 15:04:05"),
		OldValue:    oldValue,
		NewValue:    newValue,
	}
	s.auditRepo.Create(log)
}
