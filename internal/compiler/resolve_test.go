// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MiloCasagrande/verba/internal/compiler"
	"github.com/MiloCasagrande/verba/internal/po"
	verba "github.com/MiloCasagrande/verba/runtime/go"
)

// compileAndLoad compiles a catalog and loads it with the Go runtime.
func compileAndLoad(t *testing.T, cat *po.Catalog) *verba.Catalog {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out.smo")
	if err := compiler.NewCompiler("en").CompileCatalog(cat, out); err != nil {
		t.Fatalf("CompileCatalog: %v", err)
	}
	loaded, err := verba.LoadFile(out)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	return loaded
}

func catalog(t *testing.T, src string) *po.Catalog {
	t.Helper()
	cat, err := po.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func TestLargeCatalogResolvesEveryMessage(t *testing.T) {
	// Catalogs beyond 64 KiB used to wrap 16-bit offsets and return garbage.
	var entries []*po.Entry
	for i := 0; i < 5000; i++ {
		entries = append(entries, &po.Entry{
			MsgID:  fmt.Sprintf("key_%d", i),
			MsgStr: fmt.Sprintf("Translation number %d for {name}, padded %s", i, strings.Repeat("x", 30)),
		})
	}
	cat := compileAndLoad(t, &po.Catalog{Entries: entries})

	for i := 0; i < 5000; i++ {
		want := fmt.Sprintf("Translation number %d for Ada, padded %s", i, strings.Repeat("x", 30))
		if got := cat.T(fmt.Sprintf("key_%d", i), verba.Args{"name": "Ada"}); got != want {
			t.Fatalf("key_%d = %q, want %q", i, got, want)
		}
	}
}

func TestNamedVariablesKeepTheirPlace(t *testing.T) {
	cat := compileAndLoad(t, catalog(t, `
msgid "greet"
msgstr "Hello {name}, you have {count} messages"

msgid "{count} files in {dir}"
msgstr "In {dir}: {count} files"

msgid "missing"
msgstr "Hi {who}"
`))
	args := verba.Args{"name": "Alice", "count": 5, "dir": "/tmp"}
	cases := map[string]string{
		"greet":                  "Hello Alice, you have 5 messages",
		"{count} files in {dir}": "In /tmp: 5 files",
		"missing":                "Hi {who}",
	}
	for id, want := range cases {
		if got := cat.T(id, args); got != want {
			t.Errorf("T(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestUnmatchedBraceIsLiteral(t *testing.T) {
	cat := compileAndLoad(t, catalog(t, "msgid \"press\"\nmsgstr \"Press { to open\"\n"))
	if got := cat.T("press"); got != "Press { to open" {
		t.Errorf("T(press) = %q", got)
	}
}

func TestGettextPluralsFollowPluralForms(t *testing.T) {
	cat := compileAndLoad(t, catalog(t, `msgid ""
msgstr ""
"Language: ru\n"
"Plural-Forms: nplurals=3; plural=(n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);\n"

msgid "{count} file"
msgid_plural "{count} files"
msgstr[0] "{count} файл"
msgstr[1] "{count} файла"
msgstr[2] "{count} файлов"
`))
	for n, want := range map[int]string{1: "1 файл", 3: "3 файла", 5: "5 файлов", 11: "11 файлов", 21: "21 файл", 22: "22 файла"} {
		if got := cat.T("{count} file", verba.Args{"count": n}); got != want {
			t.Errorf("ru %d = %q, want %q", n, got, want)
		}
	}
}

func TestMatchExactKeysAndCategories(t *testing.T) {
	cat := compileAndLoad(t, catalog(t, `msgid ""
msgstr ""
"Language: pl\n"

#, mf2-format
msgid "files"
msgstr ""
".match $count\n"
"0 {{No files}}\n"
"one {{{$count} plik}}\n"
"few {{{$count} pliki}}\n"
"many {{{$count} plików}}\n"
"* {{{$count :number} pliku}}"
`))
	for n, want := range map[string]string{"0": "No files", "1": "1 plik", "3": "3 pliki", "5": "5 plików", "22": "22 pliki", "1.5": "1.5 pliku"} {
		if got := cat.T("files", verba.Args{"count": n}); got != want {
			t.Errorf("pl %s = %q, want %q", n, got, want)
		}
	}
}

func TestMatchPatternEndingInPlaceholder(t *testing.T) {
	cat := compileAndLoad(t, catalog(t, "#, mf2-format\nmsgid \"n\"\nmsgstr \".match $count\\none {{one}}\\n* {{items: {$count}}}\"\n"))
	if got := cat.T("n", verba.Args{"count": 4}); got != "items: 4" {
		t.Errorf("T(n) = %q, want %q", got, "items: 4")
	}
}

func TestLongLocaleIDsAreKept(t *testing.T) {
	cat := compileAndLoad(t, catalog(t, "msgid \"\"\nmsgstr \"\"\n\"Language: zh_Hant_TW\\n\"\n\nmsgid \"a\"\nmsgstr \"甲\"\n"))
	if got := cat.T("a", verba.Locale("zh_Hant_TW")); got != "甲" {
		t.Errorf("T(a) = %q", got)
	}

	tooLong := filepath.Join(t.TempDir(), "x.smo")
	if err := compiler.NewCompiler("ca_ES_valencia_xyz").CompileEntries(nil, tooLong); err == nil {
		t.Error("compiling a locale longer than 16 bytes succeeded, want error")
	}
}

func TestInvalidMatchMessagesAreRejected(t *testing.T) {
	for name, msg := range map[string]string{
		"two selectors": ".match $count $gender\none masculine {{a}}\n* * {{b}}",
		"unknown key":   ".match $count\nlots {{a}}\n* {{b}}",
		"no default":    ".match $count\none {{a}}",
	} {
		entries := []po.Entry{{MsgID: "m", MsgStr: msg}}
		err := compiler.NewCompiler("en").CompileEntries(entries, filepath.Join(t.TempDir(), "x.smo"))
		if err == nil {
			t.Errorf("%s: compiled, want error", name)
		}
	}
}
