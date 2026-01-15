package mongodb

const (
	CollectionUsers          = "users"
	CollectionAuthTokens     = "auth_tokens"
	CollectionApps           = "apps"
	CollectionTimeCodes      = "time_codes"
	CollectionGroups         = "groups"
	CollectionCollaborations = "collaborations"
	CollectionStorages       = "storages"
	CollectionStories        = "stories"
	CollectionStoryData      = "story_data"
	CollectionReactions      = "reactions"
	CollectionShorts         = "shorts"
)

var Collections = []string{
	CollectionUsers,
	CollectionAuthTokens,
	CollectionApps,
	CollectionTimeCodes,
	CollectionGroups,
	CollectionCollaborations,
	CollectionStorages,
	CollectionStoryData,
	CollectionStories,
	CollectionReactions,
	CollectionShorts,
}
