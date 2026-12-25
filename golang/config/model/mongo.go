package model

type MongoID string

func (m MongoID) String() string {
	return string(m)
}
