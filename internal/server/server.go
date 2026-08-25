package server

import "net/http"

func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/profile", handleProfile)
	mux.HandleFunc("/api/sample", handleSample)
	mux.HandleFunc("/api/compare", handleCompare)
	mux.HandleFunc("/api/validate", handleValidate)
	mux.HandleFunc("/api/peak", handlePeak)
	mux.HandleFunc("/api/density", handleDensity)
	mux.HandleFunc("/api/defaults", handleDefaults)
	mux.HandleFunc("/api/required_fields", handleRequiredFields)
	mux.HandleFunc("/api/version", handleVersion)
	mux.HandleFunc("/api/info", handleInfo)
	mux.HandleFunc("/api/endpoints", handleEndpoints)
	return mux
}

func ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, New())
}
