package cli

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"sucupira-rpg/internal/domain"
)

type ConsoleUI struct {
	reader *bufio.Reader
}

func NovaConsoleUI(reader *bufio.Reader) *ConsoleUI {
	return &ConsoleUI{reader: reader}
}

func (u *ConsoleUI) ExibirAbertura() {
	fmt.Println("==============================================================")
	fmt.Println("        CONSOLE RPG: A LENDA DO BOI LUMÉ (RUA SUCUPIRA)")
	fmt.Println("==============================================================")
	fmt.Println("Na madrugada de Abreu e Lima, o grupo entra na Rua Sucupira")
	fmt.Println("atrás do Boi Lumé. Junior Mentirinha guarda a saída entre as raízes...")
}

func (u *ConsoleUI) ExibirInicioTurno(turno int, grupo, inimigos []*domain.Personagem) {
	fmt.Printf("\n================ TURNO %d - RUA SUCUPIRA ================\n", turno)
	exibirStatus("GRUPO", grupo)
	exibirStatus("INIMIGOS / LENDAS", inimigos)
}

func (u *ConsoleUI) EscolherEquipe(disponiveis []*domain.Personagem, tamanho int) []*domain.Personagem {
	fmt.Printf("\nEscolha %d personagens para a equipe:\n", tamanho)
	for i, personagem := range disponiveis {
		fmt.Printf("  [%d] %s %s (%s)\n", i+1, personagem.Nome, personagem.Titulo, personagem.Classe)
	}

	escolhidos := make([]*domain.Personagem, 0, tamanho)
	selecionados := make(map[int]bool, tamanho)
	for len(escolhidos) < tamanho {
		fmt.Printf("Escolha o personagem %d de %d:\n", len(escolhidos)+1, tamanho)
		indice := u.lerIndice(1, len(disponiveis)) - 1
		if selecionados[indice] {
			fmt.Println("Esse personagem já foi escolhido.")
			continue
		}
		selecionados[indice] = true
		escolhidos = append(escolhidos, disponiveis[indice])
	}
	return escolhidos
}

func (u *ConsoleUI) EscolherHabilidade(heroi *domain.Personagem) int {
	fmt.Printf("\nVez de %s %s (%s)\n", heroi.Nome, heroi.Titulo, heroi.Classe)
	for i, g := range heroi.Golpes {
		fmt.Printf("  [%d] %s (%s, MP %d) - %s\n", i+1, g.Nome, g.Elemento, g.CustoMp, g.EfeitoDescricao)
	}
	return u.lerIndice(1, len(heroi.Golpes)) - 1
}

func (u *ConsoleUI) EscolherAlvo(atacante *domain.Personagem, alvos []*domain.Personagem) int {
	fmt.Printf("Escolha o alvo para %s:\n", atacante.Nome)
	for i, alvo := range alvos {
		fmt.Printf("  [%d] %s (HP %d)\n", i+1, alvo.Nome, alvo.Hp)
	}
	return u.lerIndice(1, len(alvos)) - 1
}

func (u *ConsoleUI) NotificarEvento(mensagem string) {
	fmt.Println(mensagem)
}

func (u *ConsoleUI) lerIndice(minVal, maxVal int) int {
	for {
		fmt.Print("> ")
		texto, err := u.reader.ReadString('\n')
		if err != nil {
			continue
		}
		valor, err := strconv.Atoi(strings.TrimSpace(texto))
		if err == nil && valor >= minVal && valor <= maxVal {
			return valor
		}
		fmt.Printf("Digite um número entre %d e %d.\n", minVal, maxVal)
	}
}

func exibirStatus(titulo string, lista []*domain.Personagem) {
	fmt.Printf("[%s]\n", titulo)
	for _, p := range lista {
		estado := "FORA DE COMBATE"
		if p.EstaVivo() {
			estado = fmt.Sprintf("HP %d/%d | MP %d/%d", p.Hp, p.HpMax, p.Mp, p.MpMax)
		}
		fmt.Printf("  - %s (%s) [%s] -> %s\n", p.Nome, p.Titulo, p.ID, estado)
	}

}

func (u *ConsoleUI) ExibirResultado(vitoria bool) {
	fmt.Println("\n==============================================================")
	if vitoria {
		fmt.Println("VITÓRIA! O Boi Lumé recua na névoa e Mentirinha amacia Pedrinho pela ultima vez.")
		fmt.Println("Recompensa obtida: [CD VIRGEM] + [O Refertório].")
	} else {
		fmt.Println("DERROTA! A névoa da Rua Sucupira engoliu a formação.")
	}
	fmt.Println("==============================================================")
}

func (u *ConsoleUI) PerguntarJogarNovamente() bool {
	fmt.Println("\nDeseja jogar novamente?")
	fmt.Println("  [1] Sim (escolher equipe novamente)")
	fmt.Println("  [2] Não (sair)")
	jogar := u.lerIndice(1, 2) == 1
	if !jogar {
		fmt.Print("\nPressione ENTER para fechar o jogo...")

		_, _ = u.reader.ReadString('\n')
	}
	return jogar
}
