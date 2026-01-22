package cpg

// AuthTokenRefreshRequest структура запроса на получение токена
type AuthTokenRefreshRequest struct {
	BorrowerUuid        string `json:"borrowerUuid,omitempty" json:"borrower_uuid,omitempty" form:"borrower_uuid"`
	LoanApplicationUuid string `json:"loanApplicationUuid,omitempty" json:"loan_application_uuid,omitempty" form:"loan_application_uuid"`
	Provider            string `json:"provider" form:"provider"`
	RefreshToken        string `json:"refreshToken" json:"refresh_token" form:"refresh_token"`
}
