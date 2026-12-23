package mapper

import (
	"github.com/milesn-create/shopapi/internal/model"
)

func ToSupplierDAO(supplierDTO model.SupplierDTO) model.SupplierDAO {
	return model.SupplierDAO{Name: supplierDTO.Name, PhoneNumber: supplierDTO.PhoneNumber}
}
func ToSupplierDTO(supplierDAO model.SupplierDAO, address model.AddressDAO) model.SupplierDTO {
	addressDTO := ToAddressDTO(address)
	return model.SupplierDTO{ID: supplierDAO.ID.String(), Name: supplierDAO.Name, Address: addressDTO, PhoneNumber: supplierDAO.PhoneNumber}
}
