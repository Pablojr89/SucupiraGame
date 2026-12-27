package application

import (
	"fmt"
	"sort"

	"sucupira-rpg/internal/domain"
)

type CombateService struct {
	repo ElencoRepositorio
	rng  GeradorAleatorio
	ui   InterfaceCombate
}

func NovoCombateService(repo ElencoRepositorio, rng GeradorAleatorio, ui InterfaceCombate) *CombateService {
	return &CombateService{repo: repo, rng: rng, ui: ui}
}

const tamanhoEquipe = 3

func (s *CombateService) Executar() {
	s.ui.ExibirAbertura()

	disponiveis := s.repo.ListarGrupo()
	grupo := s.selecionarEquipe(disponiveis, tamanhoEquipe)
	inimigos := s.repo.ListarInimigos()
	turno := 1

	for len(filtrarVivos(grupo)) > 0 && len(filtrarVivos(inimigos)) > 0 {
		s.ui.ExibirInicioTurno(turno, grupo, inimigos)

		for _, heroi := range grupo {
			if !heroi.EstaVivo() {
				continue
			}
			if len(filtrarVivos(inimigos)) == 0 {
				break
			}
			s.turnoHeroi(heroi, grupo, inimigos)
		}

		inimigosVivos := filtrarVivos(inimigos)
		sort.Slice(inimigosVivos, func(i, j int) bool {
			return inimigosVivos[i].Spd > inimigosVivos[j].Spd
		})

		for _, inimigo := range inimigosVivos {
			alvos := filtrarVivos(grupo)
			if len(alvos) == 0 {
				break
			}
			s.turnoInimigo(inimigo, alvos)
		}

		turno++
	}

	s.ui.ExibirResultado(len(filtrarVivos(grupo)) > 0)
}

func (s *CombateService) selecionarEquipe(disponiveis []*domain.Personagem, tamanho int) []*domain.Personagem {
	if len(disponiveis) <= tamanho {
		return disponiveis
	}

	escolhidos := s.ui.EscolherEquipe(disponiveis, tamanho)
	if len(escolhidos) == tamanho {
		return escolhidos
	}

	// Fallback defensivo se uma implementação de UI retornar quantidade inválida
	return disponiveis[:tamanho]
}

func (s *CombateService) turnoHeroi(heroi *domain.Personagem, grupo, inimigos []*domain.Personagem) {
	vivosInimigos := filtrarVivos(inimigos)
	idx := s.ui.EscolherHabilidade(heroi)
	if idx < 0 || idx >= len(heroi.Golpes) {
		idx = 0
	}
	golpe := heroi.Golpes[idx]

	if heroi.Mp < golpe.CustoMp {
		s.ui.NotificarEvento(fmt.Sprintf("%s está sem MP suficiente e executa um golpe básico!", heroi.Nome))
		s.aplicarDano(heroi, vivosInimigos[0], domain.Lutador, 40)
		return
	}

	heroi.Mp -= golpe.CustoMp

	if golpe.Suporte {
		s.aplicarSuporte(heroi, grupo, golpe)
		return
	}

	if golpe.EmArea {
		for _, alvo := range vivosInimigos {
			s.aplicarDano(heroi, alvo, golpe.Elemento, golpe.Poder)
		}
		return
	}

	alvoIdx := s.ui.EscolherAlvo(heroi, vivosInimigos)
	if alvoIdx < 0 || alvoIdx >= len(vivosInimigos) {
		alvoIdx = 0
	}
	s.aplicarDano(heroi, vivosInimigos[alvoIdx], golpe.Elemento, golpe.Poder)
}

func (s *CombateService) aplicarSuporte(heroi *domain.Personagem, grupo []*domain.Personagem, golpe domain.Habilidade) {
	switch heroi.Nome {
	case "Vitor":
		heroi.RestaurarMp(25)
		heroi.Curar(20)
		s.ui.NotificarEvento(fmt.Sprintf("Vitor ativa %s e recupera 20 HP e 25 MP.", golpe.Nome))
	case "Hudson":
		heroi.Atk += 12
		if heroi.Hp-25 < 1 {
			heroi.Hp = 1
		} else {
			heroi.Hp -= 25
		}
		s.ui.NotificarEvento(fmt.Sprintf("Hudson usa %s! ATK sobe para %d.", golpe.Nome, heroi.Atk))
	case "Pablo":
		heroi.RestaurarMp(35)
		s.ui.NotificarEvento(fmt.Sprintf("Pablo executa %s e recupera MP.", golpe.Nome))
	case "Danilo":
		vivos := filtrarVivos(grupo)
		maisFraco := vivos[0]
		for _, p := range vivos[1:] {
			if float64(p.Hp)/float64(p.HpMax) < float64(maisFraco.Hp)/float64(maisFraco.HpMax) {
				maisFraco = p
			}
		}
		maisFraco.Curar(25)
		s.ui.NotificarEvento(fmt.Sprintf("Danilo envia %s e restaura 25 HP de %s.", golpe.Nome, maisFraco.Nome))
	default:
		heroi.Curar(30)
		s.ui.NotificarEvento(fmt.Sprintf("%s usa %s e recupera 30 HP.", heroi.Nome, golpe.Nome))
	}
}

func (s *CombateService) turnoInimigo(inimigo *domain.Personagem, alvos []*domain.Personagem) {
	golpe := inimigo.Golpes[s.rng.Intn(len(inimigo.Golpes))]
	s.ui.NotificarEvento(fmt.Sprintf("\n%s usa %s!", inimigo.Nome, golpe.Nome))

	if golpe.EmArea {
		for _, alvo := range alvos {
			s.aplicarDano(inimigo, alvo, golpe.Elemento, golpe.Poder)
		}
		return
	}

	alvo := alvos[s.rng.Intn(len(alvos))]
	s.aplicarDano(inimigo, alvo, golpe.Elemento, golpe.Poder)
}

func (s *CombateService) aplicarDano(atacante, defensor *domain.Personagem, elemGolpe domain.Elemento, poder int) {
	ataqueBase := atacante.Atk
	if atacante.SpAtk > ataqueBase {
		ataqueBase = atacante.SpAtk
	}

	defesaBase := (defensor.Def + defensor.SpDef) / 2
	if defesaBase < 1 {
		defesaBase = 1
	}

	mult := defensor.MultiplicadorContra(elemGolpe)
	bruto := ((float64(atacante.Nivel)*0.4+2.0)*float64(poder)*float64(ataqueBase))/(float64(defesaBase)*22.0) + 12.0
	dano := int(bruto * mult)
	if dano < 8 {
		dano = 8
	}

	defensor.ReceberDano(dano)
	s.ui.NotificarEvento(fmt.Sprintf("  -> %s causa %d de dano em %s (x%.2f).", atacante.Nome, dano, defensor.Nome, mult))
}

func filtrarVivos(lista []*domain.Personagem) []*domain.Personagem {
	vivos := make([]*domain.Personagem, 0, len(lista))
	for _, p := range lista {
		if p.EstaVivo() {
			vivos = append(vivos, p)
		}
	}
	return vivos
}
