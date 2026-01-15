package ability

import "go.mongodb.org/mongo-driver/mongo"

type Repo struct {
	db *mongo.Database
}

func newRepo(mdb *mongo.Database) *Repo {
	return &Repo{
		db: mdb,
	}
}

type Ability struct {
	App
	Collaboration
}

func NewAbility(mdb *mongo.Database) *Ability {
	return &Ability{
		App:           newRepo(mdb),
		Collaboration: newRepo(mdb),
	}
}
