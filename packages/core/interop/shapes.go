package interop

// Directions of a shape.
const (
	ShapeInput  = "input"
	ShapeOutput = "output"
)

// Shape is the data one tool or operation takes or gives.
type Shape struct {
	Name      string  `json:"name"`
	Direction string  `json:"direction"`
	Fields    []Field `json:"fields"`
}

// Field is one named value of a shape.
type Field struct {
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Format   string `json:"format,omitempty"`
	Required bool   `json:"required,omitempty"`
}
