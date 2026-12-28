/*
Copyright (c) 2023-2026 Microbus LLC and various contributors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package maps

import "testing"

// TestIndex asserts the embedded documents parse, which init would otherwise panic on, and name their features.
func TestIndex(t *testing.T) {
	cases := []struct {
		name     string
		fc       *indexedFC
		features int
		named    string
	}{
		{"world", world, 217, "France"},
		{"us", us, 52, "California"},
	}
	for _, tc := range cases {
		if len(tc.fc.features) != tc.features {
			t.Errorf("%s has %d features, want %d", tc.name, len(tc.fc.features), tc.features)
		}
		found := false
		for _, f := range tc.fc.features {
			found = found || f.name == tc.named
		}
		if !found {
			t.Errorf("%s has no feature named %s", tc.name, tc.named)
		}
	}
}
