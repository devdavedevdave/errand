package launchd

import "testing"

func TestInitConfigIfNeededFailure(t *testing.T) {
	tests := []struct {
		name string
		// setup puts something in dir that makes createNewConfig fail.
		setup func(t *testing.T, dir string)
	}{
		{
			name: "jobs",
			jobs: Jobs{

			}
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plist := Convert(test);

			plist.list
		})
	}
}
