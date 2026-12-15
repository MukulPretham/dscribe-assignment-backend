package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type patientHandlers struct {
	db                *gorm.DB
	admissionLocation *time.Location
}

func newRouter(db *gorm.DB, frontendOrigin string, admissionLocation *time.Location) *gin.Engine {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{frontendOrigin},
		AllowMethods: []string{
			http.MethodGet, http.MethodPost, http.MethodPut,
			http.MethodPatch, http.MethodDelete, http.MethodOptions,
		},
		AllowHeaders: []string{"Origin", "Content-Type"},
	}))

	handlers := patientHandlers{db: db, admissionLocation: admissionLocation}
	api := router.Group("/api")
	api.GET("/options", func(c *gin.Context) {
		c.JSON(http.StatusOK, admissionOptions)
	})
	api.GET("/patients", handlers.list)
	api.POST("/patients", handlers.create)
	api.PUT("/patients/:id", handlers.edit)
	api.PATCH("/patients/:id/discharge", handlers.discharge)
	api.DELETE("/patients/:id", handlers.delete)
	return router
}

func (h patientHandlers) list(c *gin.Context) {
	var patients []Patient
	if err := h.db.WithContext(c.Request.Context()).Order("id DESC").Find(&patients).Error; err != nil {
		databaseError(c, err)
		return
	}

	response := make([]patientResponse, 0, len(patients))
	for _, patient := range patients {
		response = append(response, patient.response())
	}
	c.JSON(http.StatusOK, response)
}

func (h patientHandlers) create(c *gin.Context) {
	patient, ok := h.readInput(c)
	if !ok {
		return
	}

	patient.Status = statusAdmitted
	if err := h.db.WithContext(c.Request.Context()).Create(&patient).Error; err != nil {
		databaseError(c, err)
		return
	}
	c.JSON(http.StatusCreated, patient.response())
}

func (h patientHandlers) edit(c *gin.Context) {
	id, ok := patientID(c)
	if !ok {
		return
	}
	patient, ok := h.readInput(c)
	if !ok {
		return
	}

	h.update(c, id, map[string]any{
		"name":           patient.Name,
		"age":            patient.Age,
		"gender":         patient.Gender,
		"ward":           patient.Ward,
		"department":     patient.Department,
		"doctor":         patient.Doctor,
		"admission_date": patient.AdmissionDate,
	})
}

func (h patientHandlers) discharge(c *gin.Context) {
	id, ok := patientID(c)
	if !ok {
		return
	}
	h.update(c, id, map[string]any{"status": statusDischarged})
}

func (h patientHandlers) update(c *gin.Context, id int64, changes map[string]any) {
	var patient Patient
	result := h.db.WithContext(c.Request.Context()).Model(&patient).
		Clauses(clause.Returning{}).Where("id = ?", id).Updates(changes)
	if result.Error != nil {
		databaseError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found."})
		return
	}
	c.JSON(http.StatusOK, patient.response())
}

func (h patientHandlers) delete(c *gin.Context) {
	id, ok := patientID(c)
	if !ok {
		return
	}

	result := h.db.WithContext(c.Request.Context()).Delete(&Patient{}, id)
	if result.Error != nil {
		databaseError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found."})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h patientHandlers) readInput(c *gin.Context) (Patient, bool) {
	var input *patientInput
	var extra json.RawMessage
	decoder := json.NewDecoder(c.Request.Body)
	if decoder.Decode(&input) != nil || input == nil || decoder.Decode(&extra) != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Send a valid patient JSON object."})
		return Patient{}, false
	}

	patient, fields := validatePatient(*input, time.Now().In(h.admissionLocation))
	if len(fields) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Check the patient details.", "fields": fields})
		return Patient{}, false
	}
	return patient, true
}

func patientID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Patient ID must be a positive integer."})
		return 0, false
	}
	return id, true
}

func databaseError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not complete the database operation."})
}
