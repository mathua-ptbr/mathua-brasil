package statistics

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The statistics batch used to ask recognition questions: a definition with
// three paraphrases beside it. These builders replace them with count problems
// over a pool of statements, so the answer has to be computed from the
// statements rather than matched against a remembered phrase. Each pool holds
// sixteen statements, eight true and eight false, and the answer is drawn
// uniformly from zero to eight before the statements are chosen.

type statVerdict struct {
	label string
	yes   bool
	note  string
}

const statDraw = 8

func countStatVerdicts(lead string, pool []statVerdict) generator.Problem {
	var yes, no []statVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}

	question := ""
	chosen := make([]statVerdict, 0, statDraw)
	count := 0
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(statDraw + 1)
		yesCopy := append([]statVerdict(nil), yes...)
		noCopy := append([]statVerdict(nil), no...)
		rand.Shuffle(len(yesCopy), func(i, j int) { yesCopy[i], yesCopy[j] = yesCopy[j], yesCopy[i] })
		rand.Shuffle(len(noCopy), func(i, j int) { noCopy[i], noCopy[j] = noCopy[j], noCopy[i] })
		chosen = append(chosen[:0], yesCopy[:count]...)
		chosen = append(chosen, noCopy[:statDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " "))
		if !strings.Contains(question, fmt.Sprintf("%d", count)) {
			break
		}
	}

	notes := make([]string, len(chosen))
	for i, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes[i] = fmt.Sprintf("%s: %s. %s", v.label, verdict, v.note)
	}

	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras. %s", count, statDraw, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func hypothesisProblem() generator.Problem {
	pool := []statVerdict{
		{"A hipótese nula é a afirmação padrão que o teste examina.", true, "É a linha de base com a qual os dados são comparados."},
		{"A hipótese alternativa é a afirmação aceita quando a nula é rejeitada.", true, "Ela indica o afastamento que o teste tem poder para detectar."},
		{"O nível de significância alfa limita a taxa de erro de tipo I.", true, "Alfa é fixado antes de os dados chegarem."},
		{"Um teste unilateral concentra sua região de rejeição em uma cauda.", true, "Isso aumenta o poder naquela direção e ignora a outra."},
		{"A estatística de teste padroniza a estimativa em relação ao valor nulo.", true, "Uma estatística z ou t mede a diferença em unidades de erro padrão."},
		{"Um valor-p abaixo de alfa leva à rejeição da hipótese nula.", true, "O resultado cai na região de rejeição nesse nível."},
		{"A hipótese nula frequentemente afirma que não há efeito ou diferença.", true, "Esta é a linha de base usual em um teste de significância."},
		{"As hipóteses são escolhidas antes de os dados serem examinados.", true, "Escolher depois de ver os dados invalida o valor-p."},
		{"A hipótese nula é a afirmação que o pesquisador espera provar.", false, "Isso geralmente é a alternativa; a nula é a linha de base."},
		{"A hipótese alternativa é sempre bilateral.", false, "Ela pode ser unilateral quando apenas uma direção importa."},
		{"Alfa é a probabilidade de que a hipótese nula seja verdadeira.", false, "Alfa é uma taxa de erro escolhida pelo pesquisador, não uma probabilidade a posteriori."},
		{"O valor-p é a probabilidade de que a hipótese nula seja verdadeira.", false, "Ele é calculado assumindo a hipótese nula e mede a compatibilidade com ela."},
		{"Um alfa maior torna a rejeição da hipótese nula mais difícil.", false, "Um alfa maior amplia a região de rejeição e torna a rejeição mais fácil."},
		{"A estatística de teste mede o tamanho da amostra.", false, "Ela mede a distância entre a estimativa e o valor nulo."},
		{"Um teste unilateral dobra a taxa de erro de tipo I.", false, "Ele mantém alfa fixo e move toda a região de rejeição para uma cauda."},
		{"As hipóteses podem ser alteradas depois de ver os dados.", false, "Isso é p-hacking e destrói o significado do valor-p."},
	}
	return countStatVerdicts("Quantas dessas afirmações sobre testes de hipóteses são verdadeiras?", pool)
}

func pValueProblem() generator.Problem {
	pool := []statVerdict{
		{"Um valor-p é a probabilidade, sob a hipótese nula, de dados pelo menos tão extremos quanto os observados.", true, "O cálculo assume a hipótese nula."},
		{"Um valor-p pequeno é evidência contra a hipótese nula.", true, "Dados improváveis contam contra o modelo que os tornou improváveis."},
		{"Um valor-p abaixo de alfa leva à rejeição da hipótese nula.", true, "O resultado observado está na região de rejeição."},
		{"Um valor-p bilateral conta as duas caudas da distribuição nula.", true, "Desvios em qualquer direção contam como evidência."},
		{"Um valor-p não é a probabilidade de a hipótese nula ser verdadeira.", true, "Ele condiciona à hipótese nula em vez de atribuir-lhe uma probabilidade."},
		{"Um resultado com p igual a 0,20 em alfa 0,05 leva a não rejeitar a hipótese nula.", true, "O valor-p está acima do limiar."},
		{"O valor-p é calculado a partir da estatística de teste e de sua distribuição nula.", true, "É uma probabilidade de cauda dessa distribuição."},
		{"Um valor-p menor é evidência mais forte contra a hipótese nula.", true, "Dados mais extremos são menos compatíveis com a hipótese nula."},
		{"Um valor-p é a probabilidade de a hipótese nula ser verdadeira.", false, "Essa é uma interpretação equivocada comum; o valor-p condiciona à hipótese nula."},
		{"Um valor-p é a probabilidade de a hipótese alternativa ser verdadeira.", false, "O valor-p não diz nada diretamente sobre a hipótese alternativa."},
		{"Um valor-p acima de alfa prova que a hipótese nula é verdadeira.", false, "Não rejeitar não é o mesmo que provar a hipótese nula."},
		{"Um valor-p bilateral conta apenas a cauda superior.", false, "Ambas as caudas contribuem para um valor-p bilateral."},
		{"Um valor-p mede o tamanho do efeito.", false, "Um efeito minúsculo em uma amostra grande ainda pode produzir um valor-p pequeno."},
		{"Um resultado com p igual a 0,03 em alfa 0,05 não é estatisticamente significativo.", false, "Ele está abaixo de alfa e, portanto, é significativo nesse nível."},
		{"O valor-p é a mesma quantidade que alfa.", false, "Alfa é escolhido antecipadamente; o valor-p é calculado a partir dos dados."},
		{"Um valor-p grande prova que a hipótese alternativa é falsa.", false, "Ele apenas significa que os dados são compatíveis com a hipótese nula."},
	}
	return countStatVerdicts("Quantas dessas afirmações sobre valores-p são verdadeiras?", pool)
}

func typeErrorProblem() generator.Problem {
	pool := []statVerdict{
		{"Um erro de tipo I rejeita uma hipótese nula verdadeira.", true, "Este é o alarme falso, que ocorre à taxa alfa."},
		{"Um erro de tipo II não rejeita uma hipótese nula falsa.", true, "Esta é a detecção perdida."},
		{"O poder é um menos a taxa de erro de tipo II.", true, "O poder mede a chance de detectar um efeito real."},
		{"Diminuir alfa mantendo o tamanho da amostra fixo aumenta a taxa de erro de tipo II.", true, "Um limiar mais rigoroso torna as detecções perdidas mais prováveis."},
		{"O poder aumenta quando o tamanho da amostra aumenta.", true, "Mais dados reduzem o erro padrão."},
		{"O poder aumenta quando o tamanho do efeito aumenta.", true, "Um sinal maior é mais fácil de distinguir do ruído."},
		{"A taxa de erro de tipo I é alfa.", true, "Alfa é definido como a taxa máxima de falso alarme."},
		{"O poder é a probabilidade de rejeitar uma hipótese nula falsa.", true, "Este é o complemento da taxa de erro de tipo II."},
		{"Um erro de tipo I deixa de rejeitar uma hipótese nula falsa.", false, "Isso é um erro de tipo II."},
		{"Um erro de tipo II rejeita uma hipótese nula verdadeira.", false, "Isso é um erro de tipo I."},
		{"O poder é igual a alfa.", false, "O poder é um menos beta, não o nível de significância."},
		{"Reduzir alfa diminui os dois tipos de erro.", false, "Isso troca menos erros de tipo I por mais erros de tipo II."},
		{"O poder cai quando o tamanho da amostra aumenta.", false, "Mais dados aumentam o poder."},
		{"O poder cai quando o tamanho de efeito aumenta.", false, "Um efeito maior é mais fácil de detectar."},
		{"A taxa de erro de tipo I é beta.", false, "Beta é a taxa de erro de tipo II."},
		{"O poder é a probabilidade de aceitar uma hipótese nula verdadeira.", false, "O poder diz respeito a rejeitar uma hipótese nula falsa."},
	}
	return countStatVerdicts("Quantas dessas afirmações sobre erros e poder são verdadeiras?", pool)
}

func nonparametricProblem() generator.Problem {
	pool := []statVerdict{
		{"O teste dos sinais usa a distribuição binomial com probabilidade um meio sob a hipótese nula.", true, "Cada par tem a mesma probabilidade de favorecer qualquer um dos lados."},
		{"O teste dos sinais usa apenas os sinais das diferenças.", true, "Descartar as magnitudes o torna robusto a valores atípicos."},
		{"Testes baseados em postos são robustos a valores atípicos.", true, "Alguns valores extremos não conseguem deslocar muito os postos."},
		{"O teste de postos sinalizados de Wilcoxon usa os postos das diferenças absolutas.", true, "Os postos retêm alguma informação de magnitude."},
		{"Testes não paramétricos fazem menos suposições distribucionais.", true, "Eles não exigem uma população normal."},
		{"O teste de Mann-Whitney compara duas amostras independentes por postos.", true, "É o análogo por postos do teste t para duas amostras."},
		{"Um teste não paramétrico geralmente tem menos poder quando suas suposições paramétricas são válidas.", true, "Menos suposições custam eficiência quando o modelo está correto."},
		{"Testes de permutação dependem da permutabilidade sob a hipótese nula.", true, "Os rótulos são embaralhados para construir a distribuição nula."},
		{"O teste dos sinais usa a distribuição normal sob a hipótese nula.", false, "Ele usa a distribuição binomial com probabilidade um meio."},
		{"O teste dos sinais usa as magnitudes das diferenças.", false, "Ele usa apenas os sinais delas."},
		{"Testes baseados em postos exigem uma população normal.", false, "Eles são projetados para evitar esse requisito."},
		{"O teste de postos sinalizados de Wilcoxon usa apenas os sinais.", false, "Ele ordena as diferenças absolutas."},
		{"Testes não paramétricos não fazem nenhuma suposição.", false, "Eles ainda supõem observações independentes e uma hipótese nula significativa."},
		{"Um teste não paramétrico é sempre mais poderoso que um teste paramétrico.", false, "Ele geralmente perde poder quando o modelo paramétrico é válido."},
		{"O teste de Mann-Whitney é um teste pareado.", false, "Ele compara duas amostras independentes."},
		{"Testes de permutação exigem dados com distribuição normal.", false, "Eles exigem permutabilidade, não normalidade."},
	}
	return countStatVerdicts("Quantas dessas afirmações sobre testes não paramétricos são verdadeiras?", pool)
}
