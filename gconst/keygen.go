package gconst

import "fmt"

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
func (k *KeyGen) AdminRoleAuth(merchantId int, roleId int) string {
	return fmt.Sprintf("%v:admin:role:auth:%v:%v", k.project, merchantId, roleId)
}
