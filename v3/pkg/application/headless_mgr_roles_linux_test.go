//go:build linux && !android && (!production || devtools)

package application

import "testing"

// The labels, shortcuts and click behaviour of the roles are platform
// dependent; these snapshots record the Linux ones.

func TestHeadlessMgrRoleTreesLinux(t *testing.T) {
	newHarness(t)
	trees := map[string][]menuNode{}
	for role := NoRole; role <= Help; role++ {
		menu := NewMenu()
		menu.AddRole(role)
		trees[mgrRoleNames[role]] = describeMenu(menu)
	}
	assertSnapshot(t, "manager/role_trees_linux", trees)
}
