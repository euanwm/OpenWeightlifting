package structs

type EventResponse struct {
	Event Event  `json:"event"`
	Lifts []Lift `json:"lifts"`
}

// RawEventResponse is an event's CSV file as stored: every column, including
// ones the processed event results do not use, with every value left as text.
type RawEventResponse struct {
	Federation string     `json:"federation"`
	ID         string     `json:"id"`
	Header     []string   `json:"header"`
	Rows       [][]string `json:"rows"`
}
