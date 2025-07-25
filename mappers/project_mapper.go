package mappers

import (
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	"time"
)

func MapDomainProjectToProjectResponse(project *domain.Project) *dto.ProjectResponse {
	if project == nil {
		return nil
	}

	return &dto.ProjectResponse{
		ID:          project.ID,
		OwnerID:     project.OwnerID,
		Name:        project.Name,
		Description: project.Description,
		CreatedAt:   project.CreatedAt,
		UpdatedAt:   project.UpdatedAt,
	}
}

func MapDomainProjectToProjectCreateResponse(project *domain.Project) *dto.ProjectCreateResponse {
	if project == nil {
		return nil
	}

	return &dto.ProjectCreateResponse{
		ID:         project.ID.String(),
		RecordedAt: project.CreatedAt,
	}
}

func MapProjectRequestToDomainProject(req *dto.ProjectRequest) *domain.Project {
	if req == nil {
		return nil
	}

	return &domain.Project{
		OwnerID:     req.OwnerID,
		Name:        req.Name,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}
}

func MapDomainProjectsToProjectResponses(projects []*domain.Project) []*dto.ProjectResponse {
	if projects == nil {
		return nil
	}

	responses := make([]*dto.ProjectResponse, 0, len(projects))
	for _, project := range projects {
		responses = append(responses, MapDomainProjectToProjectResponse(project))
	}
	return responses
}
