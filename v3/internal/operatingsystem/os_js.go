//go:build js

package operatingsystem

func platformInfo() (*OS, error) {
	return &OS{ID: "js", Name: "Browser"}, nil
}
