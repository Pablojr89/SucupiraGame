package domain

type Personagem struct {
	ID             string
	Nome           string
	Titulo         string
	Classe         string
	TipoPrimario   Elemento
	TipoSecundario *Elemento
	Nivel          int
	HpMax          int
	Hp             int
	MpMax          int
	Mp             int
	Atk            int
	Def            int
	SpAtk          int
	SpDef          int
	Spd            int
	Passiva        string
	Golpes         []Habilidade
}

func ElemPtr(e Elemento) *Elemento { return &e }

func NovoPersonagem(
	id, nome, titulo, classe string,
	tipoPrimario Elemento,
	tipoSecundario *Elemento,
	nivel, hpMax, mpMax, atk, def, spAtk, spDef, spd int,
	passiva string,
	golpes []Habilidade,
) *Personagem {
	return &Personagem{
		ID:             id,
		Nome:           nome,
		Titulo:         titulo,
		Classe:         classe,
		TipoPrimario:   tipoPrimario,
		TipoSecundario: tipoSecundario,
		Nivel:          nivel,
		HpMax:          hpMax,
		Hp:             hpMax,
		MpMax:          mpMax,
		Mp:             mpMax,
		Atk:            atk,
		Def:            def,
		SpAtk:          spAtk,
		SpDef:          spDef,
		Spd:            spd,
		Passiva:        passiva,
		Golpes:         golpes,
	}
}

func (p *Personagem) EstaVivo() bool { return p.Hp > 0 }

func (p *Personagem) MultiplicadorContra(ataque Elemento) float64 {
	mult := 1.0
	if p.TipoPrimario == Planta && ataque == Fogo {
		mult *= 2.0
	}
	if p.TipoPrimario == Planta && ataque == Voador {
		mult *= 2.0
	}
	if p.TipoSecundario != nil && *p.TipoSecundario == Veneno && ataque == Psiquico {
		mult *= 2.0
	}
	if p.TipoPrimario == Lume && ataque == Terra {
		mult *= 1.5
	}
	if p.TipoPrimario == Lume && ataque == Eletrico {
		mult *= 1.25
	}
	if p.TipoPrimario == Planta && ataque == Eletrico {
		mult *= 0.5
	}
	return mult
}

func (p *Personagem) ReceberDano(dano int) {
	if dano < 0 {
		dano = 0
	}
	p.Hp -= dano
	if p.Hp < 0 {
		p.Hp = 0
	}
}

func (p *Personagem) Curar(quantidade int) {
	if quantidade <= 0 || !p.EstaVivo() {
		return
	}
	p.Hp += quantidade
	if p.Hp > p.HpMax {
		p.Hp = p.HpMax
	}
}

func (p *Personagem) RestaurarMp(quantidade int) {
	if quantidade <= 0 {
		return
	}
	p.Mp += quantidade
	if p.Mp > p.MpMax {
		p.Mp = p.MpMax
	}
}
