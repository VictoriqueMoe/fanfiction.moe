package dto

type (
	CreateReportRequest struct {
		TargetType string `json:"target_type"`
		TargetID   string `json:"target_id"`
		ContextID  string `json:"context_id,omitempty"`
		Reason     string `json:"reason"`
	}

	ResolveReportRequest struct {
		Comment string `json:"comment"`
	}

	ReportResponse struct {
		ID                 int64         `json:"id"`
		Reporter           UserResponse  `json:"reporter"`
		Subject            *UserResponse `json:"subject,omitempty"`
		TargetType         string        `json:"target_type"`
		TargetID           string        `json:"target_id"`
		ContextID          string        `json:"context_id,omitempty"`
		Excerpt            string        `json:"excerpt"`
		Reason             string        `json:"reason"`
		Status             string        `json:"status"`
		ResolvedBy         string        `json:"resolved_by,omitempty"`
		ResolvedByUsername string        `json:"resolved_by_username,omitempty"`
		ResolutionComment  string        `json:"resolution_comment,omitempty"`
		ResolvedAt         string        `json:"resolved_at,omitempty"`
		CreatedAt          string        `json:"created_at"`
	}

	ReportListResponse struct {
		Reports []ReportResponse `json:"reports"`
		Total   int              `json:"total"`
		Limit   int              `json:"limit"`
		Offset  int              `json:"offset"`
	}

	CreateReportResponse struct {
		Reported bool `json:"reported"`
	}
)
