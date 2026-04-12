package entity

type Subscription struct {
	Id           string
	Email        string
	RepositoryId string
	Token        string
	Confirmed    bool
}
