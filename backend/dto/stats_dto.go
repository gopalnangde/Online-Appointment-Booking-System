package dto

// PublicStatsResponse holds dynamic platform statistics for public display.
type PublicStatsResponse struct {
	ProvidersCount    int64   `json:"providersCount"`
	AppointmentsCount int64   `json:"appointmentsCount"`
	SpecialtiesCount  int64   `json:"specialtiesCount"`
	AverageRating     float64 `json:"averageRating"`
}
