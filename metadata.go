// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const kind = "Arch"

type values map[string][]string

func first(v values, k string) string {
	if len(v[k]) > 0 {
		return v[k][0]
	}
	return ""
}

func parseSRCINFO(text string) ([]values, error) {
	base := values{}
	var list []values
	cur := base
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 4096), 1024*1024)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" {
			return nil, fmt.Errorf("invalid SRCINFO line %q", l)
		}
		if k == "pkgname" {
			cur = values{}
			list = append(list, cur)
		}
		cur[k] = append(cur[k], v)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("missing pkgname")
	}
	for _, p := range list {
		for k, v := range base {
			if _, ok := p[k]; !ok {
				p[k] = v
			}
		}
	}
	return list, nil
}

func setup(s Site) string {
	return "sudo pacman -S --needed base-devel git\n" + "git clone " + quoteShell(s.Clone)
}

func load(root, meta fs.FS, s Site) ([]Package, error) {
	var out []Package
	err := walk(root, func(n string) bool { return n == "PKGBUILD" }, func(recipe string) error {
		dir := path.Dir(recipe)
		b, err := fs.ReadFile(meta, path.Join(dir, ".SRCINFO"))
		if err != nil {
			return fmt.Errorf("%s: %w", recipe, err)
		}
		list, err := parseSRCINFO(string(b))
		if err != nil {
			return fmt.Errorf("%s: %w", recipe, err)
		}
		for _, v := range list {
			ver := first(v, "pkgver")
			if ver == "" {
				return fmt.Errorf("%s: missing pkgver", recipe)
			}
			if r := first(v, "pkgrel"); r != "" {
				ver += "-" + r
			}
			if epoch := first(v, "epoch"); epoch != "" && epoch != "0" {
				ver = epoch + ":" + ver
			}
			p := Package{
				Name: first(v, "pkgname"), Version: ver, Description: first(v, "pkgdesc"),
				Homepage: first(v, "url"), Recipe: recipe, Directory: dir,
			}
			p.Install = "git clone " + quoteShell(s.Clone) + "\ncd " + quoteShell(path.Join(path.Base(s.Repository), dir)) + "\nless PKGBUILD\nmakepkg -si"
			p.Update = "git pull --ff-only\nmakepkg -si"
			p.Remove = "sudo pacman -R -- " + quoteShell(p.Name)
			for _, k := range []string{"pkgbase", "arch", "license", "depends", "makedepends", "checkdepends", "optdepends", "provides", "conflicts", "replaces"} {
				for _, x := range v[k] {
					add(&p, k, x)
				}
			}
			for _, a := range append([]string{""}, v["arch"]...) {
				suffix := ""
				if a != "" {
					suffix = "_" + a
				}
				for _, k := range []string{"source", "md5sums", "sha1sums", "sha224sums", "sha256sums", "sha384sums", "sha512sums", "b2sums", "validpgpkeys", "depends", "makedepends", "checkdepends", "optdepends"} {
					if suffix == "" && strings.HasSuffix(k, "depends") {
						continue
					}
					for _, x := range v[k+suffix] {
						add(&p, k+suffix, x)
						if k == "source" && p.Source == "" {
							_, u, ok := strings.Cut(x, "::")
							if !ok {
								u = x
							}
							p.Source = upstream(u)
						}
					}
				}
			}
			out = append(out, p)
		}
		return nil
	})
	return out, err
}
