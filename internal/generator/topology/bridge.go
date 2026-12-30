package topology

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

var topoBridgeKinds = map[string]string{
	"topo.basics.spaces":                    "spaces",
	"topo.connected.components":             "components",
	"topo.separation.normal":                "normal",
	"topo.algebraic.homotopy_equivalence":   "homotopy_equivalence",
	"topo.covering.universal":               "universal_cover",
	"topo.manifolds.boundary":               "manifold_boundary",
	"topo.invariant.surface_classification": "surfaces",
	"topo.compact.tychonoff":                "tychonoff",
	"topo.algebraic.degree":                 "degree",
	"topo.algebraic.mayer_vietoris":         "mayer_vietoris",
}

type topoBridgeGen struct{ kind string }

func (g *topoBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := topoBridgeOrdinal(ctx)
	switch g.kind {
	case "spaces":
		return topoSpacesProblem(o)
	case "components":
		return topoComponentsProblem(o)
	case "normal":
		return topoNormalProblem(o)
	case "homotopy_equivalence":
		return topoHomotopyEquivalenceProblem(o)
	case "universal_cover":
		return topoUniversalCoverProblem(o)
	case "manifold_boundary":
		return topoManifoldBoundaryProblem(o)
	case "surfaces":
		return topoSurfacesProblem(o)
	case "tychonoff":
		return topoTychonoffProblem(o)
	case "degree":
		return topoDegreeProblem(o)
	case "mayer_vietoris":
		return topoMayerVietorisProblem(o)
	}
	return topoBridgeProblem(o, "Quanto é 2 + 2? (digite um número)", "4", "Dois mais dois é quatro.")
}

func topoBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func topoBridgeProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer},
		KPOrdinal:   o,
	}
}

func topoBridgePow2(n int) int {
	v := 1
	for i := 0; i < n; i++ {
		v *= 2
	}
	return v
}

type topoBridgeItem struct {
	label string
	yes   bool
	note  string
}

func topoBridgeCount(o int, lead string, pool []topoBridgeItem) generator.Problem {
	const draw = 5
	var yes, no []topoBridgeItem
	for _, it := range pool {
		if it.yes {
			yes = append(yes, it)
		} else {
			no = append(no, it)
		}
	}
	count := rand.Intn(draw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if draw-count > len(no) {
		count = draw - len(no)
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
	chosen := append([]topoBridgeItem{}, yes[:count]...)
	chosen = append(chosen, no[:draw-count]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
	var parts, notes []string
	for i, it := range chosen {
		parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, it.label))
		verdict := "não"
		if it.yes {
			verdict = "sim"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", it.label, verdict, it.note))
	}
	q := fmt.Sprintf("%s\n%s\n(digite um número)", lead, strings.Join(parts, "\n"))
	ex := fmt.Sprintf("Exatamente %d dos %d itens satisfazem a condição.\n%s", count, draw, strings.Join(notes, "\n"))
	return topoBridgeProblem(o, q, strconv.Itoa(count), ex)
}

func topoSpacesProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 2 + rand.Intn(7)
		return topoBridgeProblem(o, fmt.Sprintf("A topologia discreta em um conjunto com %d pontos tem quantos conjuntos abertos? (digite um número)", n), strconv.Itoa(topoBridgePow2(n)), fmt.Sprintf("Todo subconjunto é aberto, e um conjunto com %d pontos tem %d subconjuntos.", n, topoBridgePow2(n)))
	case 2:
		n := 3 + rand.Intn(7)
		ans := topoBridgePow2(n-1) + 1
		return topoBridgeProblem(o, fmt.Sprintf("Para a topologia do ponto particular em um conjunto com %d pontos, quantos conjuntos abertos existem? (digite um número)", n), strconv.Itoa(ans), fmt.Sprintf("Um conjunto é aberto quando é vazio ou contém o ponto particular. Há %d conjuntos contendo esse ponto, mais o conjunto vazio, então %d conjuntos abertos.", topoBridgePow2(n-1), ans))
	default:
		return topoBridgeCount(o, "Quantas destas coleções de subconjuntos de um conjunto de três pontos são topologias?", []topoBridgeItem{
			{"a coleção indiscreta", true, "contém o conjunto vazio e o conjunto todo e é fechada sob uniões e interseções"},
			{"a coleção discreta", true, "contém todo subconjunto"},
			{"a coleção do ponto particular", true, "conjuntos vazios e conjuntos contendo um ponto fixo"},
			{"a coleção do ponto excluído", true, "o conjunto todo e conjuntos que omitem um ponto fixo"},
			{"a coleção de todos os subconjuntos de tamanho no máximo um, com o conjunto todo", true, "fechada sob interseções finitas e uniões arbitrárias"},
			{"uma topologia de partição", true, "uniões de blocos de uma partição"},
			{"uma coleção fechada sob uniões e interseções finitas, com conjunto vazio e conjunto todo", true, "esta é a definição de uma topologia"},
			{"a coleção obtida de uma base tomando todas as uniões", true, "a topologia gerada por uma base"},
			{"uma coleção que não contém o conjunto todo", false, "uma topologia deve conter o conjunto todo"},
			{"uma coleção que não contém o conjunto vazio", false, "uma topologia deve conter o conjunto vazio"},
			{"a coleção contendo apenas o conjunto vazio e um singleton", false, "o conjunto todo está faltando"},
			{"a coleção de dois singletons e o conjunto vazio", false, "a união dos singletons é o conjunto todo, que está faltando"},
			{"uma coleção não fechada sob união", false, "uniões arbitrárias devem permanecer na coleção"},
			{"uma coleção não fechada sob interseção", false, "interseções finitas devem permanecer na coleção"},
			{"a coleção de todos os subconjuntos não vazios", false, "o conjunto vazio está faltando"},
			{"a coleção de todos os subconjuntos próprios", false, "o conjunto todo está faltando"},
		})
	}
}

func topoComponentsProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 2 + rand.Intn(7)
		return topoBridgeProblem(o, fmt.Sprintf("Um espaço é a união disjunta de %d intervalos abertos conexos não vazios. Quantas componentes conexas ele tem? (digite um número)", k), strconv.Itoa(k), fmt.Sprintf("Cada intervalo é conexo, e intervalos disjuntos não vazios não podem estar em uma mesma componente, então há %d componentes.", k))
	case 2:
		n := 1 + rand.Intn(8)
		return topoBridgeProblem(o, fmt.Sprintf("Quantas componentes conexas tem a reta real com %d pontos distintos removidos? (digite um número)", n), strconv.Itoa(n+1), fmt.Sprintf("Remover %d pontos corta a reta em %d intervalos abertos, um a mais que o número de pontos removidos.", n, n+1))
	default:
		k := 2 + rand.Intn(4)
		m := 2 + rand.Intn(4)
		return topoBridgeProblem(o, fmt.Sprintf("Um espaço tem %d componentes conexas e outro tem %d. Quantas componentes conexas tem o produto deles? (digite um número)", k, m), strconv.Itoa(k*m), fmt.Sprintf("Um produto é conexo exatamente quando ambos os fatores são conexos, então a contagem de componentes se multiplica: %d vezes %d é %d.", k, m, k*m))
	}
}

func topoNormalProblem(o int) generator.Problem {
	switch o {
	case 1:
		return topoBridgeCount(o, "Quantos destes espaços são normais?", []topoBridgeItem{
			{"a reta real com a topologia usual", true, "espaços métricos são normais"},
			{"o intervalo fechado", true, "um espaço de Hausdorff compacto é normal"},
			{"o espaço euclidiano n-dimensional", true, "espaços métricos são normais"},
			{"o conjunto de Cantor", true, "espaços de Hausdorff compactos são normais"},
			{"um espaço discreto", true, "todo subconjunto é aberto e fechado, então conjuntos fechados disjuntos se separam"},
			{"os inteiros com a métrica usual", true, "espaços métricos são normais"},
			{"qualquer espaço compacto de Hausdorff", true, "compacto de Hausdorff implica normal"},
			{"a reta real com a topologia cofinita", true, "uma família fechada finita separa porque o espaço é T1 e o complementar de um conjunto finito é aberto"},
			{"o plano de Sorgenfrey", false, "o produto de duas retas de Sorgenfrey é o exemplo padrão de espaço não normal"},
			{"os racionais com a topologia usual", false, "os racionais não formam um espaço de Baire e a normalidade falha na demonstração usual"},
			{"os irracionais com a topologia usual", false, "os irracionais não são normais na topologia induzida"},
			{"o plano de Niemytzki", false, "este é um plano de Moore não normal clássico"},
			{"o espaço dos ordinais enumeráveis com a topologia da ordem", false, "o produto consigo mesmo não é normal"},
			{"a reta real com a topologia do ponto particular", false, "a topologia do ponto particular não é de Hausdorff nem normal"},
			{"a reta real com a topologia do ponto excluído", false, "a topologia do ponto excluído não é de Hausdorff nem normal"},
			{"a reta de Sorgenfrey ao quadrado com a topologia da caixa", false, "o produto caixa falha a normalidade"},
		})
	case 2:
		return topoBridgeCount(o, "Quantas dessas afirmações sobre espaços normais são verdadeiras?", []topoBridgeItem{
			{"conjuntos fechados disjuntos têm vizinhanças abertas disjuntas", true, "esta é a definição"},
			{"um espaço normal T1 admite funções de Urysohn", true, "lema de Urysohn"},
			{"espaços métricos são normais", true, "espaços métricos são perfeitamente normais"},
			{"espaços de Hausdorff compactos são normais", true, "um teorema de separação padrão"},
			{"subespaços fechados de espaços normais são normais", true, "a normalidade é herdada por subespaços fechados"},
			{"espaços normais admitem extensões de Tietze", true, "o teorema da extensão de Tietze vale para espaços normais"},
			{"produtos finitos de espaços normais são normais", false, "a normalidade não é finitamente produtiva"},
			{"produtos arbitrários de espaços normais são normais", false, "a normalidade não é produtiva"},
			{"todo espaço normal é de Hausdorff", false, "a normalidade por si só não implica Hausdorff"},
			{"todo espaço normal é metrizável", false, "existem muitos espaços normais não metrizáveis"},
			{"subespaços abertos de espaços normais são normais", false, "a normalidade não é hereditária para subespaços abertos"},
			{"quocientes de espaços normais são normais", false, "a normalidade não é fechada por quociente"},
			{"espaços normais são compactos", false, "normalidade e compacidade são independentes"},
			{"espaços normais são conexos", false, "um espaço discreto de dois pontos é normal e desconexo"},
			{"espaços normais têm bases enumeráveis", false, "a segunda enumerabilidade é uma hipótese mais forte"},
			{"espaços normais são conexos por caminhos", false, "a normalidade nada diz sobre caminhos"},
		})
	default:
		return topoBridgeCount(o, "Quantas dessas implicações sobre normalidade são verdadeiras?", []topoBridgeItem{
			{"métrico implica normal", true, "todo espaço métrico é normal"},
			{"compacto de Hausdorff implica normal", true, "espaços de Hausdorff compactos são normais"},
			{"normal T1 implica completamente regular", true, "espaços normais T1 são T4 e, portanto, completamente regulares"},
			{"subespaço fechado de normal implica normal", true, "subespaços fechados herdam a normalidade"},
			{"normal mais segundo enumerável implica metrizável", true, "o teorema de metrização de Urysohn"},
			{"normal T1 com base enumerável é separável", true, "segundo enumerável implica separável"},
			{"normal implica Hausdorff", false, "o espaço indiscreto de dois pontos é normal e não é de Hausdorff"},
			{"normal implica compacto", false, "a reta real é normal e não é compacta"},
			{"normal implica segundo enumerável", false, "a reta de Sorgenfrey é normal e não é segundo enumerável"},
			{"normal implica conexo", false, "um espaço discreto de dois pontos é normal e desconexo"},
			{"normal implica conexo por caminhos", false, "normalidade não controla caminhos"},
			{"normal implica localmente compacto", false, "os racionais não são localmente compactos"},
			{"normal implica metrizável", false, "a reta de Sorgenfrey é um contraexemplo"},
			{"normal implica paracompacto", false, "paracompacidade é uma hipótese separada"},
			{"normal implica Lindelöf", false, "a reta de Sorgenfrey é normal e não é Lindelöf"},
			{"normal implica separável", false, "a reta de Sorgenfrey é normal e não é separável"},
		})
	}
}

func topoHomotopyEquivalenceProblem(o int) generator.Problem {
	switch o {
	case 1:
		return topoBridgeCount(o, "Quantos desses espaços são contráteis?", []topoBridgeItem{
			{"a reta real", true, "ela se retrai por deformação a um ponto"},
			{"o espaço euclidiano n-dimensional", true, "ela é convexa"},
			{"o intervalo fechado", true, "ela é convexa"},
			{"o disco unitário fechado", true, "ela é convexa"},
			{"um único ponto", true, "a identidade já é constante"},
			{"um cone sobre qualquer espaço", true, "um cone se retrai por deformação ao seu vértice"},
			{"uma árvore", true, "uma árvore se retrai por deformação a qualquer vértice"},
			{"a bola unitária fechada no espaço euclidiano", true, "ela é convexa"},
			{"a circunferência", false, "seu grupo fundamental é os inteiros"},
			{"a esfera bidimensional", false, "seu segundo grupo de homologia é não nulo"},
			{"o toro", false, "seu grupo fundamental é abeliano livre de posto dois"},
			{"o plano projetivo real", false, "seu grupo fundamental tem ordem dois"},
			{"um buquê de duas circunferências", false, "seu grupo fundamental é livre de posto dois"},
			{"dois pontos disjuntos", false, "é desconexo"},
			{"a coroa circular", false, "tem o tipo de homotopia de um círculo"},
			{"a faixa de Möbius", false, "retrai por deformação a um círculo"},
		})
	case 2:
		return topoBridgeCount(o, "Quantos desses pares de espaços são homotopicamente equivalentes?", []topoBridgeItem{
			{"a reta real e um ponto", true, "a reta é contrátil"},
			{"o intervalo fechado e um ponto", true, "o intervalo é contrátil"},
			{"o círculo e o plano perfurado", true, "o plano perfurado retrai por deformação ao círculo"},
			{"o círculo e a coroa circular", true, "a coroa circular retrai por deformação ao seu círculo central"},
			{"o círculo e o cilindro", true, "o cilindro retrai por deformação a um círculo"},
			{"a faixa de Möbius e o círculo", true, "a faixa retrai por deformação ao seu núcleo"},
			{"a esfera bidimensional e o espaço tridimensional perfurado", true, "o espaço tridimensional perfurado retrai por deformação à esfera"},
			{"o toro e o produto de dois círculos", true, "eles são homeomorfos"},
			{"o círculo e a esfera bidimensional", false, "seus grupos fundamentais diferem"},
			{"o toro e o círculo", false, "seus grupos fundamentais diferem"},
			{"o plano projetivo real e a esfera bidimensional", false, "seus grupos fundamentais diferem"},
			{"um buquê de dois círculos e um círculo", false, "seus grupos fundamentais têm postos diferentes"},
			{"um buquê de dois círculos e um buquê de três círculos", false, "os postos diferem"},
			{"o círculo e o intervalo fechado", false, "um tem grupo fundamental não trivial"},
			{"dois pontos e um ponto", false, "suas quantidades de componentes diferem"},
			{"a esfera bidimensional e o complemento de um ponto no espaço tridimensional", true, "o complemento se retrai por deformação a uma esfera"},
		})
	default:
		return topoBridgeCount(o, "Quantas dessas propriedades são preservadas por equivalência homotópica?", []topoBridgeItem{
			{"o grupo fundamental", true, "equivalências homotópicas induzem isomorfismos"},
			{"o primeiro grupo de homologia", true, "a homologia é invariante homotópico"},
			{"o anel de cohomologia", true, "a cohomologia é invariante homotópico"},
			{"a característica de Euler", true, "ela é calculada a partir da homologia"},
			{"connectedness", true, "uma equivalência homotópica é contínua e tem inversa contínua a menos de homotopia"},
			{"conexidade por caminhos", true, "caminhos podem ser transportados ao longo da equivalência"},
			{"cohomologia de suporte compacto para aplicações próprias", true, "equivalências homotópicas próprias a preservam"},
			{"os grupos de homotopia superiores", true, "eles são invariantes homotópicos"},
			{"compactness", false, "a reta real é homotopicamente equivalente a um ponto"},
			{"o diâmetro métrico", false, "a reta e um ponto têm diâmetros diferentes"},
			{"cardinality", false, "uma equivalência homotópica não precisa ser injetiva"},
			{"dimension", false, "o intervalo e um ponto têm dimensões diferentes"},
			{"completude métrica", false, "o intervalo aberto é homotopicamente equivalente a um ponto"},
			{"a propriedade de ser uma variedade", false, "o buquê de dois círculos não é uma variedade"},
			{"a propriedade de ser um grupo", false, "equivalência homotópica não é uma operação algébrica"},
			{"o valor exato da função distância", false, "a homotopia ignora a escala métrica"},
		})
	}
}

func topoUniversalCoverProblem(o int) generator.Problem {
	switch o {
	case 1:
		return topoBridgeCount(o, "Quantas dessas descrições do recobrimento universal estão corretas?", []topoBridgeItem{
			{"o recobrimento universal do círculo é a reta real", true, "a aplicação exponencial é o recobrimento"},
			{"o recobrimento universal do toro é o plano", true, "o plano recobre o toro pela ação do reticulado"},
			{"o recobrimento universal da esfera bidimensional é a esfera bidimensional", true, "a esfera é simplesmente conexa"},
			{"o recobrimento universal do plano projetivo é a esfera bidimensional", true, "o quociente antipodal dá o plano projetivo"},
			{"o recobrimento universal do espaço projetivo real n-dimensional é a esfera n-dimensional", true, "o recobrimento duplo é universal para n pelo menos dois"},
			{"o recobrimento universal de um espaço simplesmente conexo é ele mesmo", true, "a identidade é um recobrimento universal"},
			{"o recobrimento universal do plano perfurado é o plano", true, "a aplicação exponencial recobre o plano perfurado"},
			{"o recobrimento universal do anel aberto é o plano", true, "o anel tem o tipo de homotopia de um círculo"},
			{"o recobrimento universal do círculo é o círculo", false, "o círculo não é simplesmente conexo"},
			{"o recobrimento universal do toro é o toro", false, "o toro não é simplesmente conexo"},
			{"o recobrimento universal do plano projetivo é o plano projetivo", false, "o plano projetivo não é simplesmente conexo"},
			{"o recobrimento universal da esfera bidimensional é o plano", false, "a esfera já é simplesmente conexa"},
			{"o recobrimento universal da garrafa de Klein é a garrafa de Klein", false, "a garrafa de Klein não é simplesmente conexa"},
			{"o recobrimento universal da faixa de Möbius é a faixa de Möbius", false, "a faixa não é simplesmente conexa"},
			{"o recobrimento universal de um ponto é o círculo", false, "um ponto é simplesmente conexo"},
			{"o recobrimento universal da reta real é o círculo", false, "a aplicação de recobrimento vai no sentido contrário"},
		})
	case 2:
		return topoBridgeCount(o, "Quantas dessas afirmações sobre espaços de recobrimento são verdadeiras?", []topoBridgeItem{
			{"uma aplicação de recobrimento é um homeomorfismo local", true, "isso faz parte da definição"},
			{"as fibras de uma aplicação de recobrimento são discretas", true, "vizinhanças uniformemente recobertas dão fibras discretas"},
			{"um recobrimento universal é simplesmente conexo", true, "esta é a propriedade que o define"},
			{"o recobrimento universal existe para espaços conexos, localmente conexos por caminhos e semilocalmente simplesmente conexos", true, "o teorema de existência padrão"},
			{"as transformações de recobrimento de um recobrimento universal formam um grupo isomorfo ao grupo fundamental", true, "o grupo de recobrimento é o grupo fundamental"},
			{"um recobrimento de uma base conexa tem fibras de mesma cardinalidade", true, "as folhas são localmente constantes"},
			{"o recobrimento universal de um produto é o produto dos recobrimentos universais", true, "aplicações de recobrimento são compatíveis com produtos"},
			{"um recobrimento conexo de um espaço simplesmente conexo é um homeomorfismo", true, "o grupo fundamental é trivial"},
			{"toda aplicação localmente homeomorfa é uma aplicação de recobrimento", false, "a inclusão de um intervalo aberto no plano é um contraexemplo"},
			{"toda aplicação de recobrimento tem fibras finitas", false, "a reta real recobre a circunferência com fibras infinitas"},
			{"todo espaço tem um recobrimento universal", false, "o brinco havaiano é um contraexemplo padrão"},
			{"uma aplicação de recobrimento é injetora", false, "a aplicação exponencial não é injetora"},
			{"o recobrimento universal do círculo é o círculo", false, "o círculo não é simplesmente conexo"},
			{"recobrimentos preservam o grupo fundamental", false, "a aplicação induzida é injetora, não um isomorfismo em geral"},
			{"todo recobrimento é regular", false, "recobrimentos regulares correspondem a subgrupos normais"},
			{"o recobrimento universal do plano projetivo é a circunferência", false, "é a esfera bidimensional"},
		})
	default:
		return topoBridgeCount(o, "Quantas dessas afirmações sobre transformações de recobrimento são verdadeiras?", []topoBridgeItem{
			{"uma transformação de recobrimento comuta com a aplicação de recobrimento", true, "esta é a definição"},
			{"as transformações de recobrimento formam um grupo sob composição", true, "a composição de duas transformações de recobrimento é uma transformação de recobrimento"},
			{"o grupo de recobrimento age livremente em um recobrimento universal", true, "uma transformação de recobrimento não trivial não tem ponto fixo"},
			{"o grupo de recobrimento de um recobrimento universal é isomorfo ao grupo fundamental", true, "a correspondência padrão"},
			{"o quociente pelo grupo de recobrimento recupera a base", true, "a aplicação de recobrimento é a aplicação quociente"},
			{"um recobrimento regular corresponde a um subgrupo normal", true, "o grupo de recobrimento age transitivamente sobre as fibras exatamente então"},
			{"o grupo de recobrimento do recobrimento universal do círculo é os inteiros", true, "translações por inteiros"},
			{"o grupo de recobrimento do recobrimento universal do toro é o reticulado inteiro", true, "translações por vetores do reticulado"},
			{"todo homeomorfismo do recobrimento é uma transformação de recobrimento", false, "ele deve comutar com a aplicação de recobrimento"},
			{"o grupo de recobrimento é sempre trivial", false, "o círculo tem um grupo de recobrimento não trivial"},
			{"o grupo de recobrimento é sempre finito", false, "o recobrimento universal do círculo tem grupo de recobrimento infinito"},
			{"o grupo de recobrimento é sempre abeliano", false, "é o grupo fundamental, que não precisa ser abeliano"},
			{"as transformações de recobrimento preservam a fibra ponto a ponto", false, "uma ação livre move pontos entre folhas"},
			{"o grupo de recobrimento do recobrimento universal da esfera bidimensional é os inteiros", false, "a esfera é simplesmente conexa"},
			{"o grupo de recobrimento do recobrimento universal do plano projetivo é trivial", false, "ele tem ordem dois"},
			{"todo recobrimento é universal", false, "o recobrimento identidade de um espaço que não é simplesmente conexo não é universal"},
		})
	}
}

func topoManifoldBoundaryProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(6)
		return topoBridgeProblem(o, fmt.Sprintf("O cubo unitário fechado no espaço %d-dimensional é uma variedade com bordo de qual dimensão? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("O cubo é localmente homeomorfo a um semi-espaço em %d dimensões, então sua dimensão é %d.", n, n))
	case 2:
		n := 1 + rand.Intn(8)
		return topoBridgeProblem(o, fmt.Sprintf("Quantas faces de bordo tem o cubo unitário fechado no espaço %d-dimensional? (digite um número)", n), strconv.Itoa(2*n), fmt.Sprintf("Há duas faces para cada direção coordenada, então o cubo tem 2 vezes %d, que é %d, faces de bordo.", n, 2*n))
	default:
		n := 2 + rand.Intn(7)
		return topoBridgeProblem(o, fmt.Sprintf("O bordo da bola unitária fechada no espaço %d-dimensional é uma esfera de qual dimensão? (digite um número)", n), strconv.Itoa(n-1), fmt.Sprintf("A bola é %d-dimensional, então seu bordo tem dimensão uma a menos, ou seja, %d.", n, n-1))
	}
}

func topoSurfacesProblem(o int) generator.Problem {
	switch o {
	case 1:
		g := rand.Intn(9)
		chi := 2 - 2*g
		return topoBridgeProblem(o, fmt.Sprintf("Qual é a característica de Euler da superfície fechada orientável de gênero %d? (digite um número)", g), strconv.Itoa(chi), fmt.Sprintf("A característica de Euler de uma superfície orientável de gênero %d é 2 menos 2 vezes %d, que é %d.", g, g, chi))
	case 2:
		k := 1 + rand.Intn(9)
		chi := 2 - k
		return topoBridgeProblem(o, fmt.Sprintf("Qual é a característica de Euler da superfície fechada não orientável com %d crosscaps? (digite um número)", k), strconv.Itoa(chi), fmt.Sprintf("A característica de Euler de uma superfície não orientável com %d crosscaps é 2 menos %d, que é %d.", k, k, chi))
	default:
		g := rand.Intn(6)
		h := rand.Intn(6)
		return topoBridgeProblem(o, fmt.Sprintf("A soma conexa de uma superfície orientável de gênero %d e uma de gênero %d tem qual gênero? (digite um número)", g, h), strconv.Itoa(g+h), fmt.Sprintf("A soma conexa adiciona gêneros, então o resultado tem gênero %d mais %d, que é %d.", g, h, g+h))
	}
}

func topoTychonoffProblem(o int) generator.Problem {
	switch o {
	case 1:
		return topoBridgeCount(o, "Quantos destes produtos são compactos?", []topoBridgeItem{
			{"um produto finito de intervalos fechados", true, "teorema de Tychonoff"},
			{"um produto arbitrário de intervalos fechados", true, "teorema de Tychonoff para produtos arbitrários"},
			{"o cubo de Hilbert", true, "um produto enumerável de intervalos compactos"},
			{"um produto de espaços de Hausdorff compactos", true, "a compacidade é produtiva"},
			{"o produto de dois círculos", true, "o toro é compacto"},
			{"o produto de finitos espaços compactos", true, "o caso finito é elementar"},
			{"o produto de enumeráveis espaços compactos", true, "o caso enumerável segue de Tychonoff"},
			{"o produto de qualquer família de espaços compactos", true, "o teorema completo"},
			{"um produto infinito de intervalos abertos", false, "intervalos abertos não são compactos"},
			{"o produto da reta real com ela mesma", false, "o plano não é compacto"},
			{"um produto infinito de espaços não compactos", false, "um fator não compacto torna o produto não compacto"},
			{"o produto de enumeráveis cópias da reta real", false, "o produto não é compacto"},
			{"o produto caixa de enumeráveis espaços compactos", false, "a topologia caixa é mais fina e pode falhar a compacidade"},
			{"o produto de um espaço compacto com um intervalo aberto", false, "o intervalo aberto não é compacto"},
			{"o produto dos inteiros com a topologia usual e um ponto", false, "os inteiros não são compactos"},
			{"o produto de dois discos abertos", false, "discos abertos não são compactos"},
		})
	case 2:
		return topoBridgeCount(o, "Quantas dessas afirmações sobre o teorema de Tychonoff são verdadeiras?", []topoBridgeItem{
			{"um produto arbitrário de espaços compactos é compacto", true, "o teorema"},
			{"a topologia produto é a topologia usada no teorema", true, "a topologia caixa não funciona"},
			{"o teorema é equivalente ao axioma da escolha", true, "sobre os axiomas usuais da teoria dos conjuntos"},
			{"o caso finito é elementar", true, "segue do lema do tubo"},
			{"o teorema se aplica a grupos profinitos", true, "eles são limites inversos de grupos finitos"},
			{"os espaços de Stone são compactos pelo teorema", true, "eles são subespaços fechados de produtos de espaços de dois pontos"},
			{"o cubo de Hilbert é compacto", true, "um produto enumerável de intervalos"},
			{"o teorema fornece a compacidade de produtos arbitrários de esferas", true, "as esferas são compactas"},
			{"o teorema vale para a topologia da caixa", false, "a topologia da caixa é mais fina"},
			{"o teorema exige que o produto seja finito", false, "o teorema trata especificamente de produtos arbitrários"},
			{"o teorema exige metrizabilidade", false, "nenhuma métrica é necessária"},
			{"o teorema falha para produtos não enumeráveis", false, "vale para produtos arbitrários"},
			{"o teorema é consequência da compacidade dos fatores", false, "é o contrário para produtos"},
			{"o teorema se aplica apenas a espaços de Hausdorff", false, "a compacidade sozinha é suficiente"},
			{"o teorema implica que todo espaço compacto é metrizável", false, "a compacidade não implica metrizabilidade"},
			{"o teorema é falso para produtos de dois espaços compactos", false, "o caso finito é verdadeiro"},
		})
	default:
		return topoBridgeCount(o, "Quantas dessas afirmações sobre a propriedade da interseção finita são verdadeiras?", []topoBridgeItem{
			{"a compacidade é equivalente à propriedade da interseção finita para famílias de fechados", true, "o critério padrão"},
			{"uma família com a propriedade da interseção finita tem interseção não vazia em um espaço compacto", true, "este é o critério"},
			{"a propriedade da interseção finita diz respeito a subfamílias finitas", true, "apenas interseções finitas precisam ser não vazias"},
			{"o teorema de Tychonoff pode ser provado com a propriedade da interseção finita", true, "a prova usual estende uma família e usa pontos de acumulação de coordenadas"},
			{"uma sequência encaixada de conjuntos fechados não vazios em um espaço compacto tem interseção não vazia", true, "é uma família com a propriedade da interseção finita"},
			{"o critério se aplica a famílias arbitrárias de conjuntos fechados", true, "nenhuma enumerabilidade é necessária"},
			{"o critério falha em espaços não compactos", false, "a reta real tem uma família encaixada de raios fechados com interseção vazia"},
			{"a propriedade da interseção finita por si só implica compacidade", false, "o espaço deve ser compacto para a conclusão"},
			{"o critério exige que a família seja enumerável", false, "famílias arbitrárias são permitidas"},
			{"o critério exige conjuntos abertos", false, "ele é enunciado para conjuntos fechados"},
			{"o critério é equivalente à conexidade", false, "ele caracteriza a compacidade"},
			{"o critério falha para espaços de Hausdorff", false, "ele vale em todo espaço compacto"},
			{"o critério precisa que os conjuntos sejam encaixados", false, "o encaixe é apenas um caso especial"},
			{"o critério precisa que os conjuntos sejam abertos", false, "conjuntos fechados são usados"},
			{"o critério é falso em espaços métricos compactos", false, "espaços métricos compactos são compactos"},
			{"o critério só se aplica a espaços finitos", false, "ele se aplica a todos os espaços compactos"},
		})
	}
}

func topoDegreeProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 1 + rand.Intn(9)
		return topoBridgeProblem(o, fmt.Sprintf("A aplicação do círculo nele mesmo que leva z a z elevado a %d tem qual grau? (digite um número)", k), strconv.Itoa(k), fmt.Sprintf("A aplicação dá %d voltas no círculo no sentido positivo, então seu grau é %d.", k, k))
	case 2:
		k := 1 + rand.Intn(5)
		m := 1 + rand.Intn(5)
		return topoBridgeProblem(o, fmt.Sprintf("Uma aplicação do círculo tem grau %d e outra tem grau %d. Qual é o grau da composição delas? (digite um número)", k, m), strconv.Itoa(k*m), fmt.Sprintf("O grau é multiplicativo sob composição: %d vezes %d é %d.", k, m, k*m))
	default:
		k := 1 + rand.Intn(8)
		return topoBridgeProblem(o, fmt.Sprintf("A aplicação do círculo nele mesmo que leva z ao conjugado de z elevado a %d tem qual grau? (digite um número)", k), strconv.Itoa(-k), fmt.Sprintf("A conjugação inverte a orientação, então o grau é o negativo de %d, que é %d.", k, -k))
	}
}

func topoMayerVietorisProblem(o int) generator.Problem {
	switch o {
	case 1:
		a := rand.Intn(9)
		b := rand.Intn(9)
		c := rand.Intn(9)
		return topoBridgeProblem(o, fmt.Sprintf("Um espaço X é a união de A e B. As características de Euler são chi(A)=%d, chi(B)=%d e chi(A interseção B)=%d. Qual é chi(X)? (digite um número)", a, b, c), strconv.Itoa(a+b-c), fmt.Sprintf("A característica de Euler é aditiva sobre a união com a interseção subtraída: %d mais %d menos %d é %d.", a, b, c, a+b-c))
	case 2:
		k := 1 + rand.Intn(6)
		return topoBridgeProblem(o, fmt.Sprintf("A e B são contráteis e sua interseção tem a homologia da esfera de dimensão %d. Qual é o posto da homologia reduzida da união delas em grau %d? (digite um número)", k, k), "1", fmt.Sprintf("A sequência de Mayer-Vietoris identifica a homologia reduzida da união em grau %d com a homologia reduzida da esfera de dimensão %d, que tem posto 1.", k, k))
	default:
		return topoBridgeCount(o, "Quantas destas afirmações sobre a sequência de Mayer-Vietoris são verdadeiras?", []topoBridgeItem{
			{"ela relaciona a homologia de uma união com a homologia das partes", true, "este é o propósito da sequência"},
			{"ela se aplica a uma cobertura aberta do espaço", true, "os interiores devem cobrir o espaço"},
			{"o homomorfismo de conexão abaixa o grau em um", true, "ela vai de H_n da união para H_{n-1} da interseção"},
			{"ela é natural em relação a aplicações de coberturas", true, "a sequência é natural"},
			{"ela calcula a homologia do toro a partir de dois cilindros", true, "um exemplo padrão"},
			{"ela calcula a homologia de um buquê", true, "a homologia reduzida é a soma direta"},
			{"a sequência é exata", true, "ela é uma sequência exata longa"},
			{"ela funciona para qualquer teoria de homologia que satisfaça os axiomas", true, "a construção é axiomática"},
			{"ela se aplica a coberturas fechadas arbitrárias", false, "os conjuntos precisam ser excisivos ou abertos"},
			{"a aplicação de conexão eleva o grau em um", false, "em homologia ela abaixa o grau"},
			{"a sequência é curta e tem apenas três termos", false, "ela é uma sequência exata longa"},
			{"ela calcula grupos de homotopia diretamente", false, "ela é uma sequência de homologia"},
			{"ela exige que a interseção seja vazia", false, "o termo da interseção é essencial"},
			{"ela exige que as partes sejam contráteis", false, "as partes podem ser arbitrárias"},
			{"ela só funciona para superfícies", false, "ela funciona em todas as dimensões"},
			{"ela é independente da cobertura", false, "as aplicações dependem da cobertura escolhida"},
		})
	}
}
