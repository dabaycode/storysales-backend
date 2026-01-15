package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CollaborationStatus string

const (
	CollaborationStatusNew     CollaborationStatus = "new"
	CollaborationStatusConfirm CollaborationStatus = "confirm"
	CollaborationStatusDecline CollaborationStatus = "decline"
	CollaborationStatusRemove  CollaborationStatus = "remove"
)

type CollaborationRole string

const (
	CollaborationRoleOwner  CollaborationRole = "owner"
	CollaborationRoleAdmin  CollaborationRole = "admin"
	CollaborationRoleMember CollaborationRole = "member"
)

type Collaboration struct {
	ID                primitive.ObjectID  `json:"id"                 bson:"_id,omitempty"`
	CreatorID         primitive.ObjectID  `json:"creator_id"         bson:"creator_id"`
	CollaboratorID    primitive.ObjectID  `json:"collaborator_id"    bson:"collaborator_id"`
	CollaboratorEmail string              `json:"collaborator_email" bson:"collaborator_email"`
	AppID             primitive.ObjectID  `json:"app_id"             bson:"app_id"`
	Role              CollaborationRole   `json:"role"               bson:"role"`
	Status            CollaborationStatus `json:"status"             bson:"status"`
	CreatedAt         time.Time           `json:"created_at"         bson:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"         bson:"updated_at"`
}

type CollaborationInputCreate struct {
	CreatorID         primitive.ObjectID  `json:"-"                  bson:"creator_id"`
	CollaboratorID    primitive.ObjectID  `json:"-"                  bson:"collaborator_id"`
	CollaboratorEmail string              `json:"collaborator_email" bson:"collaborator_email" binding:"required"`
	AppID             primitive.ObjectID  `json:"app_id"             bson:"app_id"`
	Role              CollaborationRole   `json:"role"               bson:"role"               binding:"required"`
	Status            CollaborationStatus `json:"-"                  bson:"status"`
	CreatedAt         time.Time           `json:"-"                  bson:"created_at"`
	UpdatedAt         time.Time           `json:"-"                  bson:"updated_at"`
}

type CollaborationInputUpdate struct {
	Role      *CollaborationRole   `json:"role"   bson:"role,omitempty"`
	Status    *CollaborationStatus `json:"status" bson:"status,omitempty"`
	UpdatedAt time.Time            `json:"-"      bson:"updated_at"`
}

type CollaborationEmail struct {
	ID    primitive.ObjectID `json:"id"     bson:"_id"    binding:"required"`
	AppID primitive.ObjectID `json:"app_id" bson:"app_id" binding:"required"`
}

type CollaborationIDInput struct {
	ID primitive.ObjectID `json:"id" bson:"_id,omitempty"`
}

type CollaboratorResponse struct {
	ID                primitive.ObjectID  `json:"id"                 bson:"_id,omitempty"`
	CollaboratorID    *primitive.ObjectID `json:"collaborator_id"    bson:"collaborator_id"`
	CollaboratorEmail string              `json:"collaborator_email" bson:"collaborator_email"`
	Role              CollaborationRole   `json:"role"   bson:"role,omitempty"`
	Status            CollaborationStatus `json:"status" bson:"status,omitempty"`
}
