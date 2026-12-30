// Dibujos propios de los dientes, en un cuadro de 40 por 64. Están con la corona
// arriba, como los de abajo; los de arriba se muestran dados vuelta.
export interface Diente { corona: string; raiz: string; conducto: string }

const incisivo: Diente = { corona: 'M11 3Q20 1 29 3L28 16Q27 25 25 28H15Q13 25 12 16Z', raiz: 'M15 28H25Q24 48 20 61Q16 48 15 28Z', conducto: 'M20 18V56' }
const canino: Diente = { corona: 'M20 1Q27 7 29 13Q28 23 25 28H15Q12 23 11 13Q13 7 20 1Z', raiz: 'M15 28H25Q25 50 20 63Q15 50 15 28Z', conducto: 'M20 16V58' }
const premolar: Diente = { corona: 'M12 4Q16 1 20 5Q24 1 28 4Q32 14 26 28H14Q8 14 12 4Z', raiz: 'M14 28H26Q25 47 20 60Q15 47 14 28Z', conducto: 'M20 17V55' }
const premolarDoble: Diente = { ...premolar, raiz: 'M14 28H26L27 46Q26 56 24 60Q20 51 20 39Q20 51 16 60Q14 56 13 46Z', conducto: 'M17 19L16 54M23 19L24 54' }
const corona = 'M5 5Q9 1 14 4Q20 7 26 4Q31 1 35 5Q38 16 32 28H8Q2 16 5 5Z'
const molarDeAbajo: Diente = { corona, raiz: 'M8 28H32Q35 45 30 60Q24 54 23 39Q20 34 17 39Q16 54 10 60Q5 45 8 28Z', conducto: 'M14 18L11 54M26 18L29 54' }
const molarDeArriba: Diente = { corona, raiz: 'M8 28H32Q37 45 34 58Q28 53 26 41Q25 53 20 62Q15 53 14 41Q12 53 6 58Q3 45 8 28Z', conducto: 'M12 18L8 52M20 18V56M28 18L32 52' }

export const IMPLANTE = 'M18 28H22L21.5 58L20 61L18.5 58ZM13 34H27M13 40H27M14 46H26M15 52H25'

export const esDeArriba = (pieza: number) => [1, 2, 5, 6].includes(Math.floor(pieza / 10))
export function dibujo(pieza: number): Diente {
  const [cuadrante, n] = [Math.floor(pieza / 10), pieza % 10]
  if (n <= 2) return incisivo
  if (n === 3) return canino
  if (cuadrante <= 4 && n <= 5) return cuadrante <= 2 && n === 4 ? premolarDoble : premolar
  return esDeArriba(pieza) ? molarDeArriba : molarDeAbajo
}

const CARAS: Record<string, string> = { V: 'vestibular', L: 'lingual', M: 'mesial', D: 'distal', O: 'oclusal' }
/** Nombre de una cara. Arriba la de adentro es palatina, y adelante la de morder es incisal. */
export const nombreDeCara = (pieza: number, cara: string) => (cara === 'L' && esDeArriba(pieza) ? 'palatina' : cara === 'O' && pieza % 10 <= 3 ? 'incisal' : CARAS[cara] ?? '')
