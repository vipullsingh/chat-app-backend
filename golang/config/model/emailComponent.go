package model

type EmailComponent struct {
	componentId       string
	componentName     string
	componentData     string
	componentCategory string
	componentImage    map[string]interface{}
	clientId          string
	subAccountId      string
	createTime        string
	updateTime        string
}

func NewEmailComponent(componentId, componentName, componentData, componentCategory string,
	componentImage map[string]interface{}, clientId, subAccountId string) EmailComponent {

	return EmailComponent{
		componentId:       componentId,
		componentName:     componentName,
		componentData:     componentData,
		componentCategory: componentCategory,
		componentImage:    componentImage,
		clientId:          clientId,
		subAccountId:      subAccountId,
	}
}

func (ec EmailComponent) ComponentId() string {
	return ec.componentId
}

func (ec EmailComponent) ComponentName() string {
	return ec.componentName
}

func (ec EmailComponent) ComponentData() string {
	return ec.componentData
}

func (ec EmailComponent) ComponentCategory() string {
	return ec.componentCategory
}

func (ec EmailComponent) ComponentImage() map[string]interface{} {
	return ec.componentImage
}

func (ec EmailComponent) ClientId() string {
	return ec.clientId
}

func (ec EmailComponent) SubAccountId() string {
	return ec.subAccountId
}

func (ec EmailComponent) CreateTime() string {
	return ec.createTime
}

func (ec EmailComponent) UpdateTime() string {
	return ec.updateTime
}

func (ec *EmailComponent) SetComponentId(componentId string) {
	ec.componentId = componentId
}

func (ec *EmailComponent) SetComponanatName(componanatName string) {
	ec.componentName = componanatName
}

func (ec *EmailComponent) SetComponentData(componentData string) {
	ec.componentData = componentData
}

func (ec *EmailComponent) SetComponentCategory(componentCategory string) {
	ec.componentCategory = componentCategory
}

func (ec *EmailComponent) SetComponentImage(componentImage map[string]interface{}) {
	ec.componentImage = componentImage
}

func (ec *EmailComponent) SetClientId(clientId string) {
	ec.clientId = clientId
}

func (ec *EmailComponent) SetSubAccountId(subAccountId string) {
	ec.subAccountId = subAccountId
}
