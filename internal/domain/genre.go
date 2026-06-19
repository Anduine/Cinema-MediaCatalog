package domain

type Genre struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	CategoriesIDs []int  `json:"categoriesIds,omitempty"`
}

type GenreDict struct {
	CategorySlug string   `json:"categorySlug"`
	Genres       []*Genre `json:"genres"`
}
