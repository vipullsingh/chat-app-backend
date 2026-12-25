package model

import (
	"golang.org/x/crypto/bcrypt"
)

type Password string

func (p Password) String() string {
	return string(p)
}

func (p Password) ToHash() string {
	hashedPassword, err := bcrypt.GenerateFromPassword(p.ToByte(), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	return string(hashedPassword)
}
func (p Password) ToByte() []byte {

	return []byte(p.String())
}

func (p Password) IsValid(hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), p.ToByte())
	return err == nil
}

type PasswordManager interface {
	ToByte(password string) []byte
	ToHash(password string) string
	IsValid(password string, hash string) bool
}

type PasswordManagerImpl struct{}

func (p *PasswordManagerImpl) ToHash(password string) string {

	hashedPassword, err := bcrypt.GenerateFromPassword(p.ToByte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	return string(hashedPassword)
}

func (p *PasswordManagerImpl) ToByte(password string) []byte {

	return []byte(password)
}

func (p *PasswordManagerImpl) IsValid(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), p.ToByte(password))
	return err == nil
}

//TODO::  password strength validation
