package generator

// The paths of the default API version, which most tests use.
var (
	controllerDir = controllerDirOf(defaultAPIVersion)
)

// apiGroupVersion is the apiVersion of a custom resource of the default API version.
const apiGroupVersion = "coralogix.com/" + defaultAPIVersion
