package service

import (
	"errors"
	"testing"

	"kbtu_prac_8/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}
	mockRepo.EXPECT().GetUserByID(1).Return(user, nil)

	result, err := userService.GetUserByID(1)
	assert.NoError(t, err)
	assert.Equal(t, user, result)
}

func TestCreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}
	mockRepo.EXPECT().CreateUser(user).Return(nil)

	err := userService.CreateUser(user)
	assert.NoError(t, err)
}

func TestRegisterUser(t *testing.T) {
	user := &repository.User{ID: 10, Name: "New User"}
	email := "new@example.com"
	existing := &repository.User{ID: 1, Name: "Existing"}
	repoErr := errors.New("create failed")

	tests := []struct {
		name      string
		setup     func(m *repository.MockUserRepository)
		wantErr   bool
		errSubstr string
	}{
		{
			name: "user already exists",
			setup: func(m *repository.MockUserRepository) {
				m.EXPECT().GetByEmail(email).Return(existing, nil)
			},
			wantErr:   true,
			errSubstr: "already exists",
		},
		{
			name: "new user success",
			setup: func(m *repository.MockUserRepository) {
				m.EXPECT().GetByEmail(email).Return(nil, nil)
				m.EXPECT().CreateUser(user).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repository error on CreateUser",
			setup: func(m *repository.MockUserRepository) {
				m.EXPECT().GetByEmail(email).Return(nil, nil)
				m.EXPECT().CreateUser(user).Return(repoErr)
			},
			wantErr:   true,
			errSubstr: "create failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockRepo := repository.NewMockUserRepository(ctrl)
			tt.setup(mockRepo)

			svc := NewUserService(mockRepo)
			err := svc.RegisterUser(user, email)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestUpdateUserName(t *testing.T) {
	getErr := errors.New("user not found")
	updErr := errors.New("update failed")

	tests := []struct {
		name      string
		id        int
		newName   string
		setup     func(m *repository.MockUserRepository)
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "empty name",
			id:        5,
			newName:   "",
			setup:     func(m *repository.MockUserRepository) {},
			wantErr:   true,
			errSubstr: "name cannot be empty",
		},
		{
			name:    "user not found / repo error",
			id:      42,
			newName: "Updated",
			setup: func(m *repository.MockUserRepository) {
				m.EXPECT().GetUserByID(42).Return(nil, getErr)
			},
			wantErr:   true,
			errSubstr: "user not found",
		},
		{
			name:    "successful update verifies name changed",
			id:      5,
			newName: "Bakytzhan New",
			setup: func(m *repository.MockUserRepository) {
				original := &repository.User{ID: 5, Name: "Old Name"}
				m.EXPECT().GetUserByID(5).Return(original, nil)
				m.EXPECT().UpdateUser(gomock.Any()).DoAndReturn(func(u *repository.User) error {
					if u.Name != "Bakytzhan New" {
						return errors.New("name was not changed before update")
					}
					if u.ID != 5 {
						return errors.New("wrong ID passed to UpdateUser")
					}
					return nil
				})
			},
			wantErr: false,
		},
		{
			name:    "UpdateUser fails",
			id:      7,
			newName: "Another Name",
			setup: func(m *repository.MockUserRepository) {
				user := &repository.User{ID: 7, Name: "Old"}
				m.EXPECT().GetUserByID(7).Return(user, nil)
				m.EXPECT().UpdateUser(gomock.Any()).Return(updErr)
			},
			wantErr:   true,
			errSubstr: "update failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockRepo := repository.NewMockUserRepository(ctrl)
			tt.setup(mockRepo)

			svc := NewUserService(mockRepo)
			err := svc.UpdateUserName(tt.id, tt.newName)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDeleteUser(t *testing.T) {
	repoErr := errors.New("delete failed")

	tests := []struct {
		name      string
		id        int
		setup     func(m *repository.MockUserRepository)
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "attempt to delete admin",
			id:        1,
			setup:     func(m *repository.MockUserRepository) {},
			wantErr:   true,
			errSubstr: "not allowed to delete admin",
		},
		{
			name: "successful delete verifies id passed to repo",
			id:   42,
			setup: func(m *repository.MockUserRepository) {
				m.EXPECT().DeleteUser(gomock.Any()).DoAndReturn(func(id int) error {
					if id != 42 {
						return errors.New("wrong id passed to DeleteUser")
					}
					return nil
				})
			},
			wantErr: false,
		},
		{
			name: "repository error",
			id:   7,
			setup: func(m *repository.MockUserRepository) {
				m.EXPECT().DeleteUser(7).Return(repoErr)
			},
			wantErr:   true,
			errSubstr: "delete failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockRepo := repository.NewMockUserRepository(ctrl)
			tt.setup(mockRepo)

			svc := NewUserService(mockRepo)
			err := svc.DeleteUser(tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
