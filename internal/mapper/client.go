package mapper

import (
	"fmt"
	"time"

	"github.com/milesn-create/shopapi/internal/model"
)

const birthdayLayout = "2006-01-02"

func ToClientDAO(clientDTO model.ClientDTO) (model.ClientDAO, error) {
	birthday, err := time.Parse(birthdayLayout, clientDTO.Birthday)
	if err != nil {
		return model.ClientDAO{}, fmt.Errorf("parse birthday: %w", err)
	}
	return model.ClientDAO{Name: clientDTO.Name, Surname: clientDTO.Surname, Birthday: birthday, Gender: clientDTO.Gender}, nil
}
func ToClientDTO(clientDAO model.ClientDAO, address model.AddressDAO) model.ClientDTO {
	return model.ClientDTO{ID: clientDAO.ID.String(), Name: clientDAO.Name, Surname: clientDAO.Surname, Birthday: clientDAO.Birthday.Format(birthdayLayout), Gender: clientDAO.Gender, RegistrationDate: clientDAO.RegistrationDate, Address: ToAddressDTO(address)}
}
