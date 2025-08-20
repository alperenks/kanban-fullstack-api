package types

type TaskRequest struct {
	Title          string
	Description    string
	Priority       int
	DueDate        string
	AssigneeId     int
	ColumnID       *int
	Position       float64
	IfMatchVersion *int `json:"ifMatchVersion,omitempty"`
	BoardID        *int
}

type BoardRequest struct {
	Key        string
	Name       string
	Order      int
	IsArchived bool
}
