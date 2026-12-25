package model

type EmailStyle struct {
	styleId      string
	styleName    string
	styleData    string
	clientId     string
	subAccountId string
	updatedBy    UpdatedBy
}

func NewEmailStyle(styleId, styleName, styleData, clientId, subAccountId string, updatedBy UpdatedBy) EmailStyle {
	return EmailStyle{
		styleId:      styleId,
		styleName:    styleName,
		styleData:    styleData,
		clientId:     clientId,
		subAccountId: subAccountId,
		updatedBy:    updatedBy,
	}
}

// Getter and Setter for styleId
func (e *EmailStyle) StyleId() string {
	return e.styleId
}

func (e *EmailStyle) SetStyleId(styleId string) {
	e.styleId = styleId
}

// Getter and Setter for styleName
func (e *EmailStyle) StyleName() string {
	return e.styleName
}

func (e *EmailStyle) SetStyleName(styleName string) {
	e.styleName = styleName
}

// Getter and Setter for styleData
func (e *EmailStyle) StyleData() string {
	return e.styleData
}

func (e *EmailStyle) SetStyleData(styleData string) {
	e.styleData = styleData
}

// Getter and Setter for clientId
func (e *EmailStyle) ClientId() string {
	return e.clientId
}

func (e *EmailStyle) SetClientId(clientId string) {
	e.clientId = clientId
}

// Getter and Setter for subAccountId
func (e *EmailStyle) SubAccountId() string {
	return e.subAccountId
}

func (e *EmailStyle) SetSubAccountId(subAccountId string) {
	e.subAccountId = subAccountId
}

// Getter and Setter for updatedBy
func (e *EmailStyle) UpdatedBy() UpdatedBy {
	return e.updatedBy
}

func (e *EmailStyle) SetUpdatedBy(updatedBy UpdatedBy) {
	e.updatedBy = updatedBy
}
