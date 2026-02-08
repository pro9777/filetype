package filetype

type Kind struct {
	Format    Format
	Extension string
	MIME      string
}

var Unknown = Kind{}
