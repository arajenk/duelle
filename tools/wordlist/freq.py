# dumps wordfreq zipf scores for every 4 and 5 letter ENABLE word.
# 4 letter words are only there so main.go can spot simple plurals.
# needs wordfreq (pip install wordfreq, ideally in a venv). only rerun to rebuild freq.tsv.
# usage: python freq.py enable1.txt > freq.tsv
import re
import sys

from wordfreq import zipf_frequency

with open(sys.argv[1]) as f:
    for line in f:
        w = line.strip().lower()
        if re.fullmatch(r"[a-z]{4,5}", w):
            print(f"{w}\t{zipf_frequency(w, 'en'):.2f}")
