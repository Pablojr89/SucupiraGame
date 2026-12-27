package application

import "sucupira-rpg/internal/domain"

type ElencoRepositorio interface {
	ListarGrupo() []*domain.Personagem
	ListarInimigos() []*domain.Personagem
}

type GeradorAleatorio interface {
	Intn(n int) int
}

type InterfaceCombate interface {
	ExibirAbertura()
	EscolherEquipe(disponiveis []*domain.Personagem, tamanho int) []*domain.Personagem
	ExibirInicioTurno(turno int, grupo, inimigos []*domain.Personagem)
	EscolherHabilidade(heroi *domain.Personagem) int
	EscolherAlvo(atacante *domain.Personagem, alvos []*domain.Personagem) int
	NotificarEvento(mensagem string)
	ExibirResultado(vitoria bool)
	PerguntarJogarNovamente() bool
}
