package projects

// Label returns "<scope>/<projectName>", where scope is the owner username of a personal project
// or the organization slug of an organization project.
// When the scope is unknown, it only returns the project name, which may be empty.
func Label(scope, projectName string) string {
	if scope == "" || projectName == "" {
		return projectName
	}
	return scope + "/" + projectName
}
