package cpg

// AuthInitRequest - структура запроса на инит запросе
type AuthInitRequest struct {
	BorrowerUuid        string `json:"borrowerUuid" json:"borrower_uuid" form:"borrower_uuid"`
	LoanApplicationUuid string `json:"loanApplicationUuid" json:"loan_application_uuid" form:"loan_application_uuid"`
	Provider            string `json:"provider" form:"provider"`
	Expires             string `json:"expires,omitempty" form:"expires"`
}
