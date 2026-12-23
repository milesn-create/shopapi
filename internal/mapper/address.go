package mapper

import (
	"github.com/milesn-create/shopapi/internal/model"
)

func ToAddressDTO(addressDAO model.AddressDAO) model.AddressDTO {
	return model.AddressDTO{ID: addressDAO.ID.String(), Country: addressDAO.Country, City: addressDAO.City, Street: addressDAO.Street}
}
func ToAddressDAO(addressDTO model.AddressDTO) model.AddressDAO {
	return model.AddressDAO{Country: addressDTO.Country, City: addressDTO.City, Street: addressDTO.Street}
}
