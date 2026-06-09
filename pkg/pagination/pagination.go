package pagination

type Pagination struct {
	Page    int `form:"page" json:"page"`
	PerPage int `form:"per_page" json:"per_page"`
}

func (p *Pagination) GetOffset() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PerPage <= 0 {
		p.PerPage = 20
	}
	if p.PerPage > 100 {
		p.PerPage = 100
	}
	return (p.Page - 1) * p.PerPage
}

func (p *Pagination) GetLimit() int {
	if p.PerPage <= 0 {
		p.PerPage = 20
	}
	if p.PerPage > 100 {
		p.PerPage = 100
	}
	return p.PerPage
}

func (p *Pagination) GetPage() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	return p.Page
}

type Sortable struct {
	Pagination
	SortBy    string `form:"sort_by" json:"sort_by"`
	SortOrder string `form:"sort_order" json:"sort_order"`
}

func (s *Sortable) GetSortBy() string {
	if s.SortBy == "" {
		return "id"
	}
	return s.SortBy
}

func (s *Sortable) GetSortOrder() string {
	if s.SortOrder != "asc" && s.SortOrder != "ASC" {
		return "DESC"
	}
	return "ASC"
}
