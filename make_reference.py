#!/usr/bin/env python3
"""APK de référence du patch : mêmes contenus que la v1.3, mais toutes les entrées STOCKÉES (sans compression).
Ainsi le résultat ne dépend pas de la compression de l'APK d'origine de chacun. Ensuite : zipalign + apksigner."""
import sys, zipfile, shutil
src, dst = sys.argv[1:3]
with zipfile.ZipFile(src) as a, zipfile.ZipFile(dst, 'w', zipfile.ZIP_STORED) as z:
    for i in a.infolist():
        if i.filename.startswith('META-INF/') and i.filename.rsplit('.', 1)[-1] in ('SF', 'RSA', 'MF'):
            continue
        n = zipfile.ZipInfo(i.filename, (1981, 1, 1, 1, 1, 2)); n.compress_type = zipfile.ZIP_STORED; n.file_size = i.file_size
        with a.open(i) as r, z.open(n, 'w') as w:
            shutil.copyfileobj(r, w, 1 << 20)
