package reusable_steps

import (
	"testing"

	"github.com/gemaraproj/go-gemara"

	"github.com/my-github-org/TourPlugin/data"
)

func TestOwnerIsSet(t *testing.T) {
	tests := []struct {
		name string
		p    data.Payload
		want gemara.Result
	}{
		{"set", data.Payload{Owner: "octocat"}, gemara.Passed},
		{"empty", data.Payload{}, gemara.Failed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, _ := OwnerIsSet(tt.p); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
