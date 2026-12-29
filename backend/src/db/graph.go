package db

type Chain []int

type Vertex Actor

// Edge keeps the first shared movie in src and dest for existing clients.
type Edge struct {
	Src          Credit       `json:"src"`
	Dest         Credit       `json:"dest"`
	Alternatives []MovieMatch `json:"alternatives,omitempty"`
}

// MovieMatch pairs both actors' credits for another movie they share.
type MovieMatch struct {
	Src  Credit `json:"src"`
	Dest Credit `json:"dest"`
}
