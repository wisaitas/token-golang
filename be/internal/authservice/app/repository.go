package app

type repository struct {
}

func newRepository(
	client *client,
) *repository {
	return &repository{}
}
