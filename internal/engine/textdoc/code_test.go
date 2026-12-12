package textdoc

import (
	"slices"
	"strings"
	"testing"
)

func TestCodeOutline(t *testing.T) {
	type sym = CodeSymbol
	for _, tc := range []struct {
		lang string
		src  string
		want []sym
	}{
		{"Go", "package code\nfunc First() {}\ntype Item struct{}\nfunc (v *Item) Run() {}\ntype API interface{}\n/*\nfunc Hidden()\n*/", []sym{{"First", 1}, {"Item", 2}, {"Run", 3}, {"API", 4}}},
		{"Python", "#!/usr/bin/env python3\nclass Task:\n    async def run(self):\n        pass\n\"\"\"\ndef hidden():\n\"\"\"", []sym{{"Task", 1}, {"run", 2}}},
		{"TypeScript", "export interface API {}\nexport abstract class Page {\n  render() { return 1 }\n}\nexport async function open<T>() {}\nconst size = (x: number) => x\nif (size(1)) {}", []sym{{"API", 0}, {"Page", 1}, {"render", 2}, {"open", 4}, {"size", 5}}},
		{"JavaScript", "export default function* walk() {}\nexport class Page {}", []sym{{"walk", 0}, {"Page", 1}}},
		{"Rust", "pub struct Item {}\npub trait Load {}\npub(crate) async fn read() {}\nenum Mode {}", []sym{{"Item", 0}, {"Load", 1}, {"read", 2}, {"Mode", 3}}},
		{"SQL", "-- CREATE TABLE ignored\nCrEaTe TeMpOrArY TaBlE IF NOT EXISTS \"order items\" (id INT);\ncreate table app.users(id int);", []sym{{"order items", 1}, {"app.users", 2}}},
		{"YAML", "# ignored: comment\nroot:\n  nested: true\n- list: item\n\"release name\": latest\nurl: https://example.test/", []sym{{"root", 1}, {"release name", 4}, {"url", 5}}},
		{"Makefile", "CC := cc\n.PHONY: build\nbuild test: shared\n\t@echo recipe: ignored\nclean::\n", []sym{{"build", 2}, {"test", 2}, {"clean", 4}}},
		{"C", "typedef struct Entry {\nint *lookup(int id);\nreturn lookup(2);", []sym{{"Entry", 0}, {"lookup", 1}}},
		{"C++", "class Page {};\nstd::string Page::title() const {\n  if (ready()) {\n", []sym{{"Page", 0}, {"title", 1}}},
		{"Java", "public interface API {}\npublic class Main {\n  public static void run() {}", []sym{{"API", 0}, {"Main", 1}, {"run", 2}}},
		{"Kotlin", "data class Item(val id: Int)\nprivate suspend fun load() {}", []sym{{"Item", 0}, {"load", 1}}},
		{"Swift", "struct Row {\n  private func show() {}\n}\nprotocol API {}", []sym{{"Row", 0}, {"show", 1}, {"API", 3}}},
		{"Shell", "#!/bin/bash\nfunction start {\n}\nfinish() { :; }", []sym{{"start", 1}, {"finish", 3}}},
		{"Markdown", "# Welcome\nbody\n### Details", []sym{{"Welcome", 0}, {"Details", 2}}},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			lines := strings.Split(tc.src, "\n")
			got := CodeOutline(tc.lang, len(lines), func(i int) string { return lines[i] })
			if !slices.Equal(got, tc.want) {
				t.Fatalf("outline = %v, want %v", got, tc.want)
			}
		})
	}
}
