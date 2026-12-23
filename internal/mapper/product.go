package mapper

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/milesn-create/shopapi/internal/model"
)

func ToProductDAO(productDTO model.ProductDTO) (model.ProductDAO, error) {
	supplierID, err := uuid.Parse(productDTO.SupplierID)
	if err != nil {
		return model.ProductDAO{}, fmt.Errorf("parse supplier id: %w", ErrIncorrectID)
	}
	if productDTO.ImageID != nil {
		imageID, err := uuid.Parse(*productDTO.ImageID)
		if err != nil {
			return model.ProductDAO{}, fmt.Errorf("parse image id: %w", ErrIncorrectID)
		}
		return model.ProductDAO{Name: productDTO.Name, Category: productDTO.Category, Price: productDTO.Price, AvailableStock: productDTO.AvailableStock, SupplierID: supplierID, ImageID: &imageID}, nil
	}
	return model.ProductDAO{Name: productDTO.Name, Category: productDTO.Category, Price: productDTO.Price, AvailableStock: productDTO.AvailableStock, SupplierID: supplierID}, nil
}
func ToProductDTO(productDAO model.ProductDAO) model.ProductDTO {
	var imageID *string
	if productDAO.ImageID != nil {
		imageIDTemp := productDAO.ImageID.String()
		imageID = &imageIDTemp
	}
	return model.ProductDTO{ID: productDAO.ID.String(), Name: productDAO.Name, Category: productDAO.Category, Price: productDAO.Price, AvailableStock: productDAO.AvailableStock, LastUpdateDate: productDAO.LastUpdateDate, SupplierID: productDAO.SupplierID.String(), ImageID: imageID}

}
