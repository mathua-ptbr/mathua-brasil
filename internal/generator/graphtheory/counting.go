package graphtheory

// The graph-theory counting generators. Each pool holds sixteen statements,
// eight true and eight false, so the answer is a count from 0 to 8 rather than
// a choice among four labels. The count is drawn first and matching statements
// are selected afterwards, which keeps all nine answers equally likely.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// graphVerdict is one statement in a counting pool.
type graphVerdict struct {
	label string
	yes   bool
	note  string
}

const graphDraw = 8

// countGraphVerdicts draws the answer uniformly from 0 to 8, then takes that
// many true statements and the rest false ones.
func countGraphVerdicts(lead string, pool []graphVerdict) generator.Problem {
	var yes, no []graphVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })

	count := rand.Intn(graphDraw + 1)
	chosen := make([]graphVerdict, 0, graphDraw)
	var question string
	for attempt := 0; attempt < 40; attempt++ {
		if count > len(yes) {
			count = len(yes)
		}
		if graphDraw-count > len(no) {
			count = graphDraw - len(no)
		}
		chosen = chosen[:0]
		chosen = append(chosen, yes[:count]...)
		chosen = append(chosen, no[:graphDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

		parts := make([]string, 0, graphDraw)
		for i, v := range chosen {
			parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, v.label))
		}
		question = lead + " " + strings.Join(parts, " ") + " (digite um número)"
		if !strings.Contains(question, strconv.Itoa(count)) {
			break
		}
		count = rand.Intn(graphDraw + 1)
	}

	notes := make([]string, 0, len(chosen))
	for _, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note))
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(count),
		Explanation: fmt.Sprintf("Exatamente %d dessas afirmações são verdadeiras. %s", count, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": strconv.Itoa(count)},
	}
}

func isomorphismProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre isomorfismo de grafos são verdadeiras?", []graphVerdict{
		{"Um isomorfismo é uma bijeção sobre os vértices", true, "ele associa os dois conjuntos de vértices um a um"},
		{"Um isomorfismo preserva adjacência", true, "arestas mapeiam para arestas"},
		{"Um isomorfismo preserva não-adjacência", true, "não-arestas mapeiam para não-arestas"},
		{"O multiconjunto de graus é um invariante de isomorfismo", true, "cada vértice mantém seu grau"},
		{"Isomorfismo é uma relação de equivalência", true, "identidade, inversa e composição todas funcionam"},
		{"Grafos isomorfos têm o mesmo número de componentes", true, "componentes mapeiam para componentes"},
		{"Grafos isomorfos têm o mesmo número de triângulos", true, "triângulos mapeiam para triângulos"},
		{"Um grafo autocomplementar é isomorfo ao seu complemento", true, "P_4 é o menor exemplo"},
		{"Grafos de mesma ordem são isomorfos", false, "muitos grafos de mesma ordem diferem"},
		{"Grafos com a mesma sequência de graus são isomorfos", false, "a sequência é necessária mas não suficiente"},
		{"Um isomorfismo deve preservar os nomes dos vértices", false, "ele reetiqueta os vértices livremente"},
		{"O número cromático determina a classe de isomorfismo", false, "muitos grafos não isomorfos o compartilham"},
		{"Um isomorfismo pode mapear uma aresta para uma não-aresta", false, "isso quebraria a relação de adjacência"},
		{"Grafos isomorfos sempre têm o mesmo desenho", false, "desenhos não fazem parte do grafo"},
		{"Uma bijeção que preserva a contagem de arestas é um isomorfismo", false, "a própria relação de adjacência deve ser preservada"},
		{"O complemento de um grafo é sempre isomorfo a ele", false, "apenas grafos autocomplementares são"},
	})
}

func subgraphProblem() generator.Problem {
	return countGraphVerdicts("Quantas destas afirmações sobre subgrafos são verdadeiras?", []graphVerdict{
		{"Um subgrafo induzido mantém toda aresta entre os vértices escolhidos", true, "essa é a definição de induzido"},
		{"Um subgrafo gerador mantém todo o conjunto de vértices", true, "apenas as arestas são removidas"},
		{"Excluir um vértice também exclui suas arestas incidentes", true, "nenhuma aresta pode ficar solta"},
		{"Todo grafo é subgrafo de si mesmo", true, "a relação é reflexiva"},
		{"Uma árvore geradora é um subgrafo gerador", true, "ela mantém os vértices e remove arestas"},
		{"Um subgrafo tem no máximo tantas arestas quanto o original", true, "as arestas são apenas removidas"},
		{"Todo subgrafo induzido é um subgrafo", true, "um subgrafo induzido é um subgrafo especial"},
		{"O grafo vazio é subgrafo de todo grafo", true, "não tomar nenhum vértice e nenhuma aresta"},
		{"Um subgrafo induzido mantém toda aresta do grafo original", false, "apenas as arestas dentro do conjunto escolhido permanecem"},
		{"Toda subgrafo é induzido", false, "um subgrafo pode omitir uma aresta interna"},
		{"Todo subgrafo é gerador", false, "um subgrafo pode remover vértices"},
		{"Excluir um vértice deixa suas arestas incidentes no lugar", false, "essas arestas perdem um extremo"},
		{"Um subgrafo sempre tem menos vértices", false, "ele pode ter os mesmos vértices"},
		{"Um subgrafo sempre tem menos arestas", false, "ele pode ter as mesmas arestas"},
		{"Adicionar arestas sempre produz um subgrafo", false, "um subgrafo não pode ganhar arestas"},
		{"A relação de subgrafo é simétrica", false, "ela é reflexiva e transitiva, mas não simétrica"},
	})
}

func homomorphismProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre homomorfismos de grafos são verdadeiras?", []graphVerdict{
		{"Um homomorfismo mapeia toda aresta em uma aresta", true, "essa é a condição que o define"},
		{"Uma coloração própria com k cores é um homomorfismo para K_k", true, "as cores são os vértices do alvo"},
		{"Um grafo é bipartido exatamente quando mapeia para K_2", true, "essa é uma coloração própria com duas cores"},
		{"Um isomorfismo é um homomorfismo bijetivo com inverso que também é homomorfismo", true, "essa é a caracterização estrutural"},
		{"Um homomorfismo não precisa ser injetivo", true, "vários vértices podem compartilhar uma imagem"},
		{"Um homomorfismo não precisa ser sobrejetivo", true, "a imagem pode não atingir vértices do alvo"},
		{"A composição de dois homomorfismos é um homomorfismo", true, "as arestas passam por ambos os mapeamentos"},
		{"Todo grafo mapeia para K_1", true, "envie todo vértice para o único vértice"},
		{"Um homomorfismo preserva não-arestas", false, "apenas as arestas precisam mapear para arestas"},
		{"Todo homomorfismo é injetivo", false, "colorações colapsam vértices"},
		{"Todo homomorfismo é sobrejetivo", false, "a imagem pode ser uma parte própria"},
		{"Todo homomorfismo é um isomorfismo", false, "a bijetividade é uma condição extra"},
		{"Um homomorfismo preserva os graus dos vértices", false, "vários vértices podem colapsar em um só"},
		{"Um ciclo ímpar mapeia para K_2", false, "ciclos ímpares não são bipartidos"},
		{"Um homomorfismo pode mapear uma aresta para uma não-aresta", false, "isso viola a definição"},
		{"O alvo de um homomorfismo deve ser completo", false, "qualquer grafo pode ser um alvo"},
	})
}

func mengerProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre o teorema de Menger são verdadeiras?", []graphVerdict{
		{"O número máximo de caminhos u-v internamente disjuntos em vértices é igual ao corte mínimo de vértices", true, "esta é a forma em vértices"},
		{"A forma em arestas conta caminhos disjuntos em arestas e cortes de arestas", true, "a mesma dualidade mínimo-máximo vale"},
		{"A conectividade de vértices é no máximo a conectividade de arestas", true, "kappa <= lambda"},
		{"A conectividade de arestas é no máximo o grau mínimo", true, "lambda <= delta"},
		{"Um grafo é k-conexo exatamente quando tem k caminhos internamente disjuntos entre cada par", true, "esta é a forma em caminhos da k-conectividade"},
		{"O teorema de Menger é uma dualidade mínimo-máximo", true, "um empacotamento máximo é igual a uma cobertura mínima"},
		{"Um grafo completo K_n tem conectividade de vértices n-1", true, "remover n-2 vértices deixa um par conexo"},
		{"Um ciclo tem conectividade de vértices 2", true, "dois vértices o separam"},
		{"O número máximo de caminhos disjuntos é igual ao grau máximo", false, "o grau é apenas um limite superior"},
		{"O teorema de Menger se aplica apenas a árvores", false, "ele se aplica a todos os grafos"},
		{"O teorema de Menger se aplica apenas a grafos bipartidos", false, "ele é geral"},
		{"A conectividade de vértices sempre é igual à conectividade de arestas", false, "elas podem diferir"},
		{"A conectividade de arestas sempre é igual ao grau mínimo", false, "ela pode ser menor"},
		{"a k-conectividade exige apenas grau mínimo pelo menos k", false, "o grafo deve permanecer conexo após remover k-1 vértices"},
		{"Um grafo desconexo é 1-conexo", false, "ele tem conectividade 0"},
		{"O corte mínimo de vértices pode ser maior que o número máximo de caminhos disjuntos", false, "O teorema de Menger os torna iguais"},
	})
}

func perfectMatchingProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre emparelhamentos perfeitos são verdadeiras?", []graphVerdict{
		{"Um emparelhamento perfeito cobre cada vértice exatamente uma vez", true, "essa é a definição"},
		{"Um grafo com emparelhamento perfeito tem ordem par", true, "os vértices são emparelhados"},
		{"Um emparelhamento perfeito é um emparelhamento máximo", true, "ele satura todos os vértices"},
		{"Todo grafo bipartido regular tem um emparelhamento perfeito", true, "A condição de Hall decorre da regularidade"},
		{"Um caminho com um número ímpar de vértices não tem emparelhamento perfeito", true, "um vértice sobraria"},
		{"K_4 tem um emparelhamento perfeito", true, "emparelhe os quatro vértices"},
		{"Um emparelhamento perfeito em n vértices tem n/2 arestas", true, "cada aresta cobre dois vértices"},
		{"Um grafo com um vértice isolado não tem emparelhamento perfeito", true, "o vértice isolado não pode ser coberto"},
		{"Um emparelhamento perfeito cobre cada aresta exatamente uma vez", false, "ele cobre vértices, não arestas"},
		{"Um grafo de ordem ímpar pode ter um emparelhamento perfeito", false, "o emparelhamento deixa um vértice de fora"},
		{"Todo grafo tem um emparelhamento perfeito", false, "uma estrela com três folhas não tem"},
		{"Um emparelhamento perfeito é uma cobertura mínima por vértices", false, "esses são objetos diferentes"},
		{"Uma estrela K_{1,3} tem um emparelhamento perfeito", false, "suas folhas não podem todas ser emparelhadas"},
		{"Um emparelhamento perfeito em n vértices tem n arestas", false, "ele tem n/2 arestas"},
		{"Um grafo com um emparelhamento perfeito deve ser conexo", false, "duas arestas disjuntas formam um emparelhamento"},
		{"Um emparelhamento perfeito deve usar todas as arestas", false, "é um conjunto de arestas disjuntas"},
	})
}

func tutteProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre o teorema de Tutte são verdadeiras?", []graphVerdict{
		{"O teorema de Tutte caracteriza grafos com um emparelhamento perfeito", true, "ele fornece uma condição necessária e suficiente"},
		{"A condição conta componentes ímpares de G - S", true, "componentes ímpares devem ser limitadas por |S|"},
		{"Todo conjunto S deve deixar no máximo |S| componentes ímpares", true, "esta é a condição de Tutte"},
		{"Um grafo de ordem ímpar falha na condição no conjunto vazio", true, "o conjunto vazio deixa uma componente ímpar"},
		{"O teorema de Tutte generaliza o teorema do casamento de Hall", true, "Hall é o caso especial bipartido"},
		{"Uma ponte pode forçar componentes ímpares em ambos os lados", true, "remover uma extremidade as expõe"},
		{"A condição é necessária e suficiente", true, "esse é o conteúdo do teorema"},
		{"O teorema de Tutte se aplica a todos os grafos finitos", true, "nenhuma hipótese bipartida é necessária"},
		{"O teorema de Tutte caracteriza grafos eulerianos", false, "ele trata de emparelhamentos perfeitos"},
		{"A condição conta componentes pares de G - S", false, "apenas componentes ímpares importam"},
		{"A condição é apenas necessária", false, "ela também é suficiente"},
		{"Todo grafo de ordem ímpar satisfaz a condição", false, "ele falha em S vazio"},
		{"O teorema de Tutte generaliza o teorema de Brooks", false, "ele generaliza o teorema de Hall"},
		{"Um grafo com uma ponte nunca pode ter um emparelhamento perfeito", false, "uma ponte ainda pode estar dentro de um"},
		{"O teorema de Tutte se aplica apenas a grafos bipartidos", false, "ele é geral"},
		{"O conjunto vazio não é permitido como S", false, "S pode ser vazio"},
	})
}

func brooksProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre o teorema de Brooks são verdadeiras?", []graphVerdict{
		{"O número cromático é no máximo o grau máximo, exceto para grafos completos e ciclos ímpares", true, "essas são as únicas exceções"},
		{"As exceções são exatamente grafos completos e ciclos ímpares", true, "O teorema de Brooks é justo"},
		{"Um grafo conexo de grau máximo 3 tem número cromático no máximo 3, a menos que seja K_4", true, "o caso Delta = 3"},
		{"O teorema de Brooks fortalece o limite guloso Delta + 1", true, "ele economiza uma cor fora das exceções"},
		{"Um grafo conexo de grau máximo 2 é um caminho ou um ciclo", true, "essa é a classificação"},
		{"Um ciclo par tem número cromático 2", true, "ele é bipartido"},
		{"Um ciclo ímpar tem número cromático 3", true, "ele não é bipartido"},
		{"K_n tem número cromático n", true, "todo par é adjacente"},
		{"O limite usa o grau mínimo", false, "ele usa o grau máximo"},
		{"Árvores e caminhos são exceções ao teorema de Brooks", false, "eles satisfazem o limite"},
		{"Um grafo de grau máximo 3 sempre tem número cromático 2", false, "K_4 precisa de 4"},
		{"O número cromático sempre é igual ao grau máximo", false, "os ciclos mostram a diferença"},
		{"Um grafo conexo de grau máximo 2 é sempre uma árvore", false, "ele pode ser um ciclo"},
		{"Um ciclo ímpar tem número cromático 2", false, "ele precisa de 3"},
		{"K_4 tem número cromático 3", false, "precisa de 4"},
		{"O teorema de Brooks se aplica apenas a grafos bipartidos", false, "ele é geral"},
	})
}

func perfectGraphProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre grafos perfeitos são verdadeiras?", []graphVerdict{
		{"Um grafo é perfeito quando o número de clique é igual ao número cromático em todo subgrafo induzido", true, "esta é a definição"},
		{"Todo grafo bipartido é perfeito", true, "seu número de clique e número cromático são ambos no máximo 2"},
		{"Um buraco ímpar não é perfeito", true, "precisa de 3 cores, mas tem número de clique 2"},
		{"O teorema forte dos grafos perfeitos proíbe buracos ímpares e antiburacos ímpares", true, "essas são as únicas obstruções"},
		{"Todo grafo cordal é perfeito", true, "grafos cordais têm vértices simpliciais"},
		{"O complemento de um grafo perfeito é perfeito", true, "este é o teorema dos grafos perfeitos"},
		{"Todo grafo completo é perfeito", true, "o número de clique é igual ao número cromático"},
		{"Toda árvore é perfeita", true, "árvores são bipartidas"},
		{"Um grafo perfeito é definido por número cromático no máximo 2", false, "a definição compara os números de clique e cromático"},
		{"Todo grafo é perfeito", false, "buracos ímpares são contraexemplos"},
		{"Todo buraco ímpar é perfeito", false, "um buraco ímpar precisa de 3 cores com número de clique 2"},
		{"Grafos perfeitos são exatamente os grafos planares", false, "as classes são diferentes"},
		{"Grafos cordais nunca são perfeitos", false, "eles sempre são"},
		{"Grafos bipartidos não são perfeitos", false, "eles são perfeitos"},
		{"O complemento de um grafo perfeito nunca é perfeito", false, "ele sempre é"},
		{"A perfeição não é herdada por subgrafos induzidos", false, "a definição exige todo subgrafo induzido"},
	})
}

func kuratowskiProblem() generator.Problem {
	return countGraphVerdicts("Quantas destas afirmações sobre o teorema de Kuratowski são verdadeiras?", []graphVerdict{
		{"Um grafo finito é planar exatamente quando não tem subdivisão de K_5 ou K_{3,3}", true, "este é o teorema de Kuratowski"},
		{"Uma subdivisão substitui uma aresta por um caminho", true, "novos vértices de grau dois são inseridos"},
		{"Uma subdivisão de K_{3,3} é não planar", true, "a subdivisão preserva a planaridade"},
		{"O teorema de Wagner usa menores K_5 e K_{3,3}", true, "a versão com menores da mesma obstrução"},
		{"K_{3,3} é não planar", true, "é um dos grafos proibidos"},
		{"Toda árvore é planar", true, "árvores não têm ciclos que obstruam a imersão"},
		{"Todo ciclo é planar", true, "um ciclo delimita um disco"},
		{"A subdivisão preserva a planaridade", true, "inserir vértices de grau dois não muda nada"},
		{"O teorema de Kuratowski proíbe K_4 e C_5", false, "ambos são planares"},
		{"Uma subdivisão substitui uma aresta por um triângulo", false, "ela a substitui por um caminho"},
		{"Uma subdivisão de K_{3,3} é planar", false, "a subdivisão preserva a não planaridade"},
		{"O teorema de Wagner usa K_4 e C_5", false, "ele usa K_5 e K_{3,3}"},
		{"K_5 é planar", false, "é o outro grafo proibido"},
		{"Todo grafo com cinco vértices é planar", false, "K_5 é um contraexemplo"},
		{"A subdivisão pode destruir a planaridade", false, "ela a preserva"},
		{"Todo subgrafo de K_{3,3} é planar", false, "o próprio K_{3,3} é um subgrafo"},
	})
}

func minorProblem() generator.Problem {
	return countGraphVerdicts("Quantas destas afirmações sobre menores de grafos são verdadeiras?", []graphVerdict{
		{"Um menor é obtido excluindo vértices e arestas e contraindo arestas", true, "essas são as três operações"},
		{"Subdivisão não é uma operação de menor", true, "ela adiciona vértices em vez de removê-los"},
		{"A planaridade é fechada sob tomada de menores", true, "um menor de um grafo planar é planar"},
		{"A conjectura de Hadwiger diz que número cromático k força um menor K_k", true, "está em aberto no caso geral"},
		{"Um grafo com um menor K_5 é não planar", true, "K_5 é não planar e a planaridade é fechada sob menores"},
		{"Todo subgrafo é um menor", true, "exclua as arestas fora dele"},
		{"Contrair arestas pode criar um menor K_5", true, "a contração pode fundir vértices"},
		{"A relação de menor é transitiva", true, "um menor de um menor é um menor"},
		{"Um menor é obtido apenas por subdivisão", false, "a subdivisão não é uma das operações"},
		{"Um menor é obtido adicionando arestas", false, "menores nunca adicionam arestas"},
		{"Todo menor é um subgrafo", false, "a contração pode criar arestas que não estavam presentes"},
		{"Um grafo com um menor K_5 é planar", false, "K_5 é um menor proibido"},
		{"A planaridade não é fechada sob menores", false, "ela é fechada sob menores"},
		{"A conjectura de Hadwiger é sobre conjuntos independentes", false, "ela é sobre menores completos"},
		{"Todo grafo com um menor K_3 é não planar", false, "K_3 é planar"},
		{"A exclusão de vértices não é permitida em um menor", false, "ela é uma das operações"},
	})
}

func randomThresholdProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre limiares em grafos aleatórios são verdadeiras?", []graphVerdict{
		{"Em G(n,p) toda aresta aparece independentemente com probabilidade p", true, "este é o modelo de Erdős-Rényi"},
		{"O limiar de conectividade é log n / n", true, "acima dele o grafo é conexo com alta probabilidade"},
		{"O limiar da componente gigante é 1/n", true, "uma componente de ordem linear aparece acima dele"},
		{"Acima de 1/n a maior componente tem ordem linear", true, "a componente gigante emerge"},
		{"Abaixo de log n / n há vértices isolados com alta probabilidade", true, "a conectividade falha"},
		{"Em p = 0 o grafo é vazio", true, "nenhuma aresta aparece"},
		{"Em p = 1 o grafo é completo", true, "toda aresta aparece"},
		{"O número esperado de arestas é C(n,2) p", true, "some as esperanças dos indicadores"},
		{"O modelo é definido pela probabilidade de aresta 1/n", false, "p é um parâmetro"},
		{"O limiar de conectividade é 1/n", false, "é log n / n"},
		{"O limiar da componente gigante é log n / n", false, "é 1/n"},
		{"Acima de 1/n a maior componente permanece constante", false, "ela cresce linearmente"},
		{"Abaixo de 1/n o grafo é sempre conexo", false, "ele geralmente é desconexo"},
		{"Em p = 1 o grafo é vazio", false, "ele é completo"},
		{"O número esperado de arestas é n p^2", false, "é C(n,2) p"},
		{"As arestas em G(n,p) são dependentes", false, "elas são independentes por definição"},
	})
}

func strongConnectivityProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre conectividade forte são verdadeiras?", []graphVerdict{
		{"Um dígrafo é fortemente conexo quando todo vértice alcança todos os outros", true, "esta é a definição"},
		{"A condensação de um dígrafo é um DAG", true, "um ciclo de SCCs os fundiria"},
		{"Os vértices da condensação são as componentes fortemente conexas", true, "cada componente se torna um vértice"},
		{"Inverter todas as arestas preserva a conectividade forte", true, "os caminhos se invertem junto com as arestas"},
		{"Um dígrafo tem mais de um componente fortemente conexo exatamente quando sua condensação tem mais de um vértice", true, "a condensação registra os componentes"},
		{"Um ciclo direcionado é fortemente conexo", true, "percorra o ciclo em qualquer direção"},
		{"Um único vértice é fortemente conexo", true, "ele alcança a si mesmo pelo caminho vazio"},
		{"Um dígrafo fortemente conexo tem grafo subjacente conexo", true, "a alcançabilidade implica conectividade fraca"},
		{"Um grafo subjacente conexo é suficiente para a conectividade forte", false, "um caminho de mão única é um contraexemplo"},
		{"A condensação pode conter um ciclo direcionado", false, "ela é sempre um DAG"},
		{"Inverter todas as arestas pode destruir a conectividade forte", false, "ela a preserva"},
		{"Um caminho direcionado é fortemente conexo", false, "o último vértice não consegue alcançar o primeiro"},
		{"Grau de saída positivo em todo vértice é suficiente para a conectividade forte", false, "dois ciclos disjuntos são um contraexemplo"},
		{"Todo DAG é fortemente conexo", false, "um DAG não trivial não tem ciclo direcionado"},
		{"A condensação é sempre uma árvore", false, "ela é um DAG sem essa restrição"},
		{"As direções das arestas podem ser ignoradas ao testar a conectividade forte", false, "as direções definem a alcançabilidade"},
	})
}

func topologicalSortProblem() generator.Problem {
	return countGraphVerdicts("Quantas dessas afirmações sobre ordenações topológicas são verdadeiras?", []graphVerdict{
		{"Uma ordenação topológica existe exatamente quando o dígrafo é acíclico", true, "um ciclo não admite ordem linear"},
		{"Toda aresta aponta de um vértice anterior para um posterior", true, "essa é a propriedade que a define"},
		{"O algoritmo de Kahn remove repetidamente um vértice de grau de entrada zero", true, "esse é o processo de descascamento"},
		{"Uma ordenação topológica existe exatamente quando não há ciclo direcionado", true, "as duas condições são equivalentes"},
		{"Empates entre vértices disponíveis geram ordens válidas diferentes", true, "qualquer escolha de grau de entrada zero funciona"},
		{"Um caminho direcionado tem exatamente uma ordenação topológica", true, "o caminho fixa a ordem"},
		{"Todo DAG finito tem uma fonte", true, "siga as arestas de entrada no sentido inverso"},
		{"Uma ordem topológica lista todos os vértices", true, "é uma ordem linear do conjunto de vértices"},
		{"Uma ordenação topológica existe exatamente quando o grafo é conexo", false, "a aciclicidade é a condição"},
		{"As arestas apontam dos vértices posteriores para os anteriores", false, "isso inverte a definição"},
		{"O algoritmo de Kahn remove um vértice de grau máximo", false, "ele remove o de grau de entrada zero"},
		{"Um dígrafo com um ciclo direcionado tem uma ordenação topológica", false, "o ciclo não pode ser linearizado"},
		{"Uma ordenação topológica é sempre única", false, "vértices independentes podem ser ordenados livremente"},
		{"Um DAG com uma única fonte tem uma única ordenação topológica", false, "as ramificações ainda permitem escolhas"},
		{"Uma ordenação topológica pode omitir um vértice", false, "ela lista todo o conjunto de vértices"},
		{"Todo dígrafo tem uma ordenação topológica", false, "dígrafos cíclicos não têm"},
	})
}
