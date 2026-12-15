package gconst

type KeyGen struct {
	project string
	name    string
	id      string
}

func NewKeyGen(project, name, id string) *KeyGen {
	return &KeyGen{
		project: project,
		name:    name,
		id:      id,
	}
}
