package controller

import (
	"time"
)

type CacheEntry struct {
	Hash string
	JSON []byte
	UID  string
}

type ResourceRecord struct {
	Timestamp       time.Time         `json:"timestamp"`
	ClusterID       string            `json:"cluster_id"`
	EventType       string            `json:"event_type"`
	APIGroup        string            `json:"group"`
	APIVersion      string            `json:"version"`
	Kind            string            `json:"kind"`
	Namespace       string            `json:"namespace"`
	Name            string            `json:"name"`
	UID             string            `json:"uid"`
	ResourceVersion string            `json:"resource_version"`
	Labels          map[string]string `json:"labels"`
	Data            string            `json:"data"`
	DiffData        string            `json:"diff_data"`
	SHA256          string            `json:"sha256"`
}
