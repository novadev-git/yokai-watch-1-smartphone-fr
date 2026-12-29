patch.bin = u32 LE (taille de l'en-tête) + en-tête JSON compressé zstd + littéraux compressés zstd + deltas zstd (un par fichier modifié).
L'en-tête liste, dans l'ordre du fichier final, des opérations :
L n : n octets littéraux (en-têtes ZIP, signature) ; C : fichier d'origine tel quel ; D n : delta zstd de n octets sur le fichier d'origine.
