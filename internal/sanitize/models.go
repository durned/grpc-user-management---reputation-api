package sanitize

const (
	specialChars      = `!#$%&()*,-./=?@[\]^_~`
	requiredTagErrStr = "required field"
	maxTagErrStr      = "no longer than 16 chars"
	alphaTagErrStr    = "only alphabetic chars are allowed"
)
