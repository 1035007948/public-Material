package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type SortingListRepository struct {
	db *sql.DB
}

func NewSortingListRepository(db *sql.DB) *SortingListRepository {
	return &SortingListRepository{db: db}
}

func (r *SortingListRepository) Create(list *models.SortingList) error {
	now := time.Now()
	list.CreatedAt = now
	list.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO sorting_lists (
			list_code, list_name, status, responsible_person, sorting_date,
			batch_id, total_packages, sorted_packages, accuracy_rate,
			related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, list.ListCode, list.ListName, list.Status, list.ResponsiblePerson,
		list.SortingDate, list.BatchID, list.TotalPackages, list.SortedPackages,
		list.AccuracyRate, list.RelatedBatchID, list.Remark, list.CreatedAt, list.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	list.ID = id
	return nil
}

func (r *SortingListRepository) GetByID(id int64) (*models.SortingList, error) {
	list := &models.SortingList{}
	err := r.db.QueryRow(`
		SELECT id, list_code, list_name, status, responsible_person, sorting_date,
			batch_id, total_packages, sorted_packages, accuracy_rate,
			related_batch_id, remark, created_at, updated_at
		FROM sorting_lists WHERE id = ?
	`, id).Scan(&list.ID, &list.ListCode, &list.ListName, &list.Status,
		&list.ResponsiblePerson, &list.SortingDate, &list.BatchID,
		&list.TotalPackages, &list.SortedPackages, &list.AccuracyRate,
		&list.RelatedBatchID, &list.Remark, &list.CreatedAt, &list.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SortingListRepository) List(status string, batchID int64, page, pageSize int) ([]models.SortingList, int64, error) {
	var lists []models.SortingList
	var total int64

	countQuery := "SELECT COUNT(*) FROM sorting_lists WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if batchID > 0 {
		countQuery += " AND batch_id = ?"
		args = append(args, batchID)
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, list_code, list_name, status, responsible_person, sorting_date,
		batch_id, total_packages, sorted_packages, accuracy_rate,
		related_batch_id, remark, created_at, updated_at
		FROM sorting_lists WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if batchID > 0 {
		query += " AND batch_id = ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		list := models.SortingList{}
		err := rows.Scan(&list.ID, &list.ListCode, &list.ListName, &list.Status,
			&list.ResponsiblePerson, &list.SortingDate, &list.BatchID,
			&list.TotalPackages, &list.SortedPackages, &list.AccuracyRate,
			&list.RelatedBatchID, &list.Remark, &list.CreatedAt, &list.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		lists = append(lists, list)
	}

	return lists, total, nil
}

func (r *SortingListRepository) Update(list *models.SortingList) error {
	list.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE sorting_lists SET
			list_name = ?, status = ?, responsible_person = ?, sorting_date = ?,
			batch_id = ?, total_packages = ?, sorted_packages = ?, accuracy_rate = ?,
			related_batch_id = ?, remark = ?, updated_at = ?
		WHERE id = ?
	`, list.ListName, list.Status, list.ResponsiblePerson, list.SortingDate,
		list.BatchID, list.TotalPackages, list.SortedPackages, list.AccuracyRate,
		list.RelatedBatchID, list.Remark, list.UpdatedAt, list.ID)

	return err
}

func (r *SortingListRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE sorting_lists SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *SortingListRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM sorting_lists WHERE id = ?", id)
	return err
}

func (r *SortingListRepository) GetAll() ([]models.SortingList, error) {
	rows, err := r.db.Query(`
		SELECT id, list_code, list_name, status, responsible_person, sorting_date,
			batch_id, total_packages, sorted_packages, accuracy_rate,
			related_batch_id, remark, created_at, updated_at
		FROM sorting_lists ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lists []models.SortingList
	for rows.Next() {
		list := models.SortingList{}
		err := rows.Scan(&list.ID, &list.ListCode, &list.ListName, &list.Status,
			&list.ResponsiblePerson, &list.SortingDate, &list.BatchID,
			&list.TotalPackages, &list.SortedPackages, &list.AccuracyRate,
			&list.RelatedBatchID, &list.Remark, &list.CreatedAt, &list.UpdatedAt)
		if err != nil {
			return nil, err
		}
		lists = append(lists, list)
	}
	return lists, nil
}
