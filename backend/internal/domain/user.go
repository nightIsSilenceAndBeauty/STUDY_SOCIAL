package domain

import "time"

type Visibility string

const (
	VisibilityPublic       Visibility = "public"
	VisibilitySharedGroups Visibility = "shared_groups"
	VisibilityPrivate      Visibility = "private"
)

type User struct {
	ID          string
	Nickname    string
	DisplayName string
	About       string
	Visibility  Visibility
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
