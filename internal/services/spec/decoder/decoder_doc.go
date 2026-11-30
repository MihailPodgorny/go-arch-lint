package decoder

import "github.com/MihailPodgorny/go-arch-lint/internal/services/spec"

type doc interface {
	spec.Document

	postSetup()
}
