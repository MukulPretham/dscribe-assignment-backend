package main

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

type patientOptions struct {
	Genders     []string `json:"genders"`
	Wards       []string `json:"wards"`
	Departments []string `json:"departments"`
	Doctors     []string `json:"doctors"`
}

var admissionOptions = patientOptions{
	Genders:     []string{"Female", "Male", "Other"},
	Wards:       []string{"General Ward", "Private Ward", "ICU"},
	Departments: []string{"General Medicine", "Cardiology", "Orthopedics"},
	Doctors:     []string{"Dr. Mehta", "Dr. Rao", "Dr. Shah"},
}

var namePattern = regexp.MustCompile(`^\p{L}+( \p{L}+)*$`)

func validatePatient(input patientInput, now time.Time) (Patient, map[string]string) {
	fields := make(map[string]string)
	name := strings.TrimSpace(input.Name)
	if !namePattern.MatchString(name) {
		fields["name"] = "Enter a name using letters and single spaces between words."
	}
	if input.Age == nil || *input.Age < 0 || *input.Age > 120 {
		fields["age"] = "Enter a whole-number age from 0 to 120."
	}
	if !slices.Contains(admissionOptions.Genders, input.Gender) {
		fields["gender"] = "Select a valid gender."
	}
	if !slices.Contains(admissionOptions.Wards, input.Ward) {
		fields["ward"] = "Select a valid ward."
	}
	if !slices.Contains(admissionOptions.Departments, input.Department) {
		fields["department"] = "Select a valid department."
	}
	if !slices.Contains(admissionOptions.Doctors, input.Doctor) {
		fields["doctor"] = "Select a valid doctor."
	}

	admissionDate, err := time.Parse(admissionDateLayout, input.AdmissionDate)
	if err != nil || admissionDate.Year() < 1 {
		fields["admission_date"] = "Enter a valid admission date in YYYY-MM-DD format."
	} else if input.AdmissionDate > now.Format(admissionDateLayout) {
		fields["admission_date"] = "Admission date cannot be in the future."
	}
	if len(fields) > 0 {
		return Patient{}, fields
	}

	return Patient{
		Name:          name,
		Age:           *input.Age,
		Gender:        input.Gender,
		Ward:          input.Ward,
		Department:    input.Department,
		Doctor:        input.Doctor,
		AdmissionDate: admissionDate,
	}, nil
}
