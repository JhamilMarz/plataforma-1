// Avisa si lo que se receta coincide con una alergia registrada. Es una ayuda:
// reconoce medicinas comunes en odontología, no todas, y decide quien atiende.
// Las familias siguen el criterio general de reacción cruzada: betalactámicos y
// antiinflamatorios no esteroideos se revisan juntos.

const FAMILIAS: { nombre: string; medicinas: string[] }[] = [
  { nombre: 'penicilinas y cefalosporinas', medicinas: ['penicilina', 'amoxicilina', 'ampicilina', 'dicloxacilina', 'cloxacilina', 'oxacilina', 'clavulanico', 'clavulanato', 'augmentin', 'sulbactam', 'cefalosporina', 'cefalexina', 'cefadroxilo', 'cefradina', 'cefuroxima', 'cefaclor', 'cefixima', 'ceftriaxona', 'betalactamico'] },
  { nombre: 'antiinflamatorios', medicinas: ['aine', 'antiinflamatorio', 'ibuprofeno', 'naproxeno', 'diclofenaco', 'ketorolaco', 'ketoprofeno', 'dexketoprofeno', 'aspirina', 'acetilsalicilico', 'meloxicam', 'piroxicam', 'nimesulida', 'indometacina', 'flurbiprofeno', 'etoricoxib', 'celecoxib', 'metamizol', 'dipirona'] },
  { nombre: 'sulfas', medicinas: ['sulfa', 'sulfonamida', 'sulfametoxazol', 'cotrimoxazol', 'bactrim', 'sulfadiazina'] },
  { nombre: 'macrólidos', medicinas: ['macrolido', 'azitromicina', 'claritromicina', 'eritromicina', 'espiramicina'] },
  { nombre: 'lincosamidas', medicinas: ['clindamicina', 'lincomicina'] },
  { nombre: 'nitroimidazoles', medicinas: ['metronidazol', 'tinidazol', 'ornidazol', 'secnidazol'] },
  { nombre: 'tetraciclinas', medicinas: ['tetraciclina', 'doxiciclina', 'minociclina'] },
  { nombre: 'quinolonas', medicinas: ['quinolona', 'ciprofloxacino', 'ciprofloxacina', 'levofloxacino', 'levofloxacina', 'moxifloxacino'] },
  { nombre: 'anestésicos locales', medicinas: ['anestesia', 'anestesico', 'lidocaina', 'xilocaina', 'articaina', 'mepivacaina', 'prilocaina', 'bupivacaina'] },
  { nombre: 'opioides', medicinas: ['opioide', 'codeina', 'tramadol', 'morfina', 'oxicodona'] },
  { nombre: 'paracetamol', medicinas: ['paracetamol', 'acetaminofen'] },
]
// Palabras que no nombran una sustancia.
const COMUNES = new Set(['alergia', 'alergias', 'alergico', 'alergica', 'conocida', 'conocidas', 'ninguna', 'ninguno', 'medicamento', 'medicamentos', 'medicina', 'medicinas', 'reaccion', 'reacciones', 'severa', 'grave', 'desde', 'cuando', 'paciente', 'antibiotico', 'antibioticos', 'dolor', 'comida', 'hinchazon'])

const palabras = (t: string) => t.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().match(/[a-z]+/g) ?? []
const singular = (p: string) => p.replace(/s$/, '')

export interface Coincidencia { escrito: string; alergia: string; familia: string }

/** Cada medicina escrita que coincide con una alergia, una vez. */
export function revisarAlergias(escrito: string, alergias: string): Coincidencia[] {
  const registradas = palabras(alergias).filter((p) => p.length > 3 && !COMUNES.has(p)).map(singular)
  if (registradas.length === 0) return []
  const r = new Map<string, Coincidencia>()
  for (const p of palabras(escrito).map(singular)) {
    if (p.length < 4 || COMUNES.has(p) || r.has(p)) continue
    if (registradas.includes(p)) r.set(p, { escrito: p, alergia: p, familia: '' })
    else {
      const f = FAMILIAS.find((x) => x.medicinas.includes(p))
      const alergia = f && registradas.find((a) => f.medicinas.includes(a))
      if (alergia) r.set(p, { escrito: p, alergia, familia: f.nombre })
    }
  }
  return [...r.values()]
}
export const explicar = (c: Coincidencia) => (c.familia ? `«${c.escrito}» es de la familia de «${c.alergia}» (${c.familia})` : `«${c.escrito}» figura entre sus alergias`)
