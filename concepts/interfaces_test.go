package conceptsprac

/// test files should end with _test.go
// run go tests with go test -v or go test -v <filename>
//
import (
	"testing"
)

func TestOperateVehicle(t *testing.T) {

	t.Run("OperateVehicle", func(t *testing.T) {

		t.Run("Should stop vehicle iginition and update state", func(t *testing.T) {

			ferrari := Car{
				model:      "Ferrari",
				horespower: 1200,
				state:      1,
			}

			OperateVehicle(&ferrari)
			ferrari.state = 2
			expected := 0

			if ferrari.state != expected {
				t.Fatalf("Expected vehicle state 0, got : %d", ferrari.state)
			}

		})
	})
}
