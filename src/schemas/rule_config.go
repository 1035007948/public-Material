package schemas

type RuleConfigCreateRequest struct {
	RuleCode          string  `json:"rule_code" validate:"required"`
	RuleName          string  `json:"rule_name" validate:"required"`
	RuleType          string  `json:"rule_type" validate:"required"`
	RuleValue         string  `json:"rule_value" validate:"required"`
	Threshold         float64 `json:"threshold"`
	Description       string  `json:"description"`
	IsEnabled         bool    `json:"is_enabled"`
	ResponsiblePerson string  `json:"responsible_person"`
	Remark            string  `json:"remark"`
}

type RuleConfigUpdateRequest struct {
	RuleName          string  `json:"rule_name"`
	RuleValue         string  `json:"rule_value"`
	Threshold         float64 `json:"threshold"`
	Description       string  `json:"description"`
	IsEnabled         bool    `json:"is_enabled"`
	ResponsiblePerson string  `json:"responsible_person"`
	Remark            string  `json:"remark"`
}

type RuleConfigListRequest struct {
	PaginationRequest
	RuleType string `query:"rule_type"`
	IsEnabled *bool `query:"is_enabled"`
}
