package model

type Address struct {
	Line1   string
	Line2   string
	ZipCode string
	City    string
	State   string
	Country string
}

func NewAddress(line1, line2, zipCode, city, state, country string) *Address {
	return &Address{
		Line1:   line1,
		Line2:   line2,
		ZipCode: zipCode,
		City:    city,
		State:   state,
		Country: country,
	}
}

// Getter

func (a *Address) GetLine1() string {
	return a.Line1
}

func (a *Address) GetLine2() string {
	return a.Line2
}

func (a *Address) GetZipCode() string {
	return a.ZipCode
}

func (a *Address) GetCity() string {
	return a.City
}

func (a *Address) GetState() string {
	return a.State
}

func (a *Address) GetCountry() string {
	return a.Country
}
