package mapper

import "github.com/milesn-create/shopapi/internal/model"

func ToImageDTO(imageDAO model.ImageDAO) model.ImageDTO {
	return model.ImageDTO{ID: imageDAO.ID.String()}
}
