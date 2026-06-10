package model

// Role 定义仓库协作的角色类型
type Role string

const (
	RoleReporter   Role = "reporter"
	RoleDeveloper  Role = "developer"
	RoleMaintainer Role = "maintainer"
	RoleOwner      Role = "owner"
)

// roleWeights 是角色权重映射 — 单一真源
var roleWeights = map[Role]int{
	RoleReporter:   5,
	RoleDeveloper:  10,
	RoleMaintainer: 20,
	RoleOwner:      30,
}

// Weight 返回角色对应的权限权重；未知角色返回 0
func (r Role) Weight() int {
	w, ok := roleWeights[r]
	if !ok {
		return 0
	}
	return w
}

// HasMinRole 检查当前角色是否达到最低要求
func (r Role) HasMinRole(minRole Role) bool {
	return r.Weight() >= minRole.Weight()
}

// ValidRoles 返回所有有效角色列表
func ValidRoles() []Role {
	return []Role{RoleReporter, RoleDeveloper, RoleMaintainer, RoleOwner}
}
