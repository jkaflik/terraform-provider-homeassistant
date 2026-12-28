package homeassistant

type Dashboard struct {
	ID            string `json:"id"`
	URLPath       string `json:"url_path"`
	Mode          string `json:"mode"`
	Title         string `json:"title"`
	Icon          string `json:"icon,omitempty"`
	ShowInSidebar bool   `json:"show_in_sidebar"`
	RequireAdmin  bool   `json:"require_admin"`
	Filename      string `json:"filename,omitempty"`
}

type CreateDashboardInput struct {
	URLPath       string
	Title         string
	Icon          string
	ShowInSidebar bool
	RequireAdmin  bool
}

type UpdateDashboardInput struct {
	Title         string
	Icon          string
	ShowInSidebar bool
	RequireAdmin  bool
}
