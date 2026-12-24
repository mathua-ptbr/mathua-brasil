package probability

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// probVerdict is one statement in a count question. The answer is how many of
// the drawn statements are true, so the learner has to judge each claim rather
// than recognise a single phrase.
type probVerdict struct {
	label string
	yes   bool
	note  string
}

const probDraw = 8

func countProbVerdicts(lead string, pool []probVerdict) generator.Problem {
	var yes, no []probVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	countChoice := rand.Intn(probDraw + 1)
	if countChoice > len(yes) {
		countChoice = len(yes)
	}
	if probDraw-countChoice > len(no) {
		countChoice = probDraw - len(no)
	}
	yesShuffled := append([]probVerdict(nil), yes...)
	noShuffled := append([]probVerdict(nil), no...)
	rand.Shuffle(len(yesShuffled), func(i, j int) { yesShuffled[i], yesShuffled[j] = yesShuffled[j], yesShuffled[i] })
	rand.Shuffle(len(noShuffled), func(i, j int) { noShuffled[i], noShuffled[j] = noShuffled[j], noShuffled[i] })

	var question string
	var chosen []probVerdict
	for attempt := 0; attempt < 40; attempt++ {
		chosen = append([]probVerdict(nil), yesShuffled[:countChoice]...)
		chosen = append(chosen, noShuffled[:probDraw-countChoice]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		}
		question = fmt.Sprintf("%s %s (insira um número)", lead, strings.Join(parts, " "))
		if !strings.Contains(question, strconv.Itoa(countChoice)) {
			break
		}
	}

	notes := make([]string, len(chosen))
	for i, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(countChoice),
		Explanation: fmt.Sprintf("Exatamente %d das 8 afirmações são verdadeiras. %s", countChoice, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": strconv.Itoa(countChoice)},
	}
}

func probabilityAxiomsProblem() generator.Problem {
	pool := []probVerdict{
		{"P(A) >= 0 para todo evento A", true, "A não negatividade é o primeiro axioma."},
		{"P(Ômega) = 1", true, "O espaço amostral tem probabilidade um."},
		{"P(A união B) = P(A) + P(B) para A e B disjuntos", true, "A aditividade finita decorre da aditividade enumerável."},
		{"P(conjunto vazio) = 0", true, "O evento vazio não tem resultados."},
		{"P(complementar de A) = 1 - P(A)", true, "Um evento e seu complementar particionam Ômega."},
		{"A subconjunto de B implica P(A) <= P(B)", true, "A monotonicidade decorre da aditividade."},
		{"P(A união B) = P(A) + P(B) - P(A interseção B)", true, "Este é o princípio da inclusão-exclusão para dois eventos."},
		{"A aditividade enumerável sobre eventos disjuntos é exigida", true, "É o terceiro axioma de Kolmogorov."},
		{"P(A união B) = P(A) + P(B) para todo par de eventos", false, "A interseção é contada duas vezes, a menos que os eventos sejam disjuntos."},
		{"P(Ômega) = 0", false, "O espaço amostral inteiro tem probabilidade um."},
		{"P(complementar de A) = P(A)", false, "Eles somam um, então são iguais apenas quando ambos valem 1/2."},
		{"As probabilidades podem exceder 1", false, "Toda probabilidade está entre 0 e 1."},
		{"A aditividade finita sozinha define uma medida de probabilidade em toda sigma-álgebra", false, "A aditividade enumerável é necessária para espaços amostrais infinitos."},
		{"P(conjunto vazio) = 1", false, "O evento vazio tem probabilidade zero."},
		{"P(A menos B) = P(A) + P(B)", false, "É P(A) - P(A interseção B)."},
		{"A aditividade enumerável se aplica a eventos sobrepostos sem correção", false, "Ela se aplica a eventos dois a dois disjuntos."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre os axiomas de probabilidade são verdadeiras?", pool)
}

func sigmaAlgebraProblem() generator.Problem {
	pool := []probVerdict{
		{"Uma sigma-álgebra contém Ômega", true, "O espaço inteiro pertence a ela."},
		{"Uma sigma-álgebra é fechada sob complementar", true, "O fechamento sob complementar é exigido."},
		{"Uma sigma-álgebra é fechada sob uniões enumeráveis", true, "Uniões enumeráveis permanecem na família."},
		{"Uma sigma-álgebra é fechada sob interseções enumeráveis", true, "De Morgan decorre de uniões e complementos."},
		{"Uma sigma-álgebra contém o conjunto vazio", true, "É o complemento de Ômega."},
		{"Uma sigma-álgebra é fechada sob diferença de conjuntos", true, "A menos B é A intersecção com o complemento de B."},
		{"O conjunto das partes de Ômega é uma sigma-álgebra", true, "Contém todos os subconjuntos e é fechado sob todas as operações."},
		{"A interseção de duas sigma-álgebras é uma sigma-álgebra", true, "Todo axioma é herdado pela interseção."},
		{"Todo subconjunto de Ômega deve pertencer a uma sigma-álgebra", false, "Apenas o conjunto das partes contém todos os subconjuntos."},
		{"A união de duas sigma-álgebras é sempre uma sigma-álgebra", false, "Não precisa ser fechada sob uniões."},
		{"Uma sigma-álgebra é fechada sob uniões, mas não sob complementos", false, "O fechamento sob complemento faz parte da definição."},
		{"Uma sigma-álgebra deve ser finita", false, "Os conjuntos de Borel formam uma sigma-álgebra não enumerável."},
		{"A interseção de sigma-álgebras pode não ser uma sigma-álgebra", false, "A interseção sempre é uma."},
		{"Uma sigma-álgebra deve conter todo conjunto unitário", false, "Somente quando os conjuntos unitários são mensuráveis."},
		{"O fechamento sob complemento é opcional uma vez assumidas as uniões enumeráveis", false, "Ambos são necessários."},
		{"A aditividade enumerável sozinha força uma família a ser uma sigma-álgebra", false, "Os axiomas de fechamento de conjuntos são separados."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre sigma-álgebras são verdadeiras?", pool)
}

func continuityProblem() generator.Problem {
	pool := []probVerdict{
		{"A_n crescente para A implica P(A_n) tende a P(A)", true, "Esta é a continuidade por baixo."},
		{"A_n decrescente para A implica P(A_n) tende a P(A)", true, "Esta é a continuidade por cima."},
		{"A continuidade por baixo decorre da aditividade enumerável", true, "Escreva o evento limite como uma união disjunta."},
		{"A continuidade por cima precisa de P(A_1) finito", true, "Caso contrário, ambos os lados podem ser infinitos."},
		{"P(liminf A_n) <= liminf P(A_n)", true, "Este é o lema de Fatou para probabilidades."},
		{"P(união de A_n) = limite de P(união até n)", true, "As uniões parciais crescem para a união completa."},
		{"Aditividade finita mais continuidade dá aditividade enumerável", true, "As duas formulações são equivalentes."},
		{"P(interseção de A_n) = limite de P(interseção até n)", true, "As interseções parciais decrescem para a interseção total."},
		{"A continuidade por cima vale sem qualquer hipótese de finitude", false, "Os conjuntos precisam ter medida finita em algum estágio."},
		{"P(A_n) tendendo a P(A) força A_n a crescer para A", false, "As probabilidades podem convergir sem convergência de conjuntos."},
		{"P(limsup A_n) = limsup P(A_n) sempre", false, "Apenas uma desigualdade vale em geral."},
		{"P(liminf A_n) >= liminf P(A_n) sempre", false, "Fatou dá a desigualdade oposta."},
		{"A continuidade por baixo exige um espaço de medida finita", false, "Vale para qualquer medida."},
		{"P(união de A_n) = limsup P(A_n) sempre", false, "A probabilidade da união é o limite das uniões parciais."},
		{"Continuidade de uma medida de probabilidade implica independência", false, "Continuidade diz respeito a limites de eventos, não a independência."},
		{"Uma sequência decrescente sempre tem P(A_n) tendendo a P(conjunto vazio)", false, "Tende à probabilidade da interseção."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre continuidade de probabilidade são verdadeiras?", pool)
}

func pairwiseIndependenceProblem() generator.Problem {
	pool := []probVerdict{
		{"Independência dois a dois significa P(A_i interseção A_j) = P(A_i)P(A_j) para todo i < j", true, "Todo par deve fatorar."},
		{"Independência dois a dois não implica independência mútua", true, "Interseções triplas ainda podem não fatorar."},
		{"Independência mútua implica independência dois a dois", true, "Toda subcoleção deve fatorar."},
		{"Independência mútua de três eventos inclui o produto triplo", true, "Todos os produtos de subcoleções são exigidos."},
		{"Eventos independentes dois a dois podem ser conjuntamente dependentes", true, "O exemplo clássico das duas moedas mostra isso."},
		{"Complementos de eventos independentes permanecem independentes", true, "Tomar complementos preserva o produto."},
		{"Eventos independentes com probabilidade positiva têm interseção positiva", true, "O produto de probabilidades positivas é positivo."},
		{"Independência dois a dois é uma relação simétrica entre eventos", true, "A condição trata todo par da mesma forma."},
		{"Independência dois a dois implica independência mútua", false, "Ela não controla interseções triplas."},
		{"Independência mútua exige apenas produtos dois a dois", false, "Toda subcoleção deve fatorar."},
		{"A independência dois a dois exige o produto da interseção completa", false, "Isso é independência mútua."},
		{"Eventos independentes devem ser disjuntos", false, "Eventos disjuntos com probabilidade positiva são dependentes."},
		{"Eventos disjuntos com probabilidade positiva são independentes", false, "A interseção deles tem probabilidade zero enquanto o produto é positivo."},
		{"A independência dois a dois força P(A interseção B interseção C) a fatorar", false, "Isso é uma condição extra."},
		{"Tomar complementos destrói a independência", false, "Os complementos permanecem independentes."},
		{"Três eventos independentes dois a dois devem ter um produto triplo", false, "Essa é a lacuna padrão entre as noções."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre independência dois a dois são verdadeiras?", pool)
}

func randomVariableProblem() generator.Problem {
	pool := []probVerdict{
		{"Uma variável aleatória é uma função mensurável de Ômega em R", true, "A mensurabilidade é em relação às sigma-álgebras."},
		{"A pré-imagem de todo conjunto de Borel deve ser mensurável", true, "Essa é a condição de mensurabilidade."},
		{"O indicador de um evento é uma variável aleatória", true, "Ele assume os valores 0 e 1."},
		{"Uma função contínua de uma variável aleatória é uma variável aleatória", true, "A composição de aplicações mensuráveis é mensurável."},
		{"A soma de duas variáveis aleatórias é uma variável aleatória", true, "A adição é mensurável."},
		{"Uma função constante é uma variável aleatória", true, "As constantes são mensuráveis."},
		{"Uma variável aleatória induz uma distribuição em R", true, "Essa é a medida imagem."},
		{"Compor uma variável aleatória com uma aplicação mensurável dá uma variável aleatória", true, "A mensurabilidade é preservada."},
		{"Qualquer função de Ômega em R é uma variável aleatória", false, "Ela deve ser mensurável."},
		{"Uma variável aleatória deve ser contínua", false, "Ela pode ser discreta, singular ou mista."},
		{"Uma variável aleatória deve ser limitada", false, "Variáveis aleatórias ilimitadas são comuns."},
		{"Uma variável aleatória mapeia R em Ômega", false, "Ela mapeia o espaço amostral na reta real."},
		{"A pré-imagem de todo subconjunto de R deve ser mensurável", false, "Apenas os conjuntos de Borel são exigidos."},
		{"O produto de duas variáveis aleatórias pode não ser uma variável aleatória", false, "O produto é mensurável."},
		{"Uma função indicadora não é uma variável aleatória", false, "É o tipo mais simples."},
		{"Toda variável aleatória tem densidade", false, "Apenas as absolutamente contínuas têm."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre variáveis aleatórias são verdadeiras?", pool)
}

func cdfProblem() generator.Problem {
	pool := []probVerdict{
		{"F(x) = P(X <= x) define a FDA", true, "Esta é a definição padrão."},
		{"Uma FDA é não decrescente", true, "Limiares maiores incluem mais resultados."},
		{"Uma FDA é contínua à direita", true, "Isso decorre da continuidade por cima."},
		{"Uma FDA tende a 0 em menos infinito", true, "O evento X <= x encolhe para o conjunto vazio."},
		{"Uma FDA tende a 1 em mais infinito", true, "O evento X <= x cresce para o espaço todo."},
		{"Uma FDA assume valores em [0, 1]", true, "É uma probabilidade."},
		{"P(a < X <= b) = F(b) - F(a)", true, "A probabilidade do intervalo é o incremento."},
		{"Saltos de uma FDA correspondem a átomos", true, "O tamanho do salto é a massa pontual."},
		{"Uma FDA é contínua à esquerda", false, "Ela é contínua à direita."},
		{"F(x) = P(X < x) define a FDA", false, "A FDA padrão usa X <= x."},
		{"Uma FDA é não crescente", false, "Ela é não decrescente."},
		{"O limite em menos infinito é 1", false, "É 0."},
		{"P(a <= X <= b) = F(b) - F(a) em geral", false, "A massa do extremo esquerdo é excluída do incremento."},
		{"Uma FDA deve ser contínua", false, "Variáveis discretas têm saltos."},
		{"Uma FDA determina uma densidade", false, "Ela determina a distribuição, que não precisa ter densidade."},
		{"Uma FDA pode decrescer entre dois pontos", false, "A monotonicidade proíbe isso."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre funções de distribuição acumulada são verdadeiras?", pool)
}

func memorylessProblem() generator.Problem {
	pool := []probVerdict{
		{"A distribuição geométrica não tem memória nos inteiros não negativos", true, "É a lei discreta sem memória."},
		{"A distribuição exponencial não tem memória em [0, infinito)", true, "É a lei contínua sem memória."},
		{"P(X > s + t | X > s) = P(X > t) é a propriedade sem memória", true, "O passado não altera a espera restante."},
		{"Toda distribuição contínua sem memória é exponencial", true, "A equação funcional força a forma exponencial."},
		{"Toda distribuição sem memória nos inteiros não negativos é geométrica", true, "A solução discreta é geométrica."},
		{"A sobrevivência exponencial se multiplica em esperas disjuntas", true, "P(X > s + t) = P(X > s)P(X > t)."},
		{"A sobrevivência geométrica após n tentativas é (1 - p)^n", true, "Cada tentativa deve falhar."},
		{"A propriedade sem memória caracteriza essas duas famílias", true, "Uma discreta e uma contínua."},
		{"A distribuição de Poisson não tem memória", false, "As contagens de Poisson não têm essa propriedade."},
		{"A distribuição uniforme não tem memória", false, "Uma espera concluída altera a distribuição restante."},
		{"A distribuição normal não tem memória", false, "Ela não tem tal fatoração de sobrevivência."},
		{"P(X > s + t) = P(X > s)P(X > t) para toda distribuição", false, "Isso caracteriza as famílias sem memória."},
		{"As distribuições contínuas sem memória incluem a família gama", false, "Apenas o caso exponencial não tem memória."},
		{"A distribuição binomial não tem memória", false, "Ela tem um número fixo de tentativas."},
		{"A distribuição exponencial não possui a propriedade sem memória", false, "É o exemplo contínuo definidor."},
		{"A distribuição geométrica não possui a propriedade sem memória", false, "É o exemplo discreto definidor."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre a propriedade sem memória são verdadeiras?", pool)
}

func exponentialFamilyProblem() generator.Problem {
	pool := []probVerdict{
		{"Uma densidade da família exponencial tem a forma exp(eta T(x) - A(eta)) h(x)", true, "Esta é a forma canônica."},
		{"eta é chamado de parâmetro natural", true, "Ele indexa a família."},
		{"T(x) é uma estatística suficiente", true, "Ela captura a informação do parâmetro."},
		{"A distribuição de Bernoulli pertence a uma família exponencial", true, "Seu log-odds é o parâmetro natural."},
		{"A distribuição de Poisson pertence a uma família exponencial", true, "O log da média é natural."},
		{"A distribuição normal pertence a uma família exponencial", true, "Sua média e variância fornecem dois parâmetros."},
		{"A função log-partição é convexa", true, "Suas derivadas fornecem os momentos."},
		{"Membros de uma família exponencial têm prioris conjugadas", true, "A conjugação é uma propriedade da família."},
		{"Toda distribuição é uma família exponencial", false, "Muitas distribuições não são."},
		{"A distribuição beta não pertence a uma família exponencial", false, "Ela pertence."},
		{"A distribuição gama não pertence a uma família exponencial", false, "Ela pertence."},
		{"A estatística suficiente é sempre o próprio x", false, "Ela pode ser uma transformação de x."},
		{"A função log-partição é côncava", false, "Ela é convexa."},
		{"O parâmetro natural é sempre a média", false, "Ele é um parâmetro transformado."},
		{"Membros de uma família exponencial não podem ter prioris conjugadas", false, "Eles tipicamente têm."},
		{"Uma família exponencial regular pode ter suporte dependendo do parâmetro", false, "Isso viola a regularidade."},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre famílias exponenciais são verdadeiras?", pool)
}
