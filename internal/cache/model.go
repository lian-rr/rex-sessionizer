package cache

import "time"

type Index struct {
	Projects []Project `json:"projects"`
}

type Project struct {
	Path         string    `json:"path"`
	Title        string    `json:"title"`
	RelativePath string    `json:"relative_path"`
	Repository   string    `json:"repository"`
	SearchRoot   string    `json:"search_root"`
	ScannedAt    time.Time `json:"scanned_at"`
}
