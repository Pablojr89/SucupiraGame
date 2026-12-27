package domain

type Elemento int

const (
	Planta Elemento = iota
	Veneno
	Eletrico
	Terra
	Lutador
	Aco
	Psiquico
	Voador
	Fantasma
	Fogo
	Lume
)

func (e Elemento) String() string {
	nomes := [...]string{
		"Planta", "Veneno", "Eletrico", "Terra", "Lutador",
		"Aco", "Psiquico", "Voador", "Fantasma", "Fogo", "Lume",
	}
	if int(e) < 0 || int(e) >= len(nomes) {
		return "Desconhecido"
	}
	return nomes[e]
}
