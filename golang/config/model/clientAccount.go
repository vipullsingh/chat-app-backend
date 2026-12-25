package model

type ClientAccount struct {
	ID           string                 `json:"_id"`
	FName        string                 `json:"fname"`
	LName        string                 `json:"lname"`
	Email        string                 `json:"email"`
	Phone        string                 `json:"phone"`
	PassHash     string                 `json:"pass_hash"`
	IP           map[string]interface{} `json:"ip"`
	Device       map[string]interface{} `json:"device"`
	Source       string                 `json:"source"`
	CreateTime   string                 `json:"create_time"`
	UpdateTime   string                 `json:"update_time"`
	ProfileImage string                 `json:"pro_img"`
	Verification *Verification          `json:"verification"`
	CompanyInfo  *CompanyInfo           `json:"company_info"`
	Industry     string                 `json:"industry"`
	Status       string                 `json:"status"`
}

func NewClientAccount(ID, FName, LName, Email, Phone, PassHash, Source, CreateTime, UpdateTime, ProfileImage, Industry, Status string,
	IP, Device map[string]interface{}, Verification *Verification, CompanyInfo *CompanyInfo) *ClientAccount {

	return &ClientAccount{
		ID:           ID,
		FName:        FName,
		LName:        LName,
		Email:        Email,
		Phone:        Phone,
		PassHash:     PassHash,
		IP:           IP,
		Device:       Device,
		Source:       Source,
		CreateTime:   CreateTime,
		UpdateTime:   UpdateTime,
		ProfileImage: ProfileImage,
		Verification: Verification,
		CompanyInfo:  CompanyInfo,
		Industry:     Industry,
		Status:       Status,
	}
}

// Getter methods

func (c *ClientAccount) GetID() string {
	return c.ID
}

func (c *ClientAccount) GetFName() string {
	return c.FName
}

func (c *ClientAccount) GetLName() string {
	return c.LName
}

func (c *ClientAccount) GetEmail() string {
	return c.Email
}

func (c *ClientAccount) GetPhone() string {
	return c.Phone
}

func (c *ClientAccount) GetPassHash() string {
	return c.PassHash
}

func (c *ClientAccount) GetIP() map[string]interface{} {
	return c.IP
}

func (c *ClientAccount) GetDevice() map[string]interface{} {
	return c.Device
}

func (c *ClientAccount) GetSource() string {
	return c.Source
}

func (c *ClientAccount) GetCreateTime() string {
	return c.CreateTime
}

func (c *ClientAccount) GetUpdateTime() string {
	return c.UpdateTime
}

func (c *ClientAccount) GetProfileImage() string {
	return c.ProfileImage
}

func (c *ClientAccount) GetVerification() *Verification {
	return c.Verification
}

func (c *ClientAccount) GetCompanyInfo() *CompanyInfo {
	return c.CompanyInfo
}

func (c *ClientAccount) GetIndustry() string {
	return c.Industry
}

func (c *ClientAccount) GetStatus() string {
	return c.Status
}
