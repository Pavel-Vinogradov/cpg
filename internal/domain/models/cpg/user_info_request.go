package cpg

type UserInfoRequest struct {
	BorrowerUuid        string `json:"borrowerUuid,omitempty" json:"borrower_uuid,omitempty" form:"borrower_uuid"`
	LoanApplicationUuid string `json:"loanApplicationUuid,omitempty" json:"loan_application_uuid,omitempty" form:"loan_application_uuid"`
	Provider            string `json:"provider" form:"provider"`
	AccessToken         string `json:"accessToken" json:"access_token" form:"access_token"`
	RefreshToken        string `json:"refreshToken" json:"refresh_token" form:"refresh_token"`
}
