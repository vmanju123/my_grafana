package models

type FolderRequest struct {
	Folders []FolderToProvision `json:"folders"`
}

type FolderToProvision struct {
	ID    int        `json:"id"`
	Items FolderItem `json:"items"`
}

type FolderItem struct {
	ID            string `json:"id"`
	UID           string `json:"uid"`
	Title         string `json:"title"`
	Expanded      bool   `json:"expanded"`
	Items         []Item `json:"items"`
	URL           string `json:"url"`
	Icon          string `json:"icon"`
	Score         int    `json:"score"`
	Type          string `json:"type"`
	Selected      bool   `json:"selected"`
	ItemsFetching bool   `json:"itemsFetching"`
	Checked       bool   `json:"checked"`
}

type Item struct {
	ID          string   `json:"id"`
	UID         string   `json:"uid"`
	Title       string   `json:"title"`
	URI         string   `json:"uri"`
	URL         string   `json:"url"`
	Slug        string   `json:"slug"`
	Type        string   `json:"type"`
	Tags        []string `json:"tags"`
	IsStarred   bool     `json:"isStarred"`
	FolderID    string   `json:"folderId"`
	FolderUID   string   `json:"folderUid"`
	FolderTitle string   `json:"folderTitle"`
	FolderURL   string   `json:"folderUrl"`
	Checked     bool     `json:"checked"`
}
