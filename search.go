package dbo

type Search struct {
	Text  string `json:"text" query:"text"`
	Page  uint   `json:"page" query:"page"`
	Limit uint   `json:"limit" query:"limit"`
}

func (x *Search) Sanitize() (err error) {
	if x.Page <= 0 {
		x.Page = 1
	}

	if x.Limit <= 0 {
		x.Limit = 50
	}

	return
}
