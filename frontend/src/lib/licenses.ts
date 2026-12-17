// Enlace oficial de una licencia Creative Commons a partir de su nombre corto, tal como
// lo devuelve la API en `license` (D-EF-12). Una licencia desconocida no se enlaza: se
// muestra su nombre sin inventar un destino.
const CC = /^CC (BY(?:-SA|-ND|-NC|-NC-SA|-NC-ND)?) (\d\.\d)$/i;

export function licenseUrl(license: string | null): string | null {
  if (!license) return null;
  const name = license.trim();
  if (/^CC0 1\.0$/i.test(name)) return "https://creativecommons.org/publicdomain/zero/1.0/";
  const m = CC.exec(name);
  if (!m) return null;
  return `https://creativecommons.org/licenses/${m[1].toLowerCase()}/${m[2]}/`;
}
