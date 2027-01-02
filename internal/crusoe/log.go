package crusoe

import (
	"log/slog"

	"github.com/crusoecloud/client-go/swagger/v1"
)

func imageAttr(image *swagger.CcrImage) slog.Attr {
	return slog.Any("image", (*imageValue)(image))
}

type imageValue swagger.CcrImage

func (image *imageValue) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("name", image.Name),
	)
}

func manifestAttr(manifest *swagger.Manifest) slog.Attr {
	return slog.Any("manifest", (*manifestValue)(manifest))
}

type manifestValue swagger.Manifest

func (manifest *manifestValue) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("digest", manifest.Digest),
		slog.String("size_bytes", manifest.SizeBytes),
	)
}

func repositoryAttr(repository *swagger.Repository) slog.Attr {
	return slog.Any("repository", (*repositoryValue)(repository))
}

type repositoryValue swagger.Repository

func (repository *repositoryValue) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", repository.Id),
		slog.String("name", repository.Name),
		slog.String("location", repository.Location),
	)
}
