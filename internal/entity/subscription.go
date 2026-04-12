package entity

type Subscription struct {
	Email     string
	RepoID    string
	Token     string
	Confirmed bool
}
