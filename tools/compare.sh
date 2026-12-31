#!/usr/bin/env bash
# Compares the findings and the fixes of the working tree with those of another commit on real documents.
set -euo pipefail
export LC_ALL=C

base=$(git rev-parse --verify "${1:-origin/main}^{commit}")
corpus_commit=78a6cd19166cf703ffea32d4a9920de7d3eae994
corpus=$PWD/bin/corpus/$corpus_commit
work=$PWD/bin/compare
dictionary=internal/morph/unidic

if [ ! -d "$corpus" ]; then
	rm -rf "$corpus.part"
	git init -q "$corpus.part"
	git -C "$corpus.part" sparse-checkout set content/ja
	git -C "$corpus.part" fetch -q --depth 1 --filter=blob:none https://github.com/kubernetes/website "$corpus_commit"
	git -C "$corpus.part" checkout -q FETCH_HEAD
	mv "$corpus.part" "$corpus"
fi

rm -rf "$work"
mkdir -p "$work/source" "$work/base" "$work/head"
git archive "$base" | tar -x -C "$work/source"
if git diff --quiet "$base" -- internal/morph/build internal/morph/column internal/morph/unidic-requirements.txt; then
	cp -R "$dictionary" "$work/source/$dictionary"
fi
make -s -C "$work/source" build
cp "$work/source/bin/katanuki" "$work/base/katanuki"
cp bin/katanuki "$work/head/katanuki"
cp tools/compare/katanuki.yaml "$work/head/katanuki.yaml"
cp "$work/source/tools/compare/katanuki.yaml" "$work/base/katanuki.yaml" 2>/dev/null || cp tools/compare/katanuki.yaml "$work/base/katanuki.yaml"

run() (
	cd "$work/$1"
	cp -R "$corpus/content/ja" docs
	katanuki() { ./katanuki "$@" || [ $? = 1 ]; }
	katanuki check docs >findings.txt 2>check.log || { cat check.log; exit 1; }
	katanuki fix docs >left.txt 2>fix.log || { cat fix.log; exit 1; }
	katanuki check docs 2>/dev/null | grep ': fix: ' >unsettled.txt || true
)
run base & base_run=$!
run head & head_run=$!
wait "$base_run"
wait "$head_run"

cd "$work"
diff <(sort base/findings.txt) <(sort head/findings.txt) >findings.diff || true
git diff --no-index --no-color base/docs head/docs >fix.diff || true

echo "findings: $(wc -l <base/findings.txt) -> $(wc -l <head/findings.txt)"
awk '
	/^[<>]/ { key = $3 " " $NF; seen[key]; if ($1 == "<") gone[key]++; else new[key]++ }
	END { for (key in seen) printf "  -%-5d +%-5d %s\n", gone[key], new[key], key }
' findings.diff | sort -k3
echo "lines that fix writes differently: $(grep -c '^+[^+]' fix.diff || true)"
echo "fixes left after fix: $(wc -l <head/unsettled.txt)"
echo "see bin/compare/findings.diff and bin/compare/fix.diff"
