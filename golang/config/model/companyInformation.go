package model

type CompanyInfo struct {
	Name    string   `json:"name"`
	Website string   `json:"website"`
	Address *Address `json:"address"`
}

func NewCompanyInfo(name, website string, address *Address) *CompanyInfo {
	return &CompanyInfo{
		Name:    name,
		Website: website,
		Address: address,
	}
}

// Getters for CompanyInfo
func (c *CompanyInfo) GetName() string {
	return c.Name
}

func (c *CompanyInfo) GetWebsite() string {
	return c.Website
}

func (c *CompanyInfo) GetAddress() *Address {
	return c.Address
}
