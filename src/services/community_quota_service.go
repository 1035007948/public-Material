package services

import (
	"charity-material-service/src/models"
	"charity-material-service/src/repositories"
	"charity-material-service/src/schemas"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type CommunityQuotaService struct {
	quotaRepo      *repositories.CommunityQuotaRepository
	batchRepo      *repositories.MaterialBatchRepository
	ruleRepo       *repositories.RuleConfigRepository
	exceptionRepo  *repositories.ExceptionEventRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewCommunityQuotaService(db *sql.DB) *CommunityQuotaService {
	return &CommunityQuotaService{
		quotaRepo:      repositories.NewCommunityQuotaRepository(db),
		batchRepo:      repositories.NewMaterialBatchRepository(db),
		ruleRepo:       repositories.NewRuleConfigRepository(db),
		exceptionRepo:  repositories.NewExceptionEventRepository(db),
		auditRepo:      repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
	}
}

func (s *CommunityQuotaService) Create(req *schemas.CommunityQuotaCreateRequest, operator string) (*models.CommunityQuota, error) {
	batch, err := s.batchRepo.GetByID(req.BatchID)
	if err != nil {
		return nil, errors.New("batch not found")
	}

	quota := &models.CommunityQuota{
		QuotaCode:          req.QuotaCode,
		QuotaName:          req.QuotaName,
		Status:             models.QuotaStatusDraft,
		ResponsiblePerson:  req.ResponsiblePerson,
		CommunityName:      req.CommunityName,
		CommunityLevel:     req.CommunityLevel,
		BatchID:            req.BatchID,
		AllocatedQuantity:  req.AllocatedQuantity,
		ReceivedQuantity:   req.ReceivedQuantity,
		DemandLevel:        req.DemandLevel,
		HistoricalDifference: req.HistoricalDifference,
		RelatedBatchID:     req.RelatedBatchID,
		Remark:             req.Remark,
	}

	if err := s.quotaRepo.Create(quota); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "community_quota", quota.ID, quota.QuotaCode, operator, "", fmt.Sprintf("%+v", quota), batch.BatchCode)

	return quota, nil
}

func (s *CommunityQuotaService) GetByID(id int64) (*models.CommunityQuota, error) {
	return s.quotaRepo.GetByID(id)
}

func (s *CommunityQuotaService) List(req *schemas.CommunityQuotaListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	quotas, total, err := s.quotaRepo.List(req.Status, req.CommunityLevel, req.BatchID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    quotas,
	}, nil
}

func (s *CommunityQuotaService) CalculateSuggestion(req *schemas.QuotaSuggestionRequest) (*schemas.QuotaSuggestionResponse, error) {
	response := &schemas.QuotaSuggestionResponse{
		Reasons:     []string{},
		Adjustments: []string{},
	}

	baseQuantity := req.AvailableStock / 10

	switch req.DemandLevel {
	case 5:
		baseQuantity = int(float64(baseQuantity) * 1.5)
		response.Reasons = append(response.Reasons, "需求等级为最高级(5)，配额增加50%")
	case 4:
		baseQuantity = int(float64(baseQuantity) * 1.3)
		response.Reasons = append(response.Reasons, "需求等级为高级(4)，配额增加30%")
	case 3:
		response.Reasons = append(response.Reasons, "需求等级为中级(3)，配额按标准计算")
	case 2:
		baseQuantity = int(float64(baseQuantity) * 0.8)
		response.Reasons = append(response.Reasons, "需求等级为低级(2)，配额减少20%")
	case 1:
		baseQuantity = int(float64(baseQuantity) * 0.6)
		response.Reasons = append(response.Reasons, "需求等级为最低级(1)，配额减少40%")
	}

	if req.HistoricalDifference < 0 {
		adjustment := int(-req.HistoricalDifference * 0.5)
		baseQuantity += adjustment
		response.Adjustments = append(response.Adjustments, fmt.Sprintf("历史签收差异为负(%.2f)，增加配额%d", req.HistoricalDifference, adjustment))
	} else if req.HistoricalDifference > 0 {
		adjustment := int(req.HistoricalDifference * 0.3)
		baseQuantity -= adjustment
		response.Adjustments = append(response.Adjustments, fmt.Sprintf("历史签收差异为正(%.2f)，减少配额%d", req.HistoricalDifference, adjustment))
	}

	if req.ExpiryDays > 0 && req.ExpiryDays < 30 {
		adjustment := int(float64(baseQuantity) * 0.2)
		baseQuantity += adjustment
		response.Adjustments = append(response.Adjustments, fmt.Sprintf("物资有效期仅剩%d天，优先分配增加20%%", req.ExpiryDays))
	}

	if baseQuantity > req.AvailableStock {
		response.IsOverIssue = true
		response.OverIssueAmount = baseQuantity - req.AvailableStock
		response.Reasons = append(response.Reasons, fmt.Sprintf("配额超过可用库存，超发数量: %d", response.OverIssueAmount))
	}

	response.SuggestedQuantity = baseQuantity

	return response, nil
}

func (s *CommunityQuotaService) CheckOverIssue(req *schemas.QuotaOverIssueCheckRequest) (*schemas.QuotaOverIssueCheckResponse, error) {
	response := &schemas.QuotaOverIssueCheckResponse{}

	quota, err := s.quotaRepo.GetByID(req.QuotaID)
	if err != nil {
		return nil, err
	}

	response.CurrentAllocated = quota.AllocatedQuantity
	response.RequestedQuantity = req.RequestedQuantity

	rule, err := s.ruleRepo.GetByType(models.RuleTypeQuotaOverIssue)
	if err != nil {
		response.Threshold = 1.2
	} else {
		response.Threshold = rule.Threshold
	}

	maxAllowed := int(float64(quota.AllocatedQuantity) * response.Threshold)
	response.OverIssueAmount = req.RequestedQuantity - maxAllowed

	if req.RequestedQuantity > maxAllowed {
		response.IsOverIssue = true
		response.ShouldQueue = true
	}

	return response, nil
}

func (s *CommunityQuotaService) TransitionStatus(id int64, req *schemas.StatusTransitionRequest) (*models.CommunityQuota, error) {
	quota, err := s.quotaRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !s.isValidTransition(quota.Status, req.ToStatus) {
		return nil, errors.New("invalid status transition")
	}

	if req.ToStatus == models.QuotaStatusRejected && req.Reason == "" {
		return nil, errors.New("rejection reason is required")
	}

	oldStatus := quota.Status
	quota.Status = req.ToStatus

	if err := s.quotaRepo.Update(quota); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-QUOTA-%d-%d", id, time.Now().Unix()),
		EntityType:     "community_quota",
		EntityID:       id,
		FromStatus:     oldStatus,
		ToStatus:       req.ToStatus,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.Reason,
	}
	s.transitionRepo.Create(transition)

	s.createAuditLog(models.ActionTypeStatus, "community_quota", quota.ID, quota.QuotaCode, req.Operator, oldStatus, req.ToStatus)

	return quota, nil
}

func (s *CommunityQuotaService) isValidTransition(from, to string) bool {
	validTransitions := map[string][]string{
		models.QuotaStatusDraft:     {models.QuotaStatusPending, models.QuotaStatusAllocated, models.QuotaStatusArchived},
		models.QuotaStatusPending:   {models.QuotaStatusAllocated, models.QuotaStatusRejected, models.QuotaStatusDraft},
		models.QuotaStatusAllocated: {models.QuotaStatusCompleted, models.QuotaStatusArchived},
		models.QuotaStatusCompleted: {models.QuotaStatusArchived},
		models.QuotaStatusRejected:  {models.QuotaStatusDraft},
	}

	allowed, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == to {
			return true
		}
	}
	return false
}

func (s *CommunityQuotaService) Delete(id int64, operator string) error {
	quota, err := s.quotaRepo.GetByID(id)
	if err != nil {
		return err
	}

	if quota.Status != models.QuotaStatusDraft && quota.Status != models.QuotaStatusArchived {
		return errors.New("can only delete draft or archived quotas")
	}

	s.createAuditLog(models.ActionTypeDelete, "community_quota", quota.ID, quota.QuotaCode, operator, fmt.Sprintf("%+v", quota), "")

	return s.quotaRepo.Delete(id)
}

func (s *CommunityQuotaService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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

func (s *CommunityQuotaService) GetAll() ([]models.CommunityQuota, error) {
	return s.quotaRepo.GetAll()
}
