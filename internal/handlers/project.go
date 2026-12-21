package handlers

import (
	"net/http"

	commonHandlers "github.com/GunarsK-portfolio/portfolio-common/handlers"
	"github.com/GunarsK-portfolio/public-api/internal/models"
	"github.com/gin-gonic/gin"
)

// GetProjects godoc
// @Summary Get all portfolio projects
// @Description Get list of all portfolio projects with technologies
// @Tags projects
// @Produce json
// @Success 200 {array} models.PortfolioProject
// @Failure 500 {object} map[string]string
// @Router /projects [get]
func (h *Handler) GetProjects(c *gin.Context) {
	var projects []models.PortfolioProject
	projects, err := h.repo.GetAllProjects(c.Request.Context())
	if err != nil {
		commonHandlers.LogAndRespondError(c, http.StatusInternalServerError, err, "failed to fetch projects")
		return
	}
	c.JSON(http.StatusOK, projects)
}

// GetProjectBySlug godoc
// @Summary Get portfolio project by slug
// @Description Get detailed information about a specific portfolio project
// @Tags projects
// @Produce json
// @Param slug path string true "Project slug"
// @Success 200 {object} models.PortfolioProject
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{slug} [get]
func (h *Handler) GetProjectBySlug(c *gin.Context) {
	project, err := h.repo.GetProjectBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		commonHandlers.HandleRepositoryError(c, err, "project not found", "failed to fetch project")
		return
	}
	c.JSON(http.StatusOK, project)
}
