package people

import "gorm.io/gorm"

type Employee struct {
	gorm.Model
	Name   string `json:"name"`
	Designation string `json: "designation"`
	Email string `json: "email" gorm: "unique"`
	PhoneOffice string `json: "phone_office"`
	PhonePersonal string `json: "phone_personal"`
	Office string `json": "address"`
	Photo string `json: "photo"`
	Priority string `json: "priorirty"`
}


type EmployeeInput struct {
	Name   string `json:"name" binding :"required"`
	Designation string `json: "designation" binding:"required"`
	Email string `json: "email" gorm: "unique" `
	PhoneOffice string `json: "phone_office"`
	PhonePersonal string `json: "phone_personal"`
	Office string `json": "address"`
	Photo string `json: "photo"`
	Priority string `json: "priorirty" binding:"required"`
}