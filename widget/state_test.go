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
package widget

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestState_MarshalJSONEscapesForHTML(t *testing.T) {
	s := State{}
	s.Set("name", "</div><script>alert(1)</script>&amp;\u2028\u2029")
	s.Set("_hidden", "x")
	s.Set("_back", "/home")
	want := `{"_back":"/home","name":"\u003c/div\u003e\u003cscript\u003ealert(1)\u003c/script\u003e\u0026amp;\u2028\u2029"}`

	b, err := s.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != want {
		t.Errorf("MarshalJSON = %s, want %s", b, want)
	}
}

func TestState_MarshalJSONReplacesInvalidUTF8(t *testing.T) {
	// Both keys turn into U+FFFD
	s := State{}
	s.Set("\xfe", "a\xffb")
	s.Set("\xff", "ok")

	b, err := s.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"\ufffd\":\"a\ufffdb\",\"\ufffd\":\"ok\"}"
	if string(b) != want {
		t.Errorf("MarshalJSON = %s, want %s", b, want)
	}
}

// TestPage_DrawState asserts that a page draws the state of the request escaped, and that invalid UTF-8 in it
// does not fail the page.
func TestPage_DrawState(t *testing.T) {
	for _, method := range []string{"GET", "POST"} {
		r := httptest.NewRequest(method, "/?q=%3Cscript%3Ealert(1)%3C/script%3E&bad=%ff&%fe=x", nil)
		if method == "POST" {
			r.Header.Set("Bespa-Fetch", "1")
			r.URL.RawQuery += "&_changed=q"
		}
		w := httptest.NewRecorder()
		if err := (WidgetFactory{}).Page().Draw(w, r); err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		body := w.Body.String()
		if strings.Contains(body, "<script>alert(1)") {
			t.Errorf("%s: state is not escaped: %s", method, body)
		}
		if !strings.Contains(body, `"q":"\u003cscript\u003ealert(1)\u003c/script\u003e"`) {
			t.Errorf("%s: escaped state not found: %s", method, body)
		}
	}
}
