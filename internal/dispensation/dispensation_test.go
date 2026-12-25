package dispensation

import "testing"

func TestIsTeacher(t *testing.T) {
	tests := []struct {
		name  string
		actor Actor
		want  bool
	}{
		{name: "homeroom teacher", actor: Actor{SchoolID: 1, UserID: 2, Roles: []string{"guru"}}, want: true},
		{name: "TU", actor: Actor{SchoolID: 1, UserID: 2, Roles: []string{"tu"}}, want: false},
		{name: "missing school", actor: Actor{UserID: 2, Roles: []string{"guru"}}, want: false},
		{name: "missing user", actor: Actor{SchoolID: 1, Roles: []string{"guru"}}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.actor.isTeacher(); got != tt.want {
				t.Fatalf("isTeacher() = %v, want %v", got, tt.want)
			}
		})
	}
}
