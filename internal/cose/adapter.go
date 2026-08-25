package cose

type Algorithm int

const (
	EdDSA Algorithm = -8
	ES256 Algorithm = -7
)

func Supported(a Algorithm) bool { return a == EdDSA || a == ES256 }
