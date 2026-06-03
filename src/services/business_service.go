package services

import (
	"charity-material-service/src/models"
	"charity-material-service/src/repositories"
	"charity-material-service/src/schemas"
	"database/sql"
	"fmt"
	"time"
)

type BusinessService struct {
	batchRepo     *repositories.MaterialBatchRepository
	sortingRepo   *repositories.SortingListRepository
	packageRepo   *repositories.MaterialPackageRepository
	quotaRepo     *repositories.CommunityQuotaRepository
	exceptionRepo *repositories.ExceptionEventRepository
	auditRepo     *repositories.AuditLogRepository
}

func NewBusinessService(db *sql.DB) *BusinessService {
	return &BusinessService{
		batchRepo:     repositories.NewMaterialBatchRepository(db),
		sortingRepo:   repositories.NewSortingListRepository(db),
		packageRepo:   repositories.NewMaterialPackageRepository(db),
		quotaRepo:     repositories.NewCommunityQuotaRepository(db),
		exceptionRepo: repositories.NewExceptionEventRepository(db),
		auditRepo:     repositories.NewAuditLogRepository(db),
	}
}

func (s *BusinessService) GenerateQuotas(req *schemas.GenerateQuotaRequest) (*schemas.GenerateQuotaResponse, error) {
	response := &schemas.GenerateQuotaResponse{
		GeneratedQuotas:  []schemas.GeneratedQuota{},
		OverIssueEvents:  []schemas.OverIssueEvent{},
		ValidationErrors: []string{},
	}

	batch, err := s.batchRepo.GetByID(req.BatchID)
	if err != nil {
		response.ValidationErrors = append(response.ValidationErrors, "物资批次不存在")
		return response, nil
	}

	if batch.Status != models.BatchStatusConfirmed {
		response.ValidationErrors = append(response.ValidationErrors, "物资批次尚未确认，无法生成配额")
		return response, nil
	}

	sortingLists, err := s.sortingRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var relatedSortingList *models.SortingList
	for _, sl := range sortingLists {
		if sl.BatchID == req.BatchID {
			relatedSortingList = &sl
			break
		}
	}

	if relatedSortingList == nil {
		response.ValidationErrors = append(response.ValidationErrors, "未找到关联的分拣清单")
	}

	quotas, err := s.quotaRepo.GetAll()
	if err != nil {
		return nil, err
	}

	for _, quota := range quotas {
		if quota.BatchID == req.BatchID {
			generatedQuota := schemas.GeneratedQuota{
				CommunityName:     quota.CommunityName,
				CommunityLevel:    quota.CommunityLevel,
				SuggestedQuantity: quota.SuggestedQuantity,
				AllocatedQuantity: quota.AllocatedQuantity,
				IsOverIssue:       quota.IsOverIssued,
			}
			response.GeneratedQuotas = append(response.GeneratedQuotas, generatedQuota)
			response.TotalQuotas++

			if quota.IsOverIssued && req.CheckOverIssue {
				overIssueEvent := schemas.OverIssueEvent{
					CommunityName: quota.CommunityName,
					Requested:     quota.AllocatedQuantity,
					Threshold:     1.2,
					OverAmount:    quota.AllocatedQuantity - quota.SuggestedQuantity,
				}
				response.OverIssueEvents = append(response.OverIssueEvents, overIssueEvent)

				event := &models.ExceptionEvent{
					EventCode:      fmt.Sprintf("EX-OVER-%d-%d", quota.ID, time.Now().Unix()),
					EventName:      fmt.Sprintf("配额超发异常-%s", quota.CommunityName),
					Status:         models.ExceptionStatusPending,
					EventType:      models.EventTypeQuotaOverIssue,
					Severity:       models.ExceptionSeverityHigh,
					EntityType:     "community_quota",
					EntityID:       quota.ID,
					TriggerField:   "allocated_quantity",
					TriggerValue:   fmt.Sprintf("%d", quota.AllocatedQuantity),
					ThresholdValue: 1.2,
					Handler:        quota.ResponsiblePerson,
					HandleDeadline: time.Now().Add(24 * time.Hour).Format("2006-01-02 15:04:05"),
					ResponsiblePerson: quota.ResponsiblePerson,
					RelatedBatchID: req.BatchID,
					Remark:         "自动生成的配额超发异常",
				}
				s.exceptionRepo.Create(event)
			}
		}
	}

	s.createAuditLog(models.ActionTypeCalculate, "quota_generation", req.BatchID, batch.BatchCode, "system", "", fmt.Sprintf("%+v", response))

	return response, nil
}

func (s *BusinessService) ValidateConsistency(batchID int64) (bool, []string, []string) {
	errors := []string{}
	warnings := []string{}

	batch, err := s.batchRepo.GetByID(batchID)
	if err != nil {
		errors = append(errors, "物资批次不存在")
		return false, errors, warnings
	}

	sortingLists, err := s.sortingRepo.GetAll()
	if err != nil {
		errors = append(errors, "无法获取分拣清单")
		return false, errors, warnings
	}

	hasSortingList := false
	for _, sl := range sortingLists {
		if sl.BatchID == batchID {
			hasSortingList = true
			break
		}
	}

	if !hasSortingList {
		warnings = append(warnings, "未找到关联的分拣清单")
	}

	packages, err := s.packageRepo.GetAll()
	if err != nil {
		errors = append(errors, "无法获取物资包")
		return false, errors, warnings
	}

	hasPackages := false
	for _, pkg := range packages {
		if pkg.BatchID == batchID {
			hasPackages = true
			break
		}
	}

	if !hasPackages {
		warnings = append(warnings, "未找到关联的物资包")
	}

	if batch.TotalQuantity <= 0 {
		errors = append(errors, "批次总数量为零或负数")
	}

	if batch.RemainingQuantity > batch.TotalQuantity {
		warnings = append(warnings, "剩余数量大于总数量")
	}

	return len(errors) == 0, errors, warnings
}

func (s *BusinessService) BatchImport(req *schemas.BatchImportRequest) (*schemas.BatchImportResponse, error) {
	response := &schemas.BatchImportResponse{
		TotalCount:   len(req.Items),
		SuccessCount: 0,
		FailCount:    0,
		Errors:       []schemas.BatchImportError{},
		Warnings:     []string{},
	}

	if req.DryRun {
		response.Warnings = append(response.Warnings, "预检模式，未实际导入数据")
		return response, nil
	}

	switch req.EntityType {
	case "material_batch":
		for i, item := range req.Items {
			batch := &models.MaterialBatch{
				BatchCode:         fmt.Sprintf("%v", item["batch_code"]),
				BatchName:         fmt.Sprintf("%v", item["batch_name"]),
				Status:            models.BatchStatusDraft,
				ResponsiblePerson: fmt.Sprintf("%v", item["responsible_person"]),
				BatchDate:         fmt.Sprintf("%v", item["batch_date"]),
			}

			if batch.BatchCode == "" || batch.BatchName == "" {
				response.Errors = append(response.Errors, schemas.BatchImportError{
					RowIndex: i + 1,
					Field:    "batch_code/batch_name",
					Message:  "缺少必填字段",
				})
				response.FailCount++
				continue
			}

			if err := s.batchRepo.Create(batch); err != nil {
				response.Errors = append(response.Errors, schemas.BatchImportError{
					RowIndex: i + 1,
					Field:    "database",
					Message:  err.Error(),
				})
				response.FailCount++
			} else {
				response.SuccessCount++
			}
		}
	default:
		response.Warnings = append(response.Warnings, fmt.Sprintf("不支持的实体类型: %s", req.EntityType))
	}

	return response, nil
}

func (s *BusinessService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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
