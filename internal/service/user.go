package service

import (
	"errors"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetByID(id int64) (*model.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *UserService) List(req *model.UserListRequest) ([]*model.User, int64, error) {
	return s.userRepo.List(req)
}

func (s *UserService) UpdateStatus(id int64, status int) error {
	return s.userRepo.UpdateStatus(id, status)
}

func (s *UserService) ListAddresses(userID int64) ([]*model.UserAddress, error) {
	return s.userRepo.ListAddresses(userID)
}

func (s *UserService) CreateAddress(userID int64, req *model.AddressCreateRequest) (*model.UserAddress, error) {
	addr := &model.UserAddress{
		UserID:    userID,
		Name:      req.Name,
		Phone:     req.Phone,
		Province:  req.Province,
		City:      req.City,
		District:  req.District,
		Address:   req.Address,
		IsDefault: req.IsDefault,
	}

	if addr.IsDefault == 1 {
		_ = s.userRepo.ResetDefaultAddress(userID)
	}

	if err := s.userRepo.CreateAddress(addr); err != nil {
		return nil, err
	}

	addrs, _ := s.userRepo.ListAddresses(userID)
	for _, a := range addrs {
		if a.Name == addr.Name && a.Phone == addr.Phone && a.Address == addr.Address {
			return a, nil
		}
	}
	return addr, nil
}

func (s *UserService) UpdateAddress(userID, addrID int64, req *model.AddressUpdateRequest) (*model.UserAddress, error) {
	addr, err := s.userRepo.GetAddressByID(addrID)
	if err != nil {
		return nil, err
	}
	if addr == nil || addr.UserID != userID {
		return nil, errors.New("地址不存在")
	}

	if req.Name != "" {
		addr.Name = req.Name
	}
	if req.Phone != "" {
		addr.Phone = req.Phone
	}
	if req.Province != "" {
		addr.Province = req.Province
	}
	if req.City != "" {
		addr.City = req.City
	}
	if req.District != "" {
		addr.District = req.District
	}
	if req.Address != "" {
		addr.Address = req.Address
	}
	if req.IsDefault != nil {
		if *req.IsDefault == 1 {
			_ = s.userRepo.ResetDefaultAddress(userID)
		}
		addr.IsDefault = *req.IsDefault
	}

	if err := s.userRepo.UpdateAddress(addr); err != nil {
		return nil, err
	}
	return addr, nil
}

func (s *UserService) DeleteAddress(userID, addrID int64) error {
	addr, err := s.userRepo.GetAddressByID(addrID)
	if err != nil {
		return err
	}
	if addr == nil || addr.UserID != userID {
		return errors.New("地址不存在")
	}
	return s.userRepo.DeleteAddress(addrID, userID)
}
