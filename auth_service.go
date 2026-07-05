package main

import "StreamPointsOverlay/internal/auth"

type AuthService struct {
	*auth.Service
	status AuthStatus
}

func NewAuthService() *AuthService {
	return &AuthService{Service: auth.NewService()}
}

func (s *AuthService) Status(clientID string) AuthStatus {
	status := s.Service.Status(clientID)
	if s.status.UserID != "" {
		status.UserID = s.status.UserID
	}
	if s.status.UserLogin != "" {
		status.UserLogin = s.status.UserLogin
	}
	if s.status.DisplayName != "" {
		status.DisplayName = s.status.DisplayName
	}
	return status
}

func (s *AuthService) PollDeviceAuth(clientID, deviceCode string) (AuthStatus, error) {
	status, err := s.Service.PollDeviceAuth(clientID, deviceCode)
	if err != nil {
		return status, err
	}
	s.status = status
	return s.Status(clientID), nil
}

func (s *AuthService) Validate(clientID string) error {
	if err := s.Service.Validate(clientID); err != nil {
		return err
	}
	s.status = s.Service.Status(clientID)
	return nil
}

func (s *AuthService) Disconnect() error {
	s.status = AuthStatus{}
	return s.Service.Disconnect()
}
