package main

import (
	"bufio"
	"os"
	"time"

	"sucupira-rpg/internal/application"
	"sucupira-rpg/internal/infrastructure"
	"sucupira-rpg/internal/presentation/cli"
)

func main() {
	repo := infrastructure.NovoMemoriaRepositorio()
	rng := infrastructure.NovoMathRNG(time.Now().UnixNano())
	ui := cli.NovaConsoleUI(bufio.NewReader(os.Stdin))

	servico := application.NovoCombateService(repo, rng, ui)
	servico.Executar()
}
