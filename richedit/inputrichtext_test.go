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
package richedit

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInputRichText_DrawInvalidUTF8(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	err := RichEditFactory{}.InputRichText("x", "").WithMentionFeed("@", 0, "Jos\xe9").Draw(w, r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), "\"Jos\ufffd\"") {
		t.Errorf("mention not found: %s", w.Body.String())
	}
}
