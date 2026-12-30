# MK-Type-Auto - Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
"""Build words.tsv: OpenSubtitles frequencies (FrequencyWords) validated against the hazm lexicon."""
import re, sys
freq_path, words_path, verbs_path, out = sys.argv[1:5]
Z = "\u200c"
def norm(w):
    w = w.replace("ي", "ی").replace("ك", "ک").replace("ۀ", "ه").replace("ة", "ه")
    w = re.sub("[\u064b-\u065f\u0670\u0640]", "", w)
    return w.strip(Z)
valid = re.compile("^[آابپتثجچحخدذرزژسشصضطظعغفقکگلمنوهیئؤأء\u200c]+$")
lex = {norm(l.split("\t")[0]) for l in open(words_path, encoding="utf-8")}
# conjugated verb forms
ends_present = ["م", "ی", "د", "یم", "ید", "ند"]
ends_past = ["م", "ی", "", "یم", "ید", "ند"]
forms = set()
for line in open(verbs_path, encoding="utf-8"):
    if "#" not in line: continue
    past, pres = (norm(x) for x in line.strip().split("#")[:2])
    y = pres + ("ی" if pres.endswith(("ا", "و")) else "")
    for p in ["", "می", "نمی", "ب", "ن"]:
        for e in ends_present: forms.add(p + y + e)
    for p in ["", "می", "نمی", "ن"]:
        for e in ends_past: forms.add(p + past + e)
    forms |= {past + "ن", past + "ه", "ن" + past + "ه", "ب" + pres, "ن" + pres}
suffixes = ["ها", "های", "هایی", "هایم", "هایت", "هایش", "هایمان", "هایتان", "هایشان", "تر", "ترین", "ی", "یی", "ای",
            "م", "ت", "ش", "مان", "تان", "شان", "ام", "ات", "اش", "ان", "یم", "ید", "ند", "ست"]
def known(w):
    bare = w.replace(Z, "")
    if w in lex or bare in forms: return True
    for s in suffixes:
        if bare.endswith(s) and len(bare) - len(s) >= 2:
            stem = bare[:-len(s)]
            if stem in lex: return True
    return False
blocked = set("کس کیر کون جنده گاییدم گاییدن کسکش کونی جاکش مادرجنده حرومزاده کیرم کست کسخل".split())
res = {}
for line in open(freq_path, encoding="utf-8"):
    p = line.split()
    if len(p) != 2: continue
    w, c = norm(p[0]), int(p[1])
    if c < 3 or len(w) < 2 or len(w) > 24 or not valid.match(w) or w in blocked: continue
    if not known(w): continue
    res[w] = res.get(w, 0) + c
# half-space: میکنم -> می‌کنم , کتابها -> کتاب‌ها
colloquial = set("میشه میشم میشی میشیم میشن میگم میگی میگه میگن میرم میری میره میریم میرن میدم میده میدی میخوام میخوای میخواد میخوایم میخوان میتونم میتونی میتونه میتونیم میدونم میدونی میدونه میدونیم میاد میام میای میان نمیشه نمیخوام نمیخوای نمیتونم نمیتونی نمیدونم".split())
def pretty(w):
    if Z in w or w in lex: return w
    for p in ("نمی", "می"):
        if w.startswith(p) and len(w) > len(p) + 1 and (w in forms or w in colloquial): return p + Z + w[len(p):]
    for s in ("هایشان", "هایتان", "هایمان", "هایش", "هایت", "هایم", "هایی", "های", "ها"):
        if w.endswith(s) and len(w) - len(s) >= 2 and w[:-len(s)] in lex: return w[:-len(s)] + Z + s
    return w
merged = {}
for w, c in res.items():
    k = pretty(w); merged[k] = merged.get(k, 0) + c
res = merged
for w in ("می", "نمی"): res.pop(w, None)
# join spaceless spellings with their half-space form (میشه -> می‌شه)
for w in [w for w in res if Z in w]:
    bare = w.replace(Z, "")
    if bare in res and bare not in lex: res[w] += res.pop(bare)
# common lexicon words that subtitles lack
for w in lex:
    if valid.match(w) and 2 <= len(w) <= 24 and w not in res and w not in blocked: res[w] = 1
with open(out, "w", encoding="utf-8") as f:
    for w, c in sorted(res.items(), key=lambda x: (-x[1], x[0])):
        f.write(f"{w}\t{c}\n")
print(len(res), "words;", sum(1 for c in res.values() if c > 1), "with real frequency")
