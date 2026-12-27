package infrastructure

import "sucupira-rpg/internal/domain"

type MemoriaRepositorio struct{}

func NovoMemoriaRepositorio() *MemoriaRepositorio { return &MemoriaRepositorio{} }

func (r *MemoriaRepositorio) ListarGrupo() []*domain.Personagem {
	return []*domain.Personagem{
		domain.NovoPersonagem(
			"#043-AL", "Danilo", "o Pequeno", "Potoca de Gato",
			domain.Eletrico, domain.ElemPtr(domain.Terra), 21, 265, 110, 64, 68, 79, 74, 98,
			"tão pequeno que precisa pular para sentar no meio-fio",
			[]domain.Habilidade{
				{Nome: "Faisca-Troco", Elemento: domain.Eletrico, Poder: 65, CustoMp: 12, EfeitoDescricao: "Descarga rápida com leitura de rota."},
				{Nome: "Xeque", Elemento: domain.Terra, Poder: 55, CustoMp: 10, EfeitoDescricao: "Levanta poeira e abala o solo."},
				{Nome: "Jogar CM", Elemento: domain.Eletrico, Poder: 0, CustoMp: 8, EfeitoDescricao: "Cura leve de foco (+25 HP ao aliado mais fraco).", Suporte: true},
			},
		),
		domain.NovoPersonagem(
			"#044-AL", "Hudson", "o Forte", "Coxinha",
			domain.Lutador, domain.ElemPtr(domain.Aco), 25, 430, 70, 99, 96, 45, 62, 38,
			"Massa por fora frango por dentro.",
			[]domain.Habilidade{
				{Nome: "Bigorna-Certa", Elemento: domain.Aco, Poder: 95, CustoMp: 14, EfeitoDescricao: "Impacto pesado que racha guardas."},
				{Nome: "Peito de Pombo", Elemento: domain.Lutador, Poder: 80, CustoMp: 12, EfeitoDescricao: "Golpe firme que impede recuo."},
				{Nome: "Coma Coxinha", Elemento: domain.Lutador, Poder: 0, CustoMp: 0, EfeitoDescricao: "Aumenta ATK em +12 (custa 25 HP).", Suporte: true},
			},
		),
		domain.NovoPersonagem(
			"#045-AL", "Pablo", "o Cabeção", "Zordon",
			domain.Psiquico, domain.ElemPtr(domain.Aco), 23, 310, 165, 52, 77, 102, 94, 61,
			"um cérebro tão grande que o guarda-chuva precisa de CEP próprio.",
			[]domain.Habilidade{
				{Nome: "cabeçada", Elemento: domain.Psiquico, Poder: 88, CustoMp: 22, EfeitoDescricao: "A cabeça atinge todos em área.", EmArea: true},
				{Nome: "Esporada", Elemento: domain.Aco, Poder: 70, CustoMp: 16, EfeitoDescricao: "Golpe preciso baseado em leitura."},
				{Nome: "Dor de cabeça", Elemento: domain.Psiquico, Poder: 0, CustoMp: 14, EfeitoDescricao: "Restaura 35 MP do próprio núcleo.", Suporte: true},
			},
		),
		domain.NovoPersonagem(
			"#046-AL", "Felipe", "o Corninho", "Agregado da outra rua",
			domain.Voador, domain.ElemPtr(domain.Fantasma), 22, 295, 105, 86, 63, 73, 71, 92,
			"um homem sem chifre é um animal indefeso",
			[]domain.Habilidade{
				{Nome: "chifre voador", Elemento: domain.Voador, Poder: 85, CustoMp: 15, EfeitoDescricao: "chifrada violenta."},
				{Nome: "Peido", Elemento: domain.Fantasma, Poder: 72, CustoMp: 14, EfeitoDescricao: "Assombra o alvo à distância."},
				{Nome: "Coreografia de brega", Elemento: domain.Fantasma, Poder: 0, CustoMp: 10, EfeitoDescricao: "Recupera 30 HP ao se reposicionar.", Suporte: true},
			},
		),

		domain.NovoPersonagem(
			"#047-AL", "Vitor", "o Sentinela", "Cronista de Fogo",
			domain.Fogo, domain.ElemPtr(domain.Eletrico), 23, 305, 135, 81, 74, 96, 80, 84,
			"Centelha Constante: Mantém ritmo mesmo sob pressão.",
			[]domain.Habilidade{
				{Nome: "Fagulha-Reta", Elemento: domain.Fogo, Poder: 82, CustoMp: 14, EfeitoDescricao: "Rajada precisa no corredor."},
				{Nome: "Arco-De-Rua", Elemento: domain.Eletrico, Poder: 74, CustoMp: 13, EfeitoDescricao: "Estala entre postes e fiações."},
				{Nome: "wololo", Elemento: domain.Fogo, Poder: 0, CustoMp: 10, EfeitoDescricao: "Recupera 20 HP e 25 MP de Vitor.", Suporte: true},
			},
		),
	}
}

func (r *MemoriaRepositorio) ListarInimigos() []*domain.Personagem {
	return []*domain.Personagem{
		domain.NovoPersonagem(
			"#042-AL", "Junior Metirinha", "Guardião da Trilha", "Boss Local",
			domain.Planta, domain.ElemPtr(domain.Veneno), 24, 340, 120, 78, 92, 84, 86, 41,
			"Solo Resiliente: Raízes ancoradas na Sucupira.",
			[]domain.Habilidade{
				{Nome: "Amaciada", Elemento: domain.Planta, Poder: 75, CustoMp: 12, EfeitoDescricao: "Prende o alvo com raízes."},
				{Nome: "Contar mentira", Elemento: domain.Veneno, Poder: 65, CustoMp: 15, EfeitoDescricao: "Nuvem tóxica sobre a rua."},
				{Nome: "Banguela no ventilador", Elemento: domain.Voador, Poder: 90, CustoMp: 22, EfeitoDescricao: "Drena o terreno em área.", EmArea: true},
			},
		),
		domain.NovoPersonagem(
			"#999-AL", "Boi Lumé", "Lenda da Sucupira", "Entidade Mística",
			domain.Lume, domain.ElemPtr(domain.Fogo), 28, 520, 200, 105, 88, 112, 90, 77,
			"Brasa Errante: Ilumina a neblina e puni hesitação.",
			[]domain.Habilidade{
				{Nome: "Piscada-de-rabo", Elemento: domain.Fogo, Poder: 95, CustoMp: 20, EfeitoDescricao: "Investida incandescente."},
				{Nome: "Mugido-De-Lumé", Elemento: domain.Lume, Poder: 85, CustoMp: 25, EfeitoDescricao: "Onda mística pela Rua Sucupira.", EmArea: true},
			},
		),
	}
}
