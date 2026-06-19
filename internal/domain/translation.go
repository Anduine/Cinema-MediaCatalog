package domain

type Translation struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Type     string `json:"type"`
}
