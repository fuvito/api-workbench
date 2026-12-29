package scenario

import "testing"

func TestNameFilter(t *testing.T) {
	cases := []struct {
		patterns []string
		want     bool
	}{
		{nil, true},
		{[]string{"login-admin"}, true},
		{[]string{"LOGIN*"}, true},
		{[]string{"login-?dmin"}, true},
		{[]string{"*as an admin"}, true},
		{[]string{"nothing", "login*"}, true},
		{[]string{"login"}, false},
		{[]string{"login.admin"}, false},
		{[]string{"[l]ogin*"}, false},
		{[]string{""}, false},
	}
	for _, c := range cases {
		if got := NewNameFilter(c.patterns).Matches("dir/login-admin.yaml", "Sign in / as an admin"); got != c.want {
			t.Errorf("%q: got %v, want %v", c.patterns, got, c.want)
		}
	}
}
