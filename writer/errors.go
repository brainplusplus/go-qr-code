package writer

import "errors"

var (
	ErrValidationNotSupported    = errors.New("writer does not support validation")
	ErrLabelLineBreaks           = errors.New("label does not support line breaks")
	ErrSVGLogoNotSupported       = errors.New("svg logos are not supported by raster writers")
	ErrSVGLogoDimensions         = errors.New("svg logos require explicit width and height")
	ErrSVGLogoPunchoutBackground = errors.New("svg logos do not support punchout background")
)
