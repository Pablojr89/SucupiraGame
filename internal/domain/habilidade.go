package domain

type Habilidade struct {
	Nome            string
	Elemento        Elemento
	Poder           int
	CustoMp         int
	EfeitoDescricao string
	EmArea          bool
	Suporte         bool
}
