package content

type Paragraph struct {
	Text     string `json:"text"`
	Emphasis string `json:"emphasis,omitempty"`
}

type Image struct {
	Src    string `json:"src"`
	Alt    string `json:"alt,omitempty"`
	FocalX *int   `json:"focalX,omitempty"`
	FocalY *int   `json:"focalY,omitempty"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

type Screenshot struct {
	Src    string `json:"src"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Stat struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Project struct {
	Slug         string       `json:"slug"`
	Title        string       `json:"title"`
	Cover        Image        `json:"cover"`
	Showcase     []Image      `json:"showcase,omitempty"`
	SiteURL      string       `json:"siteUrl"`
	SiteLabel    string       `json:"siteLabel"`
	Role         string       `json:"role"`
	RoleText     string       `json:"roleText"`
	TLDR         Paragraph    `json:"tldr"`
	Stats        []Stat       `json:"stats,omitempty"`
	Goals        []string     `json:"goals"`
	Process      []Paragraph  `json:"process"`
	Screenshots  []Screenshot `json:"screenshots"`
	Deliverables []string     `json:"deliverables"`
	Stack        []string     `json:"stack,omitempty"`
	Timeline     string       `json:"timeline,omitempty"`
	FigmaURL     string       `json:"figmaUrl,omitempty"`
}

func (l *Loader) Projects() ([]Project, error) {
	var projects []Project
	if err := l.read("works.json", &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (l *Loader) Find(slug string) (Project, bool) {
	if !slugPattern.MatchString(slug) {
		return Project{}, false
	}
	projects, err := l.Projects()
	if err != nil {
		return Project{}, false
	}
	for _, project := range projects {
		if project.Slug == slug {
			return project, true
		}
	}
	return Project{}, false
}

func (l *Loader) Other(slug string, limit int) []Project {
	projects, err := l.Projects()
	if err != nil {
		return nil
	}
	related := make([]Project, 0, limit)
	for _, project := range projects {
		if project.Slug == slug {
			continue
		}
		related = append(related, project)
		if len(related) == limit {
			break
		}
	}
	return related
}
