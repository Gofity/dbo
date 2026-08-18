package dbo

type Search struct {
	Text  string `query:"text"`
	Page  uint   `query:"page"`
	Limit uint   `query:"limit"`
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
