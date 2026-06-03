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

type MaterialPackageService struct {
	repo           *repositories.MaterialPackageRepository
	batchRepo      *repositories.MaterialBatchRepository
	sortingRepo    *repositories.SortingListRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
	snapshotRepo   *repositories.StatisticsSnapshotRepository
}

func NewMaterialPackageService(db *sql.DB) *MaterialPackageService {
	return &MaterialPackageService{
		repo:           repositories.NewMaterialPackageRepository(db),
		batchRepo:      repositories.NewMaterialBatchRepository(db),
		sortingRepo:    repositories.NewSortingListRepository(db),
		auditRepo:      repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
		snapshotRepo:   repositories.NewStatisticsSnapshotRepository(db),
	}
}

func (s *MaterialPackageService) Create(req *schemas.MaterialPackageCreateRequest, operator string) (*models.MaterialPackage, error) {
	batch, err := s.batchRepo.GetByID(req.BatchID)
	if err != nil {
		return nil, errors.New("batch not found")
	}

	pkg := &models.MaterialPackage{
		PackageCode:      req.PackageCode,
		PackageName:      req.PackageName,
		Status:           models.PackageStatusDraft,
		ResponsiblePerson: req.ResponsiblePerson,
		PackDate:         req.PackDate,
		BatchID:          req.BatchID,
		SortingListID:    req.SortingListID,
		CommunityID:      req.CommunityID,
		Quantity:         req.Quantity,
		PackageType:      req.PackageType,
		Weight:           req.Weight,
		IsMixedBatch:     req.IsMixedBatch,
		RelatedBatchID:   req.RelatedBatchID,
		Remark:           req.Remark,
	}

	if err := s.repo.Create(pkg); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "material_package", pkg.ID, pkg.PackageCode, operator, "", fmt.Sprintf("%+v", pkg), batch.BatchCode)

	return pkg, nil
}

func (s *MaterialPackageService) GetByID(id int64) (*models.MaterialPackage, error) {
	return s.repo.GetByID(id)
}

func (s *MaterialPackageService) List(req *schemas.MaterialPackageListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	packages, total, err := s.repo.List(req.Status, req.BatchID, req.SortingListID, req.CommunityID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    packages,
	}, nil
}

func (s *MaterialPackageService) CalculatePackages(req *schemas.PackageCalculationRequest) (*schemas.PackageCalculationResponse, error) {
	response := &schemas.PackageCalculationResponse{}

	packages, _, err := s.repo.List("", req.BatchID, req.SortingListID, req.CommunityID, 1, 10000)
	if err != nil {
		return nil, err
	}

	response.TotalPackages = len(packages)
	for _, pkg := range packages {
		response.TotalQuantity += pkg.Quantity
		response.TotalWeight += pkg.Weight
		if pkg.IsMixedBatch {
			response.MixedBatchCount++
		}
	}

	if response.TotalPackages > 0 {
		response.AvgPackageSize = float64(response.TotalQuantity) / float64(response.TotalPackages)
	}

	return response, nil
}

func (s *MaterialPackageService) ArchivePackage(req *schemas.ArchivePackageRequest) (*schemas.ArchivePackageResponse, error) {
	pkg, err := s.repo.GetByID(req.PackageID)
	if err != nil {
		return nil, err
	}

	if pkg.Status == models.PackageStatusArchived {
		return nil, errors.New("package already archived")
	}

	snapshot := &models.StatisticsSnapshot{
		SnapshotCode: fmt.Sprintf("SNAP-PKG-%d-%d", req.PackageID, time.Now().Unix()),
		SnapshotType: models.SnapshotTypeBatch,
		SnapshotDate: time.Now().Format("2006-01-02"),
		BatchID:      pkg.BatchID,
		CommunityID:  pkg.CommunityID,
		MetricName:   "package_archive",
		MetricValue:  float64(pkg.Quantity),
		Dimension:    pkg.PackageCode,
		SourceCount:  1,
		SourceIDs:    fmt.Sprintf("%d", pkg.ID),
		Remark:       req.SnapshotReason,
	}
	s.snapshotRepo.Create(snapshot)

	oldStatus := pkg.Status
	pkg.Status = models.PackageStatusArchived
	if err := s.repo.Update(pkg); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-PKG-%d-%d", req.PackageID, time.Now().Unix()),
		EntityType:     "material_package",
		EntityID:       req.PackageID,
		FromStatus:     oldStatus,
		ToStatus:       models.PackageStatusArchived,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.SnapshotReason,
	}
	s.transitionRepo.Create(transition)

	return &schemas.ArchivePackageResponse{
		PackageCode:  pkg.PackageCode,
		SnapshotCode: snapshot.SnapshotCode,
		ArchivedAt:   time.Now().Format("2006-01-02 15:04:05"),
		OriginalData: fmt.Sprintf("%+v", pkg),
	}, nil
}

func (s *MaterialPackageService) TransitionStatus(id int64, req *schemas.StatusTransitionRequest) (*models.MaterialPackage, error) {
	pkg, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !s.isValidTransition(pkg.Status, req.ToStatus) {
		return nil, errors.New("invalid status transition")
	}

	oldStatus := pkg.Status
	pkg.Status = req.ToStatus

	if err := s.repo.Update(pkg); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-PKG-%d-%d", id, time.Now().Unix()),
		EntityType:     "material_package",
		EntityID:       id,
		FromStatus:     oldStatus,
		ToStatus:       req.ToStatus,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.Reason,
	}
	s.transitionRepo.Create(transition)

	s.createAuditLog(models.ActionTypeStatus, "material_package", pkg.ID, pkg.PackageCode, req.Operator, oldStatus, req.ToStatus)

	return pkg, nil
}

func (s *MaterialPackageService) isValidTransition(from, to string) bool {
	validTransitions := map[string][]string{
		models.PackageStatusDraft:    {models.PackageStatusPending, models.PackageStatusPacked, models.PackageStatusArchived},
		models.PackageStatusPending:  {models.PackageStatusPacked, models.PackageStatusRejected, models.PackageStatusDraft},
		models.PackageStatusPacked:   {models.PackageStatusShipped, models.PackageStatusArchived},
		models.PackageStatusShipped:  {models.PackageStatusReceived, models.PackageStatusArchived},
		models.PackageStatusReceived: {models.PackageStatusArchived},
		models.PackageStatusRejected: {models.PackageStatusDraft},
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

func (s *MaterialPackageService) Delete(id int64, operator string) error {
	pkg, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if pkg.Status != models.PackageStatusDraft && pkg.Status != models.PackageStatusArchived {
		return errors.New("can only delete draft or archived packages")
	}

	s.createAuditLog(models.ActionTypeDelete, "material_package", pkg.ID, pkg.PackageCode, operator, fmt.Sprintf("%+v", pkg), "")

	return s.repo.Delete(id)
}

func (s *MaterialPackageService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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

func (s *MaterialPackageService) GetAll() ([]models.MaterialPackage, error) {
	return s.repo.GetAll()
}
