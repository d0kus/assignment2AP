package model

type Pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type StatsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int64 `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
type DeleteResponse struct {
	Deleted string `json:"deleted"`
}
