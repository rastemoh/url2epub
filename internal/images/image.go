package images

// Image is one transformed asset ready to be embedded into the EPUB.
type Image struct {
	LocalPath string // e.g. "images/img-1.jpg" (used in the EPUB manifest)
	Bytes     []byte
	MediaType string // always "image/jpeg" after transform
}
