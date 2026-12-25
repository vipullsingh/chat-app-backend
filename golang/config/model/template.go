package model

type Template struct {
	templateId          string
	templateName        string
	templateData        string
	htmlPreview         string
	templateImage       map[string]interface{}
	templateCategory    string
	templateType        string
	templateDescription string
	clientId            string
	subAccountId        string
	updatedBy           UpdatedBy
	createTime          string
	updateTime          string
}

func NewTemplate(templateId, templateName, templateData, htmlPreview string, templateImage map[string]interface{},
	templateCategory, templateType, templateDescription, clientId, subAccountId, updatedByType, updatedById string) Template {

	updatedByObj := NewUpdatedBy(updatedByType, updatedById)

	return Template{
		templateId:          templateId,
		templateName:        templateName,
		templateData:        templateData,
		htmlPreview:         htmlPreview,
		templateImage:       templateImage,
		templateCategory:    templateCategory,
		templateType:        templateType,
		templateDescription: templateDescription,
		clientId:            clientId,
		subAccountId:        subAccountId,
		updatedBy:           updatedByObj,
	}
}

func (t Template) TemplateImage() map[string]interface{} {
	return t.templateImage
}

func (t *Template) SetTemplateImage(templateImage map[string]interface{}) {
	t.templateImage = templateImage
}

func (t Template) TemplateId() string {
	return t.templateId
}

func (t Template) TemplateName() string {
	return t.templateName
}

func (t Template) TemplateData() string {
	return t.templateData
}

func (t Template) HtmlPreview() string {
	return t.htmlPreview
}

func (t Template) TemplateCategory() string {
	return t.templateCategory
}

func (t Template) TemplateType() string {
	return t.templateType
}

func (t Template) TemplateDescription() string {
	return t.templateDescription
}

func (t Template) ClientId() string {
	return t.clientId
}

func (t Template) CreateTime() string {
	return t.createTime
}

func (t Template) UpdateTime() string {
	return t.updateTime
}

func (t Template) SubAccountId() string {
	return t.subAccountId
}

func (t Template) UpdatedBy() UpdatedBy {
	return t.updatedBy
}

func (t *Template) SetTemplateId(templateId string) {
	t.templateId = templateId
}

func (t *Template) SetTemplateName(templateName string) {
	t.templateName = templateName
}

func (t *Template) SetTemplateData(templateData string) {
	t.templateData = templateData
}

func (t *Template) SetHtmlPreview(htmlPreview string) {
	t.htmlPreview = htmlPreview
}

func (t *Template) SetTemplateCategory(templateCategory string) {
	t.templateCategory = templateCategory
}

func (t *Template) SetTemplateType(templateType string) {
	t.templateType = templateType
}

func (t *Template) SetTemplateDescription(templateDescription string) {
	t.templateDescription = templateDescription
}

func (t *Template) SetClientId(clientId string) {
	t.clientId = clientId
}

func (t *Template) SetSubAccountId(subAccountId string) {
	t.subAccountId = subAccountId
}

func (t *Template) SetUpdatedBy(updatedBy UpdatedBy) {
	t.updatedBy = updatedBy
}
