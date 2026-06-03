package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type StatusTransitionRepository struct {
	db *sql.DB
}

func NewStatusTransitionRepository(db *sql.DB) *StatusTransitionRepository {
	return &StatusTransitionRepository{db: db}
}

func (r *StatusTransitionRepository) Create(transition *models.StatusTransition) error {
	transition.CreatedAt = time.Now()

	result, err := r.db.Exec(`
		INSERT INTO status_transitions (
			transition_code, entity_type, entity_id, from_status, to_status,
			operator, operate_time, reason, remark, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, transition.TransitionCode, transition.EntityType, transition.EntityID,
		transition.FromStatus, transition.ToStatus, transition.Operator,
		transition.OperateTime, transition.Reason, transition.Remark, transition.CreatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	transition.ID = id
	return nil
}

func (r *StatusTransitionRepository) GetByEntity(entityType string, entityID int64) ([]models.StatusTransition, error) {
	rows, err := r.db.Query(`
		SELECT id, transition_code, entity_type, entity_id, from_status, to_status,
			operator, operate_time, reason, remark, created_at
		FROM status_transitions
		WHERE entity_type = ? AND entity_id = ?
		ORDER BY created_at DESC
	`, entityType, entityID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transitions []models.StatusTransition
	for rows.Next() {
		t := models.StatusTransition{}
		err := rows.Scan(&t.ID, &t.TransitionCode, &t.EntityType, &t.EntityID,
			&t.FromStatus, &t.ToStatus, &t.Operator, &t.OperateTime,
			&t.Reason, &t.Remark, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		transitions = append(transitions, t)
	}
	return transitions, nil
}

type RuleConfigRepository struct {
	db *sql.DB
}

func NewRuleConfigRepository(db *sql.DB) *RuleConfigRepository {
	return &RuleConfigRepository{db: db}
}

func (r *RuleConfigRepository) Create(rule *models.RuleConfig) error {
	now := time.Now()
	rule.CreatedAt = now
	rule.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO rule_configs (
			rule_code, rule_name, status, rule_type, rule_value,
			threshold, description, is_enabled, responsible_person, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, rule.RuleCode, rule.RuleName, rule.Status, rule.RuleType, rule.RuleValue,
		rule.Threshold, rule.Description, rule.IsEnabled, rule.ResponsiblePerson,
		rule.Remark, rule.CreatedAt, rule.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	rule.ID = id
	return nil
}

func (r *RuleConfigRepository) GetByID(id int64) (*models.RuleConfig, error) {
	rule := &models.RuleConfig{}
	err := r.db.QueryRow(`
		SELECT id, rule_code, rule_name, status, rule_type, rule_value,
			threshold, description, is_enabled, responsible_person, remark, created_at, updated_at
		FROM rule_configs WHERE id = ?
	`, id).Scan(&rule.ID, &rule.RuleCode, &rule.RuleName, &rule.Status, &rule.RuleType,
		&rule.RuleValue, &rule.Threshold, &rule.Description, &rule.IsEnabled,
		&rule.ResponsiblePerson, &rule.Remark, &rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return rule, nil
}

func (r *RuleConfigRepository) GetByType(ruleType string) (*models.RuleConfig, error) {
	rule := &models.RuleConfig{}
	err := r.db.QueryRow(`
		SELECT id, rule_code, rule_name, status, rule_type, rule_value,
			threshold, description, is_enabled, responsible_person, remark, created_at, updated_at
		FROM rule_configs WHERE rule_type = ? AND is_enabled = 1
	`, ruleType).Scan(&rule.ID, &rule.RuleCode, &rule.RuleName, &rule.Status, &rule.RuleType,
		&rule.RuleValue, &rule.Threshold, &rule.Description, &rule.IsEnabled,
		&rule.ResponsiblePerson, &rule.Remark, &rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return rule, nil
}

func (r *RuleConfigRepository) List(ruleType string, isEnabled *bool, page, pageSize int) ([]models.RuleConfig, int64, error) {
	var rules []models.RuleConfig
	var total int64

	countQuery := "SELECT COUNT(*) FROM rule_configs WHERE 1=1"
	args := []interface{}{}

	if ruleType != "" {
		countQuery += " AND rule_type = ?"
		args = append(args, ruleType)
	}
	if isEnabled != nil {
		if *isEnabled {
			countQuery += " AND is_enabled = 1"
		} else {
			countQuery += " AND is_enabled = 0"
		}
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, rule_code, rule_name, status, rule_type, rule_value,
		threshold, description, is_enabled, responsible_person, remark, created_at, updated_at
		FROM rule_configs WHERE 1=1`

	if ruleType != "" {
		query += " AND rule_type = ?"
	}
	if isEnabled != nil {
		if *isEnabled {
			query += " AND is_enabled = 1"
		} else {
			query += " AND is_enabled = 0"
		}
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		rule := models.RuleConfig{}
		err := rows.Scan(&rule.ID, &rule.RuleCode, &rule.RuleName, &rule.Status, &rule.RuleType,
			&rule.RuleValue, &rule.Threshold, &rule.Description, &rule.IsEnabled,
			&rule.ResponsiblePerson, &rule.Remark, &rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		rules = append(rules, rule)
	}

	return rules, total, nil
}

func (r *RuleConfigRepository) Update(rule *models.RuleConfig) error {
	rule.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE rule_configs SET
			rule_name = ?, status = ?, rule_type = ?, rule_value = ?,
			threshold = ?, description = ?, is_enabled = ?, responsible_person = ?,
			remark = ?, updated_at = ?
		WHERE id = ?
	`, rule.RuleName, rule.Status, rule.RuleType, rule.RuleValue,
		rule.Threshold, rule.Description, rule.IsEnabled, rule.ResponsiblePerson,
		rule.Remark, rule.UpdatedAt, rule.ID)

	return err
}

func (r *RuleConfigRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM rule_configs WHERE id = ?", id)
	return err
}

func (r *RuleConfigRepository) GetAll() ([]models.RuleConfig, error) {
	rows, err := r.db.Query(`
		SELECT id, rule_code, rule_name, status, rule_type, rule_value,
			threshold, description, is_enabled, responsible_person, remark, created_at, updated_at
		FROM rule_configs ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []models.RuleConfig
	for rows.Next() {
		rule := models.RuleConfig{}
		err := rows.Scan(&rule.ID, &rule.RuleCode, &rule.RuleName, &rule.Status, &rule.RuleType,
			&rule.RuleValue, &rule.Threshold, &rule.Description, &rule.IsEnabled,
			&rule.ResponsiblePerson, &rule.Remark, &rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}
