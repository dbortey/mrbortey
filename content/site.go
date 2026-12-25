package content

type NavItem struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type Contact struct {
	WhatsApp    string `json:"whatsapp"`
	WhatsAppTel string `json:"whatsappTel"`
}

type Site struct {
	Nav     []NavItem `json:"nav"`
	Contact Contact   `json:"contact"`
}

func (l *Loader) Site() (Site, error) {
	var site Site
	if err := l.read("site.json", &site); err != nil {
		return Site{}, err
	}
	return site, nil
}
