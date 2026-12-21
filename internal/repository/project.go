package repository

import (
	"context"
	"fmt"

	"github.com/GunarsK-portfolio/portfolio-common/utils"
	"github.com/GunarsK-portfolio/public-api/internal/models"
	"gorm.io/gorm"
)

func (r *repository) GetAllProjects(ctx context.Context) ([]models.PortfolioProject, error) {
	var projects []models.PortfolioProject
	err := r.projectQuery(ctx).
		Order("featured DESC, display_order ASC, start_date DESC").
		Find(&projects).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get all projects: %w", err)
	}

	for i := range projects {
		r.populateProject(&projects[i])
	}

	return projects, nil
}

func (r *repository) GetProjectBySlug(ctx context.Context, slug string) (*models.PortfolioProject, error) {
	var project models.PortfolioProject
	err := r.projectQuery(ctx).
		Where("slug = ?", slug).
		First(&project).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get project by slug %q: %w", slug, err)
	}

	r.populateProject(&project)

	return &project, nil
}

// projectQuery preloads a project's image and its technologies in display order
func (r *repository) projectQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).
		Preload("ImageFile").
		Preload("Technologies", func(db *gorm.DB) *gorm.DB {
			return db.Preload("SkillType").Order("portfolio.skills.display_order ASC")
		})
}

// populateProject fills the image URL and each technology's type name
func (r *repository) populateProject(project *models.PortfolioProject) {
	utils.PopulateFileURL(project.ImageFile, r.filesAPIURL)
	for i := range project.Technologies {
		if project.Technologies[i].SkillType != nil {
			project.Technologies[i].Type = project.Technologies[i].SkillType.Name
		}
	}
}
