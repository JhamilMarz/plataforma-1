package dominio

import "strings"

var (
	sinTildes = strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
		"ú", "u", "ù", "u", "û", "u", "ü", "u", "ñ", "n", "ç", "c")
	sinComodines = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
)

// Patrones convierte lo escrito en un patrón de LIKE por palabra, para la
// columna busca. Todas deben aparecer, en cualquier orden.
func Patrones(texto string) []string {
	ps := []string{}
	for i, p := range strings.Fields(sinTildes.Replace(strings.ToLower(texto))) {
		if i == 8 {
			break
		}
		ps = append(ps, "%"+sinComodines.Replace(p)+"%")
	}
	return ps
}
