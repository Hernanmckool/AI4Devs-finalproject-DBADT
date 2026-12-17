# Fuentes tipográficas (D-EF-08, SPEC-EF-03 §2.2)

Se sirven desde el propio sitio con `next/font/local`: el build no descarga nada de internet y no hay dependencias npm de fuentes.

| Archivo | Familia | Procedencia | Licencia | SHA-256 |
|---|---|---|---|---|
| `InterVariable.woff2` | Inter 4.1, variable (`opsz`, `wght` 100–900) | Repositorio oficial [`rsms/inter`](https://github.com/rsms/inter), etiqueta `v4.1`, `docs/font-files/InterVariable.woff2` | SIL OFL 1.1 ([`Inter-OFL.txt`](Inter-OFL.txt)) | `693b77d4f32ee9b8bfc995589b5fad5e99adf2832738661f5402f9978429a8e3` |
| `BricolageGrotesque-latin.woff2` | Bricolage Grotesque, variable (`opsz` 12–96, `wdth` 75–100, `wght` 200–800), subconjunto latino | Proyecto oficial [`ateliertriay/bricolage`](https://github.com/ateliertriay/bricolage). Ese repositorio publica solo TTF y se distribuye a través de Google Fonts; este WOFF2 es el que sirve Google Fonts (versión `v10`, subconjunto `latin`), sin modificar | SIL OFL 1.1 ([`BricolageGrotesque-OFL.txt`](BricolageGrotesque-OFL.txt)); no declara nombres reservados | `9fee080fcc2d2e0ea8c7ce2a58abaa8ba1f40c6e603643327cd5eb6f07db06a8` |

Descargadas el 2026-12-17. El subconjunto latino (U+0000–00FF y signos comunes) cubre el español; un carácter fuera de él se muestra con la fuente de respaldo del sistema.
