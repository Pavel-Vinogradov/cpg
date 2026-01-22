package cpg

// AuthTokenRequest структура запроса на получение токена
type AuthTokenRequest struct {
	BorrowerUuid        string `json:"borrowerUuid,omitempty" json:"borrower_uuid,omitempty" form:"borrower_uuid"`
	LoanApplicationUuid string `json:"loanApplicationUuid,omitempty" json:"loan_application_uuid,omitempty" form:"loan_application_uuid"`
	Provider            string `json:"provider" form:"provider"`
	Code                string `json:"code" form:"code"`
}
