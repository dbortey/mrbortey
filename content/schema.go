package content

type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type FieldItem struct {
	Kind   string        `json:"kind,omitempty"`
	Fields []FieldSchema `json:"fields,omitempty"`
	Alt    *bool         `json:"alt,omitempty"`
	Focal  bool          `json:"focal,omitempty"`
	Dims   bool          `json:"dims,omitempty"`
}

type FieldSchema struct {
	Key     string        `json:"key"`
	Label   string        `json:"label"`
	Kind    string        `json:"kind"`
	Options []FieldOption `json:"options,omitempty"`
	Item    *FieldItem    `json:"item,omitempty"`
	Fields  []FieldSchema `json:"fields,omitempty"`
	Alt     *bool         `json:"alt,omitempty"`
	Focal   bool          `json:"focal,omitempty"`
	Dims    bool          `json:"dims,omitempty"`
	Min     *float64      `json:"min,omitempty"`
	Max     *float64      `json:"max,omitempty"`
}

type SectionSchema struct {
	Type     string        `json:"type"`
	Label    string        `json:"label"`
	Slot     string        `json:"slot,omitempty"`
	Variants []string      `json:"variants"`
	Fields   []FieldSchema `json:"fields"`
}

type SlotSchema struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type PageSchema struct {
	Label    string          `json:"label"`
	Path     string          `json:"path"`
	File     string          `json:"file"`
	Slots    []SlotSchema    `json:"slots,omitempty"`
	Sections []SectionSchema `json:"sections"`
}

type Token struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"`
	Options []string `json:"options,omitempty"`
}

type TokenGroup struct {
	Label  string  `json:"label"`
	Tokens []Token `json:"tokens"`
}

type TokenSchema struct {
	File   string       `json:"file"`
	Groups []TokenGroup `json:"groups"`
}

type WorksSchema struct {
	Label  string        `json:"label"`
	Fields []FieldSchema `json:"fields"`
}

type Schema struct {
	Version int                   `json:"version"`
	Tokens  TokenSchema           `json:"tokens"`
	Pages   map[string]PageSchema `json:"pages"`
	Works   WorksSchema           `json:"works"`
}

func (l *Loader) Schema() (Schema, error) {
	var schema Schema
	if err := l.read("schema.json", &schema); err != nil {
		return Schema{}, err
	}
	return schema, nil
}
