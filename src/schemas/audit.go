package schemas

type AuditLogListRequest struct {
	PaginationRequest
	ActionType string `query:"action_type"`
	EntityType string `query:"entity_type"`
	EntityID   int64  `query:"entity_id"`
	Operator   string `query:"operator"`
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
}

type ExceptionEventCreateRequest struct {
	EventCode         string  `json:"event_code" validate:"required"`
	EventName         string  `json:"event_name" validate:"required"`
	EventType         string  `json:"event_type" validate:"required"`
	Severity          string  `json:"severity" validate:"required,oneof=low medium high"`
	EntityType        string  `json:"entity_type"`
	EntityID          int64   `json:"entity_id"`
	TriggerField      string  `json:"trigger_field"`
	TriggerValue      string  `json:"trigger_value"`
	ThresholdValue    float64 `json:"threshold_value"`
	Handler           string  `json:"handler"`
	HandleDeadline    string  `json:"handle_deadline"`
	ResponsiblePerson string  `json:"responsible_person"`
	RelatedBatchID    int64   `json:"related_batch_id"`
	Remark            string  `json:"remark"`
}

type ExceptionEventListRequest struct {
	PaginationRequest
	Status     string `query:"status"`
	EventType  string `query:"event_type"`
	Severity   string `query:"severity"`
	BatchID    int64  `query:"batch_id"`
}

type ExceptionEventHandleRequest struct {
	HandleResult string `json:"handle_result" validate:"required"`
	Handler      string `json:"handler" validate:"required"`
}
