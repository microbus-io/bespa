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
package form

import (
	"net/http/httptest"
	"regexp"
	"slices"
	"testing"
)

// TestInputTimeZone_RegionOrder asserts that the city dropdowns are drawn in the order of the region dropdown.
func TestInputTimeZone_RegionOrder(t *testing.T) {
	w := httptest.NewRecorder()
	err := FormFactory{}.InputTimeZone("tz", "").WithRequired(true).Draw(w, httptest.NewRequest("GET", "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	find := func(expr string) (found []string) {
		for _, m := range regexp.MustCompile(expr).FindAllStringSubmatch(body, -1) {
			found = append(found, m[1])
		}
		return found
	}
	regions := find(`data-region="([^"]*)"`)
	options := find(`<option[^>]* value="([^"]*)"`)
	if len(regions) < 2 || len(options) < len(regions) {
		t.Fatalf("got %d regions and %d options", len(regions), len(options))
	}
	// The options of the region dropdown come first
	if !slices.Equal(regions, options[:len(regions)]) {
		t.Errorf("regions drawn as %v, want %v", regions, options[:len(regions)])
	}
}
