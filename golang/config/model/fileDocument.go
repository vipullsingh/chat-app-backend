package model

// Model for files and folders in File Manager

type FileDocument struct {
	id               string
	parentId         string
	documentName     string
	documentCategory string
	documentData     interface{}
	fileType         string //  ONLY FOR FILE : text file, image file, etc
	tags             []string
	createTime       string
	updateTime       string
	clientId         string
	subAccountId     string
	size             int64
}

func NewFileDocument(id, parentId, documentName, documentCategory, fileType, clientId, subAccountId string,
	documentData interface{}, tags []string, fileSize int64) FileDocument {

	return FileDocument{
		id:               id,
		parentId:         parentId,
		documentName:     documentName,
		documentCategory: documentCategory,
		documentData:     documentData,
		fileType:         fileType,
		clientId:         clientId,
		subAccountId:     subAccountId,
		tags:             tags,
		size:             fileSize,
	}
}

func (fd FileDocument) Size() int64 {
	return fd.size
}

func (fd *FileDocument) SetSize(size int64) {
	fd.size = size
}

func (fd FileDocument) Id() string {
	return fd.id
}

func (fd FileDocument) ParentId() string {
	return fd.parentId
}

func (fd FileDocument) DocumentName() string {
	return fd.documentName
}

func (fd FileDocument) DocumentCategory() string {
	return fd.documentCategory
}

func (fd FileDocument) DocumentData() interface{} {
	return fd.documentData
}

func (fd FileDocument) FileType() string {
	return fd.fileType
}

func (fd FileDocument) CreateTime() string {
	return fd.createTime
}

func (fd FileDocument) UpdateTime() string {
	return fd.updateTime
}

func (fd FileDocument) ClientId() string {
	return fd.clientId
}

func (fd FileDocument) SubAccountId() string {
	return fd.subAccountId
}

func (fd FileDocument) Tags() []string {
	return fd.tags
}

func (fd *FileDocument) SetId(id string) {
	fd.id = id
}

func (fd *FileDocument) SetParentId(parentId string) {
	fd.parentId = parentId
}

func (fd *FileDocument) SetDocumentName(documentName string) {
	fd.documentName = documentName
}

func (fd *FileDocument) SetDocumentCategory(documentCategory string) {
	fd.documentCategory = documentCategory
}

func (fd *FileDocument) SetDocumentData(documentData interface{}) {
	fd.documentData = documentData
}

func (fd *FileDocument) SetFileType(fileType string) {
	fd.fileType = fileType
}

func (fd *FileDocument) SetCreateTime(createTime string) {
	fd.createTime = createTime
}

func (fd *FileDocument) SetUpdateTime(updateTime string) {
	fd.updateTime = updateTime
}

func (fd *FileDocument) SetClientId(clientId string) {
	fd.clientId = clientId
}

func (fd *FileDocument) SetSubAccountId(subAccountId string) {
	fd.subAccountId = subAccountId
}
