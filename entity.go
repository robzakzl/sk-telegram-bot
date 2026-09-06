package main

import "time"

// Provided by the Yandex Cloud trigger that calls the cloud function
type CloudTriggerPayload struct {
	EventMetadata struct {
		EventID   string    `json:"event_id"`
		EventType string    `json:"event_type"`
		CreatedAt time.Time `json:"created_at"`
		CloudID   string    `json:"cloud_id"`
		FolderID  string    `json:"folder_id"`
	} `json:"event_metadata"`
	Details struct {
		TriggerID string `json:"trigger_id"`
		Payload   string `json:"payload"`
	} `json:"details"`
}
