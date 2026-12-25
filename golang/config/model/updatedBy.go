package model

type UpdatedBy struct {
	updatedByType string
	updatedById   string
}

func NewUpdatedBy(updatedByType, updatedById string) UpdatedBy {
	return UpdatedBy{
		updatedByType: updatedByType,
		updatedById:   updatedById,
	}
}

func (u *UpdatedBy) SetUpdatedByType(updatedByType string) {
	u.updatedByType = updatedByType
}

func (u *UpdatedBy) SetUpdatedById(updatedById string) {
	u.updatedById = updatedById
}

func (u UpdatedBy) UpdatedByType() string {
	return u.updatedByType
}

func (u UpdatedBy) UpdatedById() string {
	return u.updatedById
}
