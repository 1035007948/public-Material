package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type MaterialPackageRepository struct {
	db *sql.DB
}

func NewMaterialPackageRepository(db *sql.DB) *MaterialPackageRepository {
	return &MaterialPackageRepository{db: db}
}

func (r *MaterialPackageRepository) Create(pkg *models.MaterialPackage) error {
	now := time.Now()
	pkg.CreatedAt = now
	pkg.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO material_packages (
			package_code, package_name, status, responsible_person, pack_date,
			batch_id, sorting_list_id, community_id, quantity, package_type,
			weight, is_mixed_batch, related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, pkg.PackageCode, pkg.PackageName, pkg.Status, pkg.ResponsiblePerson,
		pkg.PackDate, pkg.BatchID, pkg.SortingListID, pkg.CommunityID,
		pkg.Quantity, pkg.PackageType, pkg.Weight, pkg.IsMixedBatch,
		pkg.RelatedBatchID, pkg.Remark, pkg.CreatedAt, pkg.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	pkg.ID = id
	return nil
}

func (r *MaterialPackageRepository) GetByID(id int64) (*models.MaterialPackage, error) {
	pkg := &models.MaterialPackage{}
	err := r.db.QueryRow(`
		SELECT id, package_code, package_name, status, responsible_person, pack_date,
			batch_id, sorting_list_id, community_id, quantity, package_type,
			weight, is_mixed_batch, related_batch_id, remark, created_at, updated_at
		FROM material_packages WHERE id = ?
	`, id).Scan(&pkg.ID, &pkg.PackageCode, &pkg.PackageName, &pkg.Status,
		&pkg.ResponsiblePerson, &pkg.PackDate, &pkg.BatchID, &pkg.SortingListID,
		&pkg.CommunityID, &pkg.Quantity, &pkg.PackageType, &pkg.Weight,
		&pkg.IsMixedBatch, &pkg.RelatedBatchID, &pkg.Remark, &pkg.CreatedAt, &pkg.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return pkg, nil
}

func (r *MaterialPackageRepository) List(status string, batchID, sortingListID, communityID int64, page, pageSize int) ([]models.MaterialPackage, int64, error) {
	var packages []models.MaterialPackage
	var total int64

	countQuery := "SELECT COUNT(*) FROM material_packages WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if batchID > 0 {
		countQuery += " AND batch_id = ?"
		args = append(args, batchID)
	}
	if sortingListID > 0 {
		countQuery += " AND sorting_list_id = ?"
		args = append(args, sortingListID)
	}
	if communityID > 0 {
		countQuery += " AND community_id = ?"
		args = append(args, communityID)
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, package_code, package_name, status, responsible_person, pack_date,
		batch_id, sorting_list_id, community_id, quantity, package_type,
		weight, is_mixed_batch, related_batch_id, remark, created_at, updated_at
		FROM material_packages WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if batchID > 0 {
		query += " AND batch_id = ?"
	}
	if sortingListID > 0 {
		query += " AND sorting_list_id = ?"
	}
	if communityID > 0 {
		query += " AND community_id = ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		pkg := models.MaterialPackage{}
		err := rows.Scan(&pkg.ID, &pkg.PackageCode, &pkg.PackageName, &pkg.Status,
			&pkg.ResponsiblePerson, &pkg.PackDate, &pkg.BatchID, &pkg.SortingListID,
			&pkg.CommunityID, &pkg.Quantity, &pkg.PackageType, &pkg.Weight,
			&pkg.IsMixedBatch, &pkg.RelatedBatchID, &pkg.Remark, &pkg.CreatedAt, &pkg.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		packages = append(packages, pkg)
	}

	return packages, total, nil
}

func (r *MaterialPackageRepository) Update(pkg *models.MaterialPackage) error {
	pkg.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE material_packages SET
			package_name = ?, status = ?, responsible_person = ?, pack_date = ?,
			batch_id = ?, sorting_list_id = ?, community_id = ?, quantity = ?,
			package_type = ?, weight = ?, is_mixed_batch = ?, related_batch_id = ?,
			remark = ?, updated_at = ?
		WHERE id = ?
	`, pkg.PackageName, pkg.Status, pkg.ResponsiblePerson, pkg.PackDate,
		pkg.BatchID, pkg.SortingListID, pkg.CommunityID, pkg.Quantity,
		pkg.PackageType, pkg.Weight, pkg.IsMixedBatch, pkg.RelatedBatchID,
		pkg.Remark, pkg.UpdatedAt, pkg.ID)

	return err
}

func (r *MaterialPackageRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE material_packages SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *MaterialPackageRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM material_packages WHERE id = ?", id)
	return err
}

func (r *MaterialPackageRepository) GetAll() ([]models.MaterialPackage, error) {
	rows, err := r.db.Query(`
		SELECT id, package_code, package_name, status, responsible_person, pack_date,
			batch_id, sorting_list_id, community_id, quantity, package_type,
			weight, is_mixed_batch, related_batch_id, remark, created_at, updated_at
		FROM material_packages ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var packages []models.MaterialPackage
	for rows.Next() {
		pkg := models.MaterialPackage{}
		err := rows.Scan(&pkg.ID, &pkg.PackageCode, &pkg.PackageName, &pkg.Status,
			&pkg.ResponsiblePerson, &pkg.PackDate, &pkg.BatchID, &pkg.SortingListID,
			&pkg.CommunityID, &pkg.Quantity, &pkg.PackageType, &pkg.Weight,
			&pkg.IsMixedBatch, &pkg.RelatedBatchID, &pkg.Remark, &pkg.CreatedAt, &pkg.UpdatedAt)
		if err != nil {
			return nil, err
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

func (r *MaterialPackageRepository) CountByBatch(batchID int64) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM material_packages WHERE batch_id = ?", batchID).Scan(&count)
	return count, err
}

func (r *MaterialPackageRepository) SumQuantityByBatch(batchID int64) (int, error) {
	var sum int
	err := r.db.QueryRow("SELECT COALESCE(SUM(quantity), 0) FROM material_packages WHERE batch_id = ?", batchID).Scan(&sum)
	return sum, err
}
