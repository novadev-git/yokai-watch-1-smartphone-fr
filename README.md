# Yo-kai Watch 1 smartphone : traduction française (Android)

Traduction amateur, gratuite et non officielle de la version smartphone japonaise de Yo-kai Watch 1.
Ce projet n'est lié ni à LEVEL-5 ni à Nintendo.

**Le jeu n'est pas fourni.** Il te faut ta propre copie japonaise du jeu (l'APK d'origine, version 1.0.05). Le programme
ci-dessous y ajoute la traduction et crée l'APK français. Ne demande pas l'APK ici.

## Installation

Il te faut un ordinateur (Windows, Mac ou Linux), 2,2 Go libres dessus et un téléphone Android 64 bits (arm64).

1. Télécharge le programme pour ton ordinateur dans les [Releases](../../releases/latest) :
   - Windows : `yokai-watch-1-fr-windows.exe`
   - Linux : `yokai-watch-1-fr-linux`
   - Mac récent (puce Apple) : `yokai-watch-1-fr-mac-apple-silicon`, Mac Intel : `yokai-watch-1-fr-mac-intel`
2. **Windows** : fais glisser l'APK japonais sur le fichier `.exe`. Si Windows affiche « Windows a protégé votre
   ordinateur », c'est parce que le programme n'est pas signé : « Informations complémentaires », puis « Exécuter quand même ».
   **Mac / Linux** : dans un terminal, `chmod +x` sur le programme, puis lance-le avec l'APK en argument
   (`./yokai-watch-1-fr-linux jeu.apk`).
3. Attends la fin. Le fichier `yokai-watch-1-fr.apk` apparaît à côté de ton APK japonais.
4. Copie-le sur ton téléphone (câble USB, par exemple).
5. **Si le jeu japonais est déjà installé, il faut le désinstaller avant : ta sauvegarde sera perdue.**
   Android refuse de remplacer une application par une autre dont la signature est différente.
6. Ouvre `yokai-watch-1-fr.apk` sur le téléphone, autorise l'installation depuis cette source, et installe.

Pour les versions suivantes de la traduction, installe simplement par-dessus : la sauvegarde est conservée.

## Problèmes fréquents

- **« Ce n'est pas le bon jeu d'origine »** : ton APK est d'une autre version ou a été modifié. Il faut la version japonaise 1.0.05.
  Si ton jeu est en plusieurs fichiers `.apk`, donne-les tous au programme. Un `.xapk` fonctionne aussi.
- **« Application non installée »** : la version japonaise est encore installée, ou il manque de la place sur le téléphone.

## Contenu de la version 1.3

- Dialogues, menus, images et tutoriels en français.
- Les mots de passe français officiels au bureau de poste (52 Yo-criminels et 45 codes promotionnels).
- Un menu hors-ligne optionnel dans les Paramètres, avec quelques options de confort.
- Il reste quelques petits textes japonais dans des images.

## Pour les curieux

`patcher/` est le programme (Go), `creer_patch/` et `make_reference.py` fabriquent le patch, `format.md` décrit son format.
Le fichier de données `patcher/data/patch.bin` n'est pas dans le dépôt : il est inclus dans les programmes des Releases.
Le résultat est toujours vérifié par son empreinte SHA-256.

La licence MIT couvre le code de ce dépôt. Yo-kai Watch, ses textes et ses images appartiennent à leurs propriétaires.
Le programme utilise la bibliothèque `github.com/klauspost/compress` (licences BSD-3-Clause, Apache-2.0 et MIT).
