package mock

import (
	"context"
	"reflect"

	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

type MockRepo struct {
	ctrl     *gomock.Controller
	recorder *MockRepoMockRecorder
}

type MockRepoMockRecorder struct {
	mock *MockRepo
}

func NewMockRepo(ctrl *gomock.Controller) *MockRepo {
	mock := &MockRepo{ctrl: ctrl}
	mock.recorder = &MockRepoMockRecorder{mock}
	return mock
}

func NewMockAbility(ctrl *gomock.Controller) *ability.Ability {
	repo := NewMockRepo(ctrl)
	return &ability.Ability{
		App:           repo,
		Collaboration: repo,
	}
}

func (m *MockRepo) EXPECT() *MockRepoMockRecorder {
	return m.recorder
}

func (m *MockRepo) CheckCollaborationAdmin(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckCollaborationAdmin", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckCollaborationAdmin(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckCollaborationAdmin", reflect.TypeOf((*MockRepo)(nil).CheckCollaborationAdmin), ctx, appID, userID)
}

func (m *MockRepo) CheckCollaborationMember(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckCollaborationMember", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckCollaborationMember(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckCollaborationMember", reflect.TypeOf((*MockRepo)(nil).CheckCollaborationMember), ctx, appID, userID)
}

func (m *MockRepo) CheckCollaboration(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckCollaboration", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckCollaboration(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckCollaboration", reflect.TypeOf((*MockRepo)(nil).CheckCollaboration), ctx, appID, userID)
}

func (m *MockRepo) CheckUserCreator(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckUserCreator", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckUserCreator(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckUserCreator", reflect.TypeOf((*MockRepo)(nil).CheckUserCreator), ctx, appID, userID)
}

func (m *MockRepo) CheckUserAdmin(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckUserAdmin", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckUserAdmin(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckUserAdmin", reflect.TypeOf((*MockRepo)(nil).CheckUserAdmin), ctx, appID, userID)
}

func (m *MockRepo) CheckUserAdminOrMember(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckUserAdminOrMember", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckUserAdminOrMember(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckUserAdminOrMember", reflect.TypeOf((*MockRepo)(nil).CheckUserAdminOrMember), ctx, appID, userID)
}

func (m *MockRepo) CheckReadAbility(ctx context.Context, appID, userID primitive.ObjectID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CheckReadAbility", ctx, appID, userID)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockRepoMockRecorder) CheckReadAbility(ctx context.Context, appID, userID primitive.ObjectID) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CheckReadAbility", reflect.TypeOf((*MockRepo)(nil).CheckReadAbility), ctx, appID, userID)
}
