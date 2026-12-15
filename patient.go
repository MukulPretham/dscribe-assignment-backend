package main

import "time"

const (
	admissionDateLayout = "2006-01-02"
	statusAdmitted      = "Admitted"
	statusDischarged    = "Discharged"
)

type Patient struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name" gorm:"not null"`
	Age           int       `json:"age" gorm:"type:integer;not null"`
	Gender        string    `json:"gender" gorm:"not null"`
	Ward          string    `json:"ward" gorm:"not null"`
	Department    string    `json:"department" gorm:"not null"`
	Doctor        string    `json:"doctor" gorm:"not null"`
	AdmissionDate time.Time `json:"-" gorm:"type:date;not null"`
	Status        string    `json:"status" gorm:"not null"`
}

type patientInput struct {
	Name          string `json:"name"`
	Age           *int   `json:"age"`
	Gender        string `json:"gender"`
	Ward          string `json:"ward"`
	Department    string `json:"department"`
	Doctor        string `json:"doctor"`
	AdmissionDate string `json:"admission_date"`
}

type patientResponse struct {
	Patient
	AdmissionDate string `json:"admission_date"`
}

func (patient Patient) response() patientResponse {
	return patientResponse{
		Patient:       patient,
		AdmissionDate: patient.AdmissionDate.Format(admissionDateLayout),
	}
}
