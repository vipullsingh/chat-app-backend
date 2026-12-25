package model

type VerificationInfo struct {
	Status     string `json:"status"`
	VerifiedOn string `json:"verified_on"`
}

func NewVerificationInfo(status, verifiedOn string) *VerificationInfo {
	return &VerificationInfo{
		Status:     status,
		VerifiedOn: verifiedOn,
	}
}

func (vi *VerificationInfo) GetVerifiedOn() string {
	return vi.VerifiedOn
}

func (vi *VerificationInfo) GetStatus() string {
	return vi.Status
}

type Verification struct {
	Email *VerificationInfo `json:"email"`
	SMS   *VerificationInfo `json:"sms"`
}

func NewVerification(email, sms *VerificationInfo) *Verification {
	return &Verification{
		Email: email,
		SMS:   sms,
	}
}

func (v *Verification) GetEmail() *VerificationInfo {
	return v.Email
}

func (v *Verification) GetSMS() *VerificationInfo {
	return v.SMS
}
