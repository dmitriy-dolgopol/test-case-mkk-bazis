package handler

import (
	"net/http"
	"strconv"

	"taskmanager/internal/service"
	"taskmanager/pkg/httpresponse"
)

type AnalyticsHandler struct {
	analytics *service.AnalyticsService
}

func NewAnalyticsHandler(analytics *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

// Stats — запрос (а): GET /api/v1/teams/stats
func (h *AnalyticsHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.analytics.TeamStats(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpresponse.JSON(w, http.StatusOK, stats)
}

// TopCreators — запрос (б): GET /api/v1/teams/top-creators?month=YYYY-MM&team_id=1
func (h *AnalyticsHandler) TopCreators(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")

	var teamID *int64
	if raw := r.URL.Query().Get("team_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			httpresponse.Error(w, http.StatusBadRequest, "некорректный team_id")
			return
		}
		teamID = &id
	}

	result, err := h.analytics.TopCreators(r.Context(), month, teamID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpresponse.JSON(w, http.StatusOK, result)
}

// IntegrityIssues — запрос (в): GET /api/v1/tasks/integrity-issues
func (h *AnalyticsHandler) IntegrityIssues(w http.ResponseWriter, r *http.Request) {
	issues, err := h.analytics.IntegrityIssues(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpresponse.JSON(w, http.StatusOK, issues)
}
