package models

import "time"

type StatusTransition struct {
	ID           int64     `json:"id"`
	TransitionCode string   `json:"transition_code"`
	EntityType   string    `json:"entity_type"`
	EntityID     int64     `json:"entity_id"`
	FromStatus   string    `json:"from_status"`
	ToStatus     string    `json:"to_status"`
	Operator     string    `json:"operator"`
	OperateTime  string    `json:"operate_time"`
	Reason       string    `json:"reason"`
	Remark       string    `json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
}
