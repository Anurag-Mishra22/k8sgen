package cmd

import "os"

// embed the templates directory so templates are available at runtime
//
// getTemplate reads template files from the local templates directory.
// We use runtime file reads (instead of embed) so the tool can be run from
// the project root without moving template files into the package.
func getTemplate(name string) string {
	b, err := os.ReadFile("templates/" + name + ".tmpl")
	if err != nil {
		return ""
	}
	return string(b)
}
