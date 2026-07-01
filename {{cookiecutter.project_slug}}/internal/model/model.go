package model

// Model is a pluggable predictor. Replace Predict with your real artifact
// (ONNX runtime, a linked C library, or a call to a remote model server).
type Model struct {
	Version string
}

func New() *Model {
	return &Model{Version: "0.1.0-stub"}
}

// Predict is a deterministic stub: the mean of the feature vector.
func (m *Model) Predict(features []float64) float64 {
	if len(features) == 0 {
		return 0
	}
	var sum float64
	for _, f := range features {
		sum += f
	}
	return sum / float64(len(features))
}
