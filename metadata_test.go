// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestRecipe(t *testing.T) {
	root := fstest.MapFS{"packages/test/PKGBUILD": {Data: []byte("pkgname=test")}}
	meta := fstest.MapFS{"packages/test/.SRCINFO": {Data: []byte(`pkgbase = test
	pkgver = 1.2
	pkgrel = 3
	pkgdesc = <script>alert(1)</script>
	arch = x86_64
	source_x86_64 = https://github.com/example/test/releases/download/v1.2/test.tar.gz
	sha256sums_x86_64 = abc
pkgname = test
pkgname = test-extra
	pkgdesc = extra
`)}}
	files, err := generate(root, meta, templates, testSite())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"packages/test/index.html", "packages/test/1.2-3/index.html", "packages/test-extra/1.2-3/index.html"} {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	for name, content := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		for _, want := range []string{
			`href="https://github.com/arran4/arch-site-action"`,
			`href="https://github.com/arran4/arch-site-action#quick-start"`,
			`href="https://github.com/example/packages/tree/abc"`,
		} {
			if !strings.Contains(string(content), want) {
				t.Errorf("%s: missing footer link %s", name, want)
			}
		}
	}
	page := string(files["packages/test/1.2-3/index.html"])
	if strings.Contains(page, "<script>alert(1)</script>") || !strings.Contains(page, "sha256sums_x86_64") || !strings.Contains(page, "https://github.com/example/test") {
		t.Fatal("incorrect render")
	}
}

func TestMissingMetadata(t *testing.T) {
	root := fstest.MapFS{"PKGBUILD": {Data: []byte("pkgname=test")}}
	if _, err := generate(root, fstest.MapFS{}, templates, testSite()); err == nil {
		t.Fatal("missing SRCINFO was silently ignored")
	}
}
