package verifiedpermissions

import "testing"

func FuzzConfig(f *testing.F) {
	f.Add("default")
	f.Add("")
	f.Fuzz(func(t *testing.T, name string) {
		if err := (Config{Instance: name}).Validate(); (err != nil) != (name == "") {
			t.Fatalf("unexpected validation result: %v", err)
		}
	})
}
