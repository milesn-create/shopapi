package model

import "github.com/google/uuid"

type ImageDAO struct {
	ID   uuid.UUID `db:"id"`
	Data []byte    `db:"image"`
}
type ImageDTO struct {
	ID string `json:"id"`
}
