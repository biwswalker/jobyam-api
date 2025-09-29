package services

import (
	"errors"
	"job-connect-api/entity/About"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AboutService struct {
	DB *gorm.DB
}

// NewAboutService creates a new instance of AboutService
func NewAboutService(db *gorm.DB) *AboutService {
	return &AboutService{DB: db}
}

// GetAboutByID retrieves an About entry by ID
func (s *AboutService) GetAboutByID(id uuid.UUID) (*About.AboutModel, error) {
	var about About.AboutModel
	result := s.DB.Where("id = ?", id).First(&about)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("about not found")
		}
		return nil, result.Error
	}
	return &about, nil
}

// GetAllAbouts retrieves all About entries
func (s *AboutService) GetAllAbouts() ([]About.AboutModel, error) {
	var abouts []About.AboutModel
	result := s.DB.Find(&abouts)
	if result.Error != nil {
		return nil, result.Error
	}
	return abouts, nil
}

// GetAboutsByTypeId retrieves all About entries with the specified type ID
func (s *AboutService) GetAboutsByTypeId(typeId int) ([]About.AboutModel, error) {
	var abouts []About.AboutModel
	result := s.DB.Where("type_id = ?", typeId).Find(&abouts)
	if result.Error != nil {
		return nil, result.Error
	}
	return abouts, nil
}

// UpdateAbout updates an existing About entry
func (s *AboutService) UpdateAbout(about *About.AboutModel) error {
	if about.ID == uuid.Nil {
		return errors.New("invalid about ID")
	}

	// Check if the about exists
	var existingAbout About.AboutModel
	result := s.DB.Where("id = ?", about.ID).First(&existingAbout)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return errors.New("about not found")
		}
		return result.Error
	}

	// Update the about
	result = s.DB.Save(about)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// CreateAbout creates a new About entry
func (s *AboutService) CreateAbout(about *About.AboutModel) error {
	// Generate a new UUID if not provided
	if about.ID == uuid.Nil {
		about.ID = uuid.New()
	}

	result := s.DB.Create(about)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// DeleteAbout deletes an About entry by ID
func (s *AboutService) DeleteAbout(id uuid.UUID) error {
	result := s.DB.Delete(&About.AboutModel{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("about not found")
	}
	return nil
}
