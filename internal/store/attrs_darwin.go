package store

// keepAttribute keeps every attribute (Finder tags, comments, a resource
// fork) but a download's quarantine mark, which describes a file bava did not
// write.
func keepAttribute(name string) bool {
	return name != "com.apple.quarantine"
}
