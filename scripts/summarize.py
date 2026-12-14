import glob, os, re, statistics, sys

ROOT = sys.argv[1] if len(sys.argv) > 1 else "results"
LABELS = {
    "00-baseline": "0. Исходная версия",
    "01-parallel-rows": "1. Пул воркеров по строкам",
    "02-direct-pix": "2. Прямой доступ к пикселям",
    "03-separable": "3. Разделимое ядро",
}
line = re.compile(r"^(Benchmark\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op(?:.*?(\d+) B/op\s+(\d+) allocs/op)?")

data = {}
for d in sorted(glob.glob(os.path.join(ROOT, "*/"))):
    stage = os.path.basename(d.rstrip("/"))
    for f in glob.glob(os.path.join(d, "bench*.txt")):
        for l in open(f):
            m = line.match(l)
            if not m:
                continue
            e = data.setdefault(stage, {}).setdefault(m.group(1), {"ns": [], "b": [], "a": []})
            e["ns"].append(float(m.group(2)))
            if m.group(3):
                e["b"].append(int(m.group(3))); e["a"].append(int(m.group(4)))

stages = [s for s in sorted(data)]
benches = sorted({b for s in data.values() for b in s},
                 key=lambda n: (int(re.search(r"n=(\d+)", n).group(1)), int(re.search(r"k=(\d+)", n).group(1))))
med = lambda xs: statistics.median(xs)
base = stages[0]

out = ["# Результаты замеров BlurFilter\n"]
out.append("Время одного вызова `Execute` (медиана по запускам), мс. В скобках - ускорение относительно исходной версии.\n")
hdr = "| Этап | " + " | ".join(b.replace("BenchmarkBlurLarge/", "").replace("BenchmarkBlur/", "") for b in benches) + " |"
out += [hdr, "|" + "---|" * (len(benches) + 1)]
for s in stages:
    row = [LABELS.get(s, s)]
    for b in benches:
        e = data[s].get(b)
        if not e:
            row.append("-"); continue
        ms = med(e["ns"]) / 1e6
        sp = med(data[base][b]["ns"]) / med(e["ns"]) if b in data[base] else 1
        row.append(f"{ms:,.1f} ({sp:.1f}×)" if s != base else f"{ms:,.1f}")
    out.append("| " + " | ".join(row) + " |")

out.append("\n## Ускорение относительно предыдущего этапа\n")
out += [hdr, "|" + "---|" * (len(benches) + 1)]
for i, s in enumerate(stages[1:], 1):
    row = [LABELS.get(s, s)]
    for b in benches:
        p, c = data[stages[i-1]].get(b), data[s].get(b)
        row.append(f"{med(p['ns'])/med(c['ns']):.1f}×" if p and c else "-")
    out.append("| " + " | ".join(row) + " |")

out.append("\n## Память: выделено за один вызов (МБ) / число аллокаций\n")
out += [hdr, "|" + "---|" * (len(benches) + 1)]
for s in stages:
    row = [LABELS.get(s, s)]
    for b in benches:
        e = data[s].get(b)
        row.append(f"{med(e['b'])/1e6:,.1f} МБ / {med(e['a']):,.0f}" if e and e["b"] else "-")
    out.append("| " + " | ".join(row) + " |")

open(os.path.join(ROOT, "summary.md"), "w", encoding="utf-8").write("\n".join(out) + "\n")
print("\n".join(out))
