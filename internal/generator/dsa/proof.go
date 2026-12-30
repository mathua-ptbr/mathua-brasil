package dsa

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

// assumptionProblem builds a structured assumption-identification item. The
// concept stays numeric by default; the returned Problem declares its own
// grading type, so only this item routes to the proof grader.
func assumptionProblem(prompt string, statements []string, roles []proof.AssumptionRole, explanation string) generator.Problem {
	order := rand.Perm(len(statements))
	assumptions := make([]proof.Assumption, 0, len(statements))
	verdicts := make([]proof.AssumptionVerdict, 0, len(statements))
	lines := make([]string, 0, len(statements))
	for pos, canonical := range order {
		id := fmt.Sprintf("a%d", pos+1)
		assumptions = append(assumptions, proof.Assumption{ID: id, Statement: statements[canonical]})
		verdicts = append(verdicts, proof.AssumptionVerdict{ID: id, Role: roles[canonical]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, statements[canonical]))
	}
	env := proof.Envelope{
		Version: proof.Version,
		Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindAssumption, Prompt: prompt, Assumptions: assumptions},
		Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindAssumption, AssumptionRoles: verdicts},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return generator.Problem{Question: prompt, Explanation: explanation, GradingType: "proof"}
	}
	return generator.Problem{
		Question:    prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: explanation,
		GradingType: "proof",
	}
}

func counterexampleProblem(prompt string, candidates []string, verdicts []proof.CandidateVerdict, explanation string) generator.Problem {
	order := rand.Perm(len(candidates))
	publicCandidates := make([]proof.Candidate, 0, len(candidates))
	lines := make([]string, 0, len(candidates))
	canonicalToID := make(map[int]string, len(candidates))
	keyVerdicts := make([]proof.CandidateVerdict, 0, len(candidates))
	for pos, canonical := range order {
		id := fmt.Sprintf("c%d", pos+1)
		canonicalToID[canonical] = id
		publicCandidates = append(publicCandidates, proof.Candidate{ID: id, Statement: candidates[canonical]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, candidates[canonical]))
	}
	for canonical, verdict := range verdicts {
		keyVerdicts = append(keyVerdicts, proof.CandidateVerdict{
			ID:              canonicalToID[canonical],
			HypothesesHold:  verdict.HypothesesHold,
			ConclusionHolds: verdict.ConclusionHolds,
		})
	}
	env := proof.Envelope{
		Version: proof.Version,
		Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindCounterexample, Prompt: prompt, Candidates: publicCandidates},
		Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindCounterexample, Verdicts: keyVerdicts},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return generator.Problem{Question: prompt, Explanation: explanation, GradingType: "proof"}
	}
	return generator.Problem{
		Question:    prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: explanation,
		GradingType: "proof",
	}
}

func lowerBoundProofProblem() generator.Problem {
	if rand.Intn(2) == 0 {
		return assumptionProblem(
			"Selecione as hipóteses necessárias para o limite inferior de pior caso Omega(n log n) na ordenação por comparação.",
			[]string{
				"O algoritmo aprende a ordem das chaves apenas por meio de comparações aos pares.",
				"As n chaves são distintas.",
				"O algoritmo é determinístico.",
				"O algoritmo ordena no local.",
				"O algoritmo é estável.",
				"Toda comparação leva tempo constante.",
			},
			[]proof.AssumptionRole{
				proof.RoleNecessary,
				proof.RoleNecessary,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleSufficient,
			},
			"O argumento da árvore de decisão precisa do modelo de comparação e de chaves distintas, então essas duas são necessárias. Determinismo, operação no local e estabilidade não alteram a contagem de folhas. Comparações em tempo constante são mais fortes do que a contagem exige, o que as torna suficientes, mas não necessárias.")
	}
	return assumptionProblem(
		"Selecione as hipóteses necessárias para a afirmação de que uma árvore de decisão por comparação com n! entradas tem altura pelo menos ceil(log2(n!)).",
		[]string{
			"Cada comparação tem exatamente dois resultados.",
			"Cada permutação de entrada deve chegar a uma folha distinta.",
			"A árvore de decisão é balanceada.",
			"Toda folha tem a mesma profundidade.",
			"O algoritmo é estável.",
			"As chaves são inteiros distintos.",
		},
		[]proof.AssumptionRole{
			proof.RoleNecessary,
			proof.RoleNecessary,
			proof.RoleIrrelevant,
			proof.RoleIrrelevant,
			proof.RoleIrrelevant,
			proof.RoleSufficient,
		},
		"Uma comparação binária tem dois resultados e permutações distintas não podem compartilhar uma folha, então essas duas hipóteses são necessárias. Balanceamento, profundidade igual das folhas e estabilidade são irrelevantes para o argumento de contagem. Inteiros distintos são mais fortes do que chaves distintas, então são suficientes, mas não necessárias.")
}

func dijkstraProofProblem() generator.Problem {
	if rand.Intn(2) == 0 {
		return assumptionProblem(
			"Selecione as hipóteses necessárias para o algoritmo de Dijkstra retornar as distâncias mais curtas corretas a partir de uma única fonte.",
			[]string{
				"Todo peso de aresta é não negativo.",
				"Todo vértice é alcançável a partir da fonte.",
				"O grafo é conexo.",
				"Todos os pesos das arestas são inteiros positivos.",
				"O grafo é não direcionado.",
				"Todos os pesos das arestas são distintos.",
				"A fonte tem pelo menos uma aresta de saída.",
			},
			[]proof.AssumptionRole{
				proof.RoleNecessary,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleSufficient,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
			},
			"Pesos não negativos são a hipótese que torna uma distância fixada definitiva, então essa hipótese é necessária. Conectividade e alcançabilidade não são necessárias porque vértices inalcançáveis mantêm distância infinita. Inteiros positivos são mais fortes do que pesos não negativos, então são suficientes, mas não necessários. Não direcionamento, pesos distintos e uma aresta de saída da fonte são irrelevantes.")
	}
	return counterexampleProblem(
		"Uma afirmação diz que Dijkstra retorna as distâncias mais curtas corretas em todo grafo direcionado com uma única fonte, mesmo quando alguns pesos de arestas são negativos. Qual candidato é um contraexemplo para essa afirmação?",
		[]string{
			"Fonte s. Arestas s->a peso 1, a->b peso -2, s->b peso 0.",
			"Fonte s. Arestas s->a peso 2, a->b peso 3.",
			"Fonte s. Arestas s->a peso 1 e b->c peso -2, com b e c inalcançáveis a partir de s.",
			"Fonte s. Arestas s->a peso -1, a->b peso 2.",
		},
		[]proof.CandidateVerdict{
			{ID: "c1", HypothesesHold: true, ConclusionHolds: false},
			{ID: "c2", HypothesesHold: false, ConclusionHolds: true},
			{ID: "c3", HypothesesHold: true, ConclusionHolds: true},
			{ID: "c4", HypothesesHold: true, ConclusionHolds: true},
		},
		"O primeiro grafo é um contraexemplo. Dijkstra fixa b com distância 0 antes de fixar a com distância 1, então a aresta a->b melhoraria b para -1 depois que b já está fixado, de modo que a distância retornada está errada. O segundo grafo não tem aresta negativa. No terceiro grafo a aresta negativa é inalcançável, então as distâncias alcançáveis estão corretas. No quarto grafo a aresta negativa sai da fonte e Dijkstra ainda a relaxa antes que a seja fixado.")
}
