package extractor

// Message represents an extracted translatable string occurrence.
type Message struct {
	ID         string   `json:"id"`
	Context    string   `json:"context"`
	SourceFile string   `json:"sourceFile"`
	Line       int      `json:"line"`
	Comment    string   `json:"comment"`
	LatentVars []string `json:"latentVars"`
}
