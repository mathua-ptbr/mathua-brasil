// Package logic generates the Mathematical Logic and Foundations domain.
// Every one of the 50 concepts has three logic-specific knowledge-point
// families, for 150 families in total. Each family computes a positive integer
// from explicit operands stored in Facts so the numeric grader can check it.

package logic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type logicFamily struct {
	kind        string
	params      int
	ranges      [3][2]int
	formula     func(a, b, c int) int
	question    string
	explanation string
}

type logicGen struct {
	id, label string
	families  [3]logicFamily
}

func fam1(kind string, lo, hi int, f func(int) int, q, e string) logicFamily {
	return logicFamily{
		kind: kind, params: 1, ranges: [3][2]int{{lo, hi}},
		formula:  func(a, b, c int) int { return f(a) },
		question: q, explanation: e,
	}
}

func fam2(kind string, lo1, hi1, lo2, hi2 int, f func(int, int) int, q, e string) logicFamily {
	return logicFamily{
		kind: kind, params: 2, ranges: [3][2]int{{lo1, hi1}, {lo2, hi2}},
		formula:  func(a, b, c int) int { return f(a, b) },
		question: q, explanation: e,
	}
}

func fam3(kind string, lo1, hi1, lo2, hi2, lo3, hi3 int, f func(int, int, int) int, q, e string) logicFamily {
	return logicFamily{
		kind: kind, params: 3, ranges: [3][2]int{{lo1, hi1}, {lo2, hi2}, {lo3, hi3}},
		formula:  func(a, b, c int) int { return f(a, b, c) },
		question: q, explanation: e,
	}
}

var logicConcepts = []logicGen{
	// ---------------------------------------------------------------
	// logic.first_order
	// ---------------------------------------------------------------
	{id: "logic.first_order.syntax", label: "Sintaxe da lógica de primeira ordem", families: [3]logicFamily{
		fam2("fo_syntax_atomic_formulas", 2, 4, 3, 12, func(a, b int) int { return ipow(b, a) },
			"Um símbolo de relação de aridade %d é aplicado a termos escolhidos de um suprimento de %d termos básicos. Quantas fórmulas atômicas distintas podem ser formadas? (digite um número).",
			"A aridade fixa %d posições de argumento e cada posição escolhe um dos %d termos independentemente, então há %d fórmulas atômicas."),
		fam2("fo_syntax_formula_counts", 2, 7, 2, 9, func(a, b int) int { return catalan(a) * ipow(b, a+1) },
			"Uma fórmula binária totalmente parentizada tem %d conectivos binários e cada folha atômica é escolhida entre %d fórmulas atômicas. Quantas fórmulas distintas são possíveis? (digite um número).",
			"Com %d conectivos binários há um número correspondente de formas de árvore binária e cada folha escolhe uma das %d fórmulas atômicas, resultando em %d fórmulas distintas."),
		fam2("fo_syntax_free_occurrences", 12, 70, 1, 10, func(a, b int) int { return a - b },
			"Uma fórmula de primeira ordem tem %d ocorrências de variáveis, das quais %d estão dentro do escopo de um quantificador vinculante. Quantas ocorrências de variáveis são livres? (digite um número).",
			"Das %d ocorrências totais de variáveis, as %d ocorrências vinculadas são excluídas, restando %d ocorrências livres."),
	}},
	{id: "logic.first_order.structures", label: "Estruturas e interpretações", families: [3]logicFamily{
		fam2("fo_struct_function_counts", 2, 6, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Uma estrutura finita tem domínio de tamanho %d e um símbolo de função unária cujo contradomínio tem %d elementos. Quantas interpretações o símbolo de função pode receber? (digite um número).",
			"Cada um dos %d elementos do domínio escolhe um dos %d elementos do contradomínio independentemente, resultando em %d interpretações da função."),
		fam2("fo_struct_relation_counts", 3, 8, 1, 8, func(a, b int) int { return choose(a*a, b) },
			"Uma estrutura finita tem %d elementos rotulados e um símbolo de relação binária é interpretado por exatamente %d pares ordenados. Quantas dessas interpretações são possíveis? (digite um número).",
			"Em um domínio de %d elementos há esse número ao quadrado de pares ordenados possíveis, e escolher %d deles resulta em %d interpretações da relação."),
		fam2("fo_struct_constant_interpretations", 5, 30, 2, 5, func(a, b int) int { return falling(a, b) },
			"Uma estrutura finita tem %d elementos e a assinatura tem %d símbolos de constante distintos que devem ser interpretados por elementos distintos. Quantas interpretações das constantes são possíveis? (digite um número).",
			"Atribuir elementos distintos às constantes a partir de um domínio de %d elementos com %d constantes resulta em %d interpretações injetivas."),
	}},
	{id: "logic.first_order.assignments", label: "Atribuições de variáveis", families: [3]logicFamily{
		fam2("fo_assign_total", 2, 12, 2, 8, func(a, b int) int { return ipow(a, b) },
			"Uma atribuição de variáveis sobre um domínio de %d elementos atribui a cada uma das %d variáveis um elemento do domínio. Quantas atribuições totais existem? (digite um número).",
			"Com %d elementos no domínio e %d variáveis, cada variável escolhe independentemente, resultando em %d atribuições totais."),
		fam3("fo_assign_partial", 2, 4, 5, 20, 2, 8, func(a, b, c int) int { return choose(b, a) * ipow(c, a) },
			"Uma atribuição parcial define valores para exatamente %d das %d variáveis sobre um domínio de %d elementos. Quantas dessas atribuições parciais existem? (digite um número).",
			"Escolha %d das %d variáveis e atribua um dos %d elementos do domínio a cada uma, resultando em %d atribuições parciais."),
		fam3("fo_assign_modifications", 1, 4, 5, 16, 2, 7, func(a, b, c int) int { return choose(b, a) * ipow(c-1, a) },
			"Exatamente %d das %d coordenadas de uma atribuição sobre um domínio de %d elementos são alteradas. Quantas atribuições modificadas existem? (digite um número).",
			"Escolha %d das %d coordenadas e substitua cada valor por uma das %d menos 1 alternativas, resultando em %d atribuições modificadas."),
	}},
	{id: "logic.first_order.satisfaction", label: "Satisfação de Tarski e verdade", families: [3]logicFamily{
		fam2("fo_sat_witness_count", 5, 25, 2, 4, func(a, b int) int { return choose(a, b) },
			"Um predicado unário P em um domínio de %d elementos é interpretado por um subconjunto S. Quantas interpretações satisfazem a fórmula que afirma que exatamente %d elementos pertencem a P? (digite um número).",
			"No domínio de %d elementos, escolher %d elementos para S resulta em %d interpretações satisfatórias."),
		fam2("fo_sat_implication_models", 2, 8, 3, 5, func(a, b int) int { return ipow(3, a) * ipow(2, a*(b-2)) },
			"Uma estrutura em %d elementos tem %d predicados unários P, Q e outros. Quantas interpretações satisfazem a sentença forall x (P(x) implica Q(x))? (digite um número).",
			"Em cada um dos %d elementos o par (P,Q) tem 3 combinações permitidas e cada um dos %d menos 2 predicados restantes é livre, resultando em %d interpretações."),
		fam2("fo_sat_chain_tuples", 5, 30, 2, 4, func(a, b int) int { return choose(a, b) },
			"Em uma ordem linear em %d elementos, quantas atribuições a %d variáveis satisfazem uma cadeia estritamente crescente de desigualdades? (digite um número).",
			"De uma ordem de tamanho %d, escolher %d elementos em ordem crescente fixa a atribuição, então há %d atribuições."),
	}},
	{id: "logic.first_order.consequence", label: "Validade e consequência semântica", families: [3]logicFamily{
		fam2("fo_cons_implication_pairs", 6, 24, 1, 3, func(a, b int) int { return ipow(3, b) * ipow(2, a-2*b) },
			"Uma fórmula com %d letras proposicionais é uma conjunção de %d implicações independentes entre pares disjuntos. Quantas atribuições de verdade a satisfazem? (digite um número).",
			"Para as %d letras proposicionais e %d pares de implicação restritos, cada par permite 3 de 4 linhas e cada letra restante é livre, então há %d atribuições satisfatórias."),
		fam2("fo_cons_conjunction_implication", 1, 4, 5, 25, func(a, b int) int { return (ipow(2, a+1) - 1) * ipow(2, b-a-1) },
			"Uma fórmula (P1 e ... e P%d) implica Q usa %d letras proposicionais no total. Quantas atribuições de verdade a satisfazem? (digite um número).",
			"As %d letras antecedentes junto com Q permitem todas as suas linhas menos uma, e as letras restantes entre as %d totais são livres, resultando em %d atribuições satisfatórias."),
		fam2("fo_cons_constant_models", 4, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"Uma estrutura tem %d elementos e %d constantes nomeadas distintas. Quantas interpretações de um predicado unário P tornam P verdadeiro em todas as constantes? (digite um número).",
			"Para o domínio de %d elementos e %d constantes nomeadas, todas as constantes estão em P e os outros elementos são livres, resultando em %d interpretações."),
	}},
	{id: "logic.first_order.soundness", label: "Correção dos sistemas de prova", families: [3]logicFamily{
		fam2("fo_sound_proof_tree", 2, 5, 2, 12, func(a, b int) int { return a*b + 1 },
			"Uma árvore de prova é uma árvore %d-ária completa com %d nós internos de inferência. Quantos nós a árvore inteira tem? (digite um número).",
			"A árvore tem %d ramos em cada nó interno e %d nós internos, então adicionando o termo folha no nível da raiz obtém-se %d nós no total."),
		fam2("fo_sound_formula_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"Uma árvore de análise sintática de fórmula usada em uma indução de correção tem %d nós de conectivo binário e %d nós unários. Quantos nós a árvore inteira tem? (digite um número).",
			"Com %d nós de conectivo binário e %d nós unários, a árvore binária tem uma folha atômica a mais que nós binários, dando %d nós no total."),
		fam2("fo_sound_implication_chain", 2, 5, 5, 24, func(a, b int) int { return (ipow(2, a) - 1) * ipow(2, b-a) },
			"Uma cadeia de implicações aninhadas P1 implica P2 implica ... implica P%d é formada a partir de %d letras proposicionais. Quantas atribuições de verdade tornam a cadeia verdadeira? (digite um número).",
			"Uma cadeia aninhada à direita de %d implicações é falsa em exatamente uma atribuição de verdade para essas letras, e as letras restantes entre as %d totais são livres, dando %d atribuições satisfatórias."),
	}},
	{id: "logic.first_order.completeness", label: "Teorema da completude de Gödel", families: [3]logicFamily{
		fam2("fo_comp_clause_models", 1, 3, 6, 26, func(a, b int) int { return ipow(3, a) * ipow(2, b-2*a) },
			"Uma teoria finita tem %d cláusulas, cada uma uma disjunção de duas letras proposicionais distintas, sobre %d letras proposicionais no total. Quantas atribuições de verdade satisfazem todas as cláusulas? (digite um número).",
			"Cada uma das %d cláusulas permite 3 das 4 linhas de verdade em suas duas letras, e as outras letras entre as %d totais são livres, dando %d atribuições satisfatórias."),
		fam2("fo_comp_complete_extensions", 5, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"Uma teoria completa sobre %d letras proposicionais é estendida fixando os valores de verdade de %d delas. Quantas extensões completas restam? (digite um número).",
			"Cada uma das %d letras proposicionais é verdadeira ou falsa, e fixar %d delas deixa as restantes livres, dando %d extensões completas."),
		fam2("fo_comp_henkin_witnesses", 2, 5, 5, 30, func(a, b int) int { return falling(b, a) },
			"Uma completude de Henkin deve atribuir constantes testemunhas a %d sentenças existenciais de um conjunto de %d constantes distintas. Quantas atribuições injetivas são possíveis? (digite um número).",
			"Escolha constantes distintas para as %d sentenças a partir das %d constantes disponíveis em ordem, dando %d atribuições injetivas."),
	}},
	{id: "logic.first_order.compactness", label: "Teorema da compacidade", families: [3]logicFamily{
		fam2("fo_compact_subtheories", 10, 60, 2, 6, func(a, b int) int { return choose(a, b) },
			"Uma teoria tem %d sentenças e a compacidade reduz uma contradição a um subconjunto finito. Quantos subconjuntos de tamanho %d devem ser considerados? (digite um número).",
			"Das %d sentenças da teoria, escolher %d delas dá %d subteorias finitas."),
		fam2("fo_compact_distinctness_axioms", 4, 80, 1, 3, func(a, b int) int { return b * choose(a, 2) },
			"Uma prova de compacidade adiciona %d constantes novas e, para cada par não ordenado, adiciona %d axiomas de distinção. Quantos axiomas de distinção são adicionados no total? (digite um número).",
			"Há C(%d,2) pares não ordenados de constantes e %d axiomas por par, dando %d axiomas."),
		fam2("fo_compact_subset_size_bound", 5, 30, 1, 4, func(a, b int) int { return sumBinom(a, b) },
			"Uma teoria tem %d sentenças. Quantas subteorias finitas têm tamanho no máximo %d? (digite um número).",
			"Entre as %d sentenças, somando as contagens de subconjuntos de tamanho no máximo %d obtém-se %d subteorias finitas."),
	}},
	{id: "logic.first_order.lowenheim", label: "Teorema de Löwenheim-Skolem", families: [3]logicFamily{
		fam3("fo_ls_skolem_growth", 1, 8, 1, 3, 1, 4, func(a, b, c int) int { return a * ipow(b+1, c) },
			"Um fecho de Skolem começa com %d sementes e fecha sob %d funções de Skolem unárias por %d estágios. Qual é o limite superior do seu tamanho final? (digite um número).",
			"Partindo de %d sementes, cada uma das %d funções unárias adiciona no máximo uma imagem por elemento, então após %d estágios o tamanho é no máximo %d."),
		fam2("fo_ls_cardinal_max", 2, 50, 2, 50, func(a, b int) int { return maxInt(a, b) },
			"Uma linguagem enumerável tem %d símbolos e uma estrutura infinita contém um conjunto de sementes de %d elementos. Qual limite superior cardinal finito a construção de fecho garante a partir desses dois tamanhos? (digite um número).",
			"O limite é o máximo entre o tamanho da linguagem de %d símbolos e a semente de %d elementos, que é %d."),
		fam2("fo_ls_constant_seed_subsets", 4, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"Uma estrutura finita sobre %d elementos tem %d constantes que devem ser incluídas em uma semente de subestrutura elementar. Quantos subconjuntos do domínio contêm todas as constantes? (digite um número).",
			"Em um domínio de %d elementos com %d constantes forçadas, cada elemento restante é incluído ou excluído independentemente, dando %d subconjuntos."),
	}},
	{id: "logic.first_order.ultraproduct", label: "Ultraprodutos e teorema de Łoś", families: [3]logicFamily{
		fam2("fo_ultra_product_size", 2, 10, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Um ultraproduto é formado a partir de %d estruturas coordenadas, cada uma de tamanho %d. Quantos elementos o produto tem antes do quociente? (digite um número).",
			"Cada uma das %d coordenadas escolhe um dos %d elementos independentemente, dando %d elementos do produto."),
		fam2("fo_ultra_principal_ultrafilter", 5, 30, 1, 4, func(a, b int) int { return choose(a-1, b-1) },
			"Um ultrafiltro principal em um conjunto de %d elementos é gerado por um ponto. Quantos subconjuntos de tamanho %d pertencem a ele? (digite um número).",
			"Em um conjunto de %d elementos com um ultrafiltro principal, um subconjunto de tamanho %d pertence exatamente quando contém o ponto gerador; a contagem é %d."),
		fam2("fo_ultra_los_index_choices", 6, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"Em uma verificação de contagem do teorema de Łoś com %d estruturas coordenadas, exatamente %d delas satisfazem uma fórmula phi. Quantas escolhas do conjunto de índices satisfatórios são possíveis? (digite um número).",
			"Entre %d estruturas coordenadas, marcar %d como satisfatórias dá %d conjuntos de índices possíveis."),
	}},

	// ---------------------------------------------------------------
	// logic.model_theory
	// ---------------------------------------------------------------
	{id: "logic.model_theory.elem_equivalence", label: "Equivalência elementar", families: [3]logicFamily{
		fam2("mt_elem_unary_subsets", 8, 35, 2, 6, func(a, b int) int { return choose(a, b) },
			"Duas estruturas finitas são comparadas em um domínio de %d elementos com um predicado unário que vale exatamente para %d elementos. Quantas interpretações do predicado existem? (digite um número).",
			"De um domínio de %d elementos, escolher %d para satisfazer o predicado dá %d interpretações."),
		fam2("mt_elem_multi_predicates", 2, 8, 1, 4, func(a, b int) int { return ipow(2, a*b) },
			"Uma estrutura em %d elementos rotulados tem %d predicados unários. Quantas interpretações completas de todos os predicados existem? (digite um número).",
			"Cada um dos %d elementos pode estar independentemente dentro ou fora de cada um dos %d predicados, dando %d interpretações."),
		fam2("mt_elem_complete_extensions", 5, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"Uma teoria sobre %d sentenças independentes fixa os valores-verdade de %d delas. Quantas extensões completas restam? (digite um número).",
			"Entre %d sentenças independentes, fixar %d deixa os valores-verdade restantes livres, dando %d extensões completas."),
	}},
	{id: "logic.model_theory.embeddings", label: "Imersões elementares e subestruturas", families: [3]logicFamily{
		fam2("mt_embed_injections", 2, 5, 5, 30, func(a, b int) int { return falling(b, a) },
			"Uma imersão mapeia injetivamente uma subestrutura de %d elementos em uma estrutura ambiente de %d elementos. Quantas aplicações injetivas são possíveis? (digite um número).",
			"Atribuir imagens distintas aos %d elementos da subestrutura a partir dos %d elementos do ambiente dá %d injeções."),
		fam2("mt_embed_carriers", 6, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"Uma estrutura tem %d elementos. Quantos subconjuntos de tamanho %d podem servir como portadores de uma subestrutura? (digite um número).",
			"De um conjunto ambiente de %d elementos, escolher %d elementos para o portador de uma subestrutura dá %d subconjuntos."),
		fam3("mt_embed_constant_extensions", 1, 5, 8, 40, 1, 3, func(a, b, c int) int { return falling(b-a, c) },
			"Uma imersão elementar já mapeia %d elementos em uma estrutura ambiente de tamanho %d. De quantas maneiras ela pode ser estendida a %d constantes distintas adicionais? (digite um número).",
			"Depois que %d elementos já foram mapeados em um conjunto ambiente de %d elementos, selecionar imagens distintas ordenadas para %d constantes adicionais dá %d extensões."),
	}},
	{id: "logic.model_theory.quantifier_elim", label: "Eliminação de quantificadores", families: [3]logicFamily{
		fam1("mt_qe_dlo_types", 2, 120, func(a int) int { return 2*a + 1 },
			"Na teoria das ordens lineares densas sem extremos, quantos 1-tipos completos sobre %d parâmetros nomeados existem? (digite um número).",
			"Os %d parâmetros ordenados dividem a reta em intervalos e tipos de ponto, dando %d 1-tipos completos no total."),
		fam2("mt_qe_polynomial_regions", 6, 14, 1, 5, func(a, b int) int { return 2*b + 1 },
			"Um polinômio de grau %d tem %d raízes reais distintas. A eliminação de quantificadores particiona a reta em intervalos abertos e pontos de raiz. Quantas regiões com sinal invariante existem? (digite um número).",
			"Um polinômio de grau %d com %d raízes distintas tem células de raiz e intervalos abertos que totalizam %d regiões."),
		fam3("mt_qe_presburger_congruence", 6, 12, 0, 5, 20, 200, func(a, b, c int) int { return countCongruence(a, b, c) },
			"Com módulo %d e resto %d entre os inteiros de 1 até %d, quantos inteiros pertencem a essa classe de resto? (digite um número).",
			"Contar os inteiros na classe de resto para módulo %d e resto %d até %d dá %d inteiros."),
	}},
	{id: "logic.model_theory.back_and_forth", label: "Método vai-e-volta", families: [3]logicFamily{
		fam2("mt_bf_tuple_pairs", 2, 4, 4, 25, func(a, b int) int { return ipow(falling(b, a), 2) },
			"Um isomorfismo parcial de tamanho %d entre duas cópias de uma estrutura de %d elementos é determinado por uma tupla ordenada de elementos distintos de cada lado. Quantos pares de tuplas assim existem? (digite um número).",
			"Selecionar uma tupla injetiva para cada lado com %d pares correspondidos de uma estrutura de %d elementos e elevar ao quadrado o número de escolhas dá %d pares."),
		fam2("mt_bf_extension_choices", 1, 4, 5, 30, func(a, b int) int { return ipow(b-a, 2) },
			"Um isomorfismo parcial já correspondeu %d elementos dentro de estruturas de tamanho %d. Quantos pares candidatos de novos elementos distintos podem estendê-lo em um par correspondido? (digite um número).",
			"Após %d pares correspondidos em uma estrutura de tamanho %d, escolher um elemento não usado de cada lado dá %d pares de extensão."),
		fam2("mt_bf_matching_counts", 2, 4, 5, 25, func(a, b int) int { return falling(b, a) * choose(b, a) },
			"Uma construção vai-e-volta corresponde exatamente %d pares entre duas estruturas de %d elementos. Quantos emparelhamentos não ordenados desse tamanho existem? (digite um número).",
			"Escolher %d pares de uma estrutura de tamanho %d considera ordenações de um lado e imagens do outro, dando %d emparelhamentos."),
	}},
	{id: "logic.model_theory.categoricity", label: "Categoricidade em cardinalidades", families: [3]logicFamily{
		fam2("mt_cat_bijections_fixing", 4, 30, 1, 4, func(a, b int) int { return falling(a, b) },
			"Uma teoria categórica tem um único modelo de tamanho %d a menos de isomorfismo. De quantas maneiras %d constantes distinguidas podem receber elementos distintos em uma cópia fixa? (digite um número).",
			"Em um modelo de tamanho %d, atribuir imagens distintas a %d constantes distinguidas dá %d escolhas."),
		fam2("mt_cat_models_binary_relation", 3, 8, 1, 9, func(a, b int) int { return choose(a*a, b) },
			"Quantas estruturas rotuladas de tamanho %d com uma única relação binária contendo exatamente %d pares ordenados existem? (digite um número).",
			"Um domínio de %d elementos tem esse número ao quadrado de pares ordenados, e selecionar exatamente %d deles dá %d relações."),
		fam2("mt_cat_parameter_subsets", 6, 40, 2, 5, func(a, b int) int { return choose(a, b) },
			"Um modelo de tamanho %d tem muitos fechos definíveis. Quantos conjuntos de parâmetros de tamanho %d podem ser escolhidos? (digite um número).",
			"De um modelo com %d elementos, escolher %d parâmetros dá %d subconjuntos."),
	}},
	{id: "logic.model_theory.types", label: "Tipos e espaços de tipos", families: [3]logicFamily{
		fam1("mt_types_dlo_cuts", 2, 120, func(a int) int { return 2*a + 1 },
			"Na teoria das ordens lineares densas sem extremos, quantos 1-tipos completos sobre %d parâmetros nomeados existem? (digite um número).",
			"Os %d parâmetros nomeados dividem a reta em intervalos e tipos de pontos, resultando em %d 1-tipos completos no total."),
		fam2("mt_types_partial_choices", 2, 6, 10, 50, func(a, b int) int { return choose(b, a) },
			"Um tipo parcial seleciona exatamente %d de %d fórmulas disponíveis. Quantos tipos parciais assim existem? (digite um número).",
			"Escolha %d das %d fórmulas para incluir, resultando em %d tipos parciais."),
		fam1("mt_types_pair_order", 2, 40, func(a int) int { return choose(2*a+1, 2) },
			"Sobre %d parâmetros nomeados em uma ordem linear densa, há 2m+1 1-tipos completos. Quantos pares de tipos distintos satisfazem p < q? (digite um número).",
			"Com %d parâmetros há 2m+1 tipos ordenados, e escolher dois para o menor e o maior dá %d pares."),
	}},
	{id: "logic.model_theory.saturated", label: "Modelos saturados", families: [3]logicFamily{
		fam2("mt_sat_realization_tuples", 2, 4, 5, 15, func(a, b int) int { return ipow(b, a) },
			"Um argumento de modelo saturado conta tuplas ordenadas de realização de comprimento %d de um modelo com %d elementos. Quantas tuplas existem? (digite um número).",
			"Cada uma das %d posições da tupla escolhe um dos %d elementos do modelo independentemente, resultando em %d tuplas."),
		fam2("mt_sat_small_parameter_sets", 5, 25, 1, 4, func(a, b int) int { return sumBinom(a, b) },
			"Um modelo tem %d elementos. Quantos conjuntos de parâmetros têm tamanho no máximo %d? (digite um número).",
			"Entre os %d elementos, somando as contagens binomiais para subconjuntos de tamanho no máximo %d, obtém-se %d conjuntos de parâmetros."),
		fam2("mt_sat_parameter_sets_exact", 2, 6, 10, 60, func(a, b int) int { return choose(b, a) },
			"Um modelo saturado realiza todos os tipos sobre conjuntos de parâmetros de tamanho %d escolhidos de %d elementos. Quantos conjuntos de parâmetros assim existem? (digite um número).",
			"Escolha %d dos %d elementos para formar um conjunto de parâmetros, resultando em %d conjuntos."),
	}},
	{id: "logic.model_theory.ominality", label: "Estruturas o-minimais", families: [3]logicFamily{
		fam2("mt_omin_polynomial_cells", 6, 14, 1, 5, func(a, b int) int { return 2*b + 1 },
			"Um polinômio de grau %d tem %d raízes reais distintas. Em uma estrutura o-minimal, quantas células na reta são determinadas pelas raízes e seus intervalos complementares? (digite um número).",
			"Um polinômio de grau %d com %d raízes distintas tem células de raízes e intervalos abertos que totalizam %d células."),
		fam2("mt_omin_boundary_points", 1, 10, 1, 10, func(a, b int) int { return 2*a + b },
			"Um subconjunto definível da reta é uma união de %d intervalos abertos e %d pontos isolados. Qual é o número máximo de pontos de fronteira? (digite um número).",
			"Cada um dos %d intervalos abertos contribui com dois pontos de fronteira e cada um dos %d pontos isolados contribui com um, resultando em %d pontos de fronteira."),
		fam2("mt_omin_euler_characteristic", 5, 25, 1, 4, func(a, b int) int { return a - b },
			"Uma decomposição celular finita em uma estrutura o-minimal tem %d células de dimensão zero e %d células de dimensão um. Qual é a característica de Euler o-minimal? (digite um número).",
			"Contando células de dimensão zero positivamente e células de dimensão um negativamente, obtém-se %d menos %d = %d."),
	}},
	{id: "logic.model_theory.definable_sets", label: "Conjuntos definíveis", families: [3]logicFamily{
		fam2("mt_def_subsets_of_size", 8, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"Uma estrutura finita tem %d elementos e uma fórmula define um subconjunto sem parâmetros de tamanho exatamente %d. Quantos subconjuntos candidatos desse tamanho devem ser verificados? (digite um número).",
			"De uma estrutura com %d elementos, escolher %d elementos para um subconjunto definível dá %d subconjuntos candidatos."),
		fam2("mt_def_parameter_tuples", 2, 5, 2, 10, func(a, b int) int { return ipow(b, a) },
			"Uma família definível é parametrizada por tuplas ordenadas de comprimento %d de uma estrutura de %d elementos. Quantas tuplas de parâmetros existem? (digite um número).",
			"Cada uma das %d posições escolhe um dos %d elementos da estrutura independentemente, resultando em %d tuplas de parâmetros."),
		fam2("mt_def_invariant_subsets", 4, 25, 1, 3, func(a, b int) int { return ipow(2, b) },
			"Em uma estrutura de %d elementos, uma permutação tem %d ciclos, incluindo pontos fixos. Quantos subconjuntos são invariantes sob a permutação? (digite um número).",
			"Em uma estrutura de %d elementos com uma permutação tendo %d ciclos, cada subconjunto invariante escolhe ciclos inteiros, resultando em %d subconjuntos invariantes."),
	}},
	{id: "logic.model_theory.decidable_theory", label: "Teorias decidíveis e completas", families: [3]logicFamily{
		fam2("mt_dec_unit_constraints", 5, 30, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"Um fragmento proposicional decidível tem %d letras proposicionais e uma conjunção fixa os valores de %d delas. Quantas atribuições de verdade satisfazem a conjunção? (digite um número).",
			"Entre %d letras proposicionais com %d valores fixados, as letras restantes são livres, resultando em %d atribuições satisfatórias."),
		fam2("mt_dec_excluded_assignments", 6, 20, 1, 50, func(a, b int) int { return ipow(2, a) - b },
			"Uma teoria sobre %d letras proposicionais exclui exatamente %d atribuições de verdade. Quantas atribuições completas restam? (digite um número).",
			"Sobre %d letras proposicionais, o número total de atribuições é uma potência de dois, e remover %d deixa %d atribuições."),
		fam2("mt_dec_proof_tree_leaves", 2, 6, 2, 6, func(a, b int) int { return ipow(a, b) },
			"Um procedimento de decisão busca uma árvore de prova %d-ária completa de profundidade %d. Quantas folhas ela tem? (digite um número).",
			"Ramificando por %d em cada um dos %d níveis, obtém-se %d folhas."),
	}},

	// ---------------------------------------------------------------
	// logic.proof_theory
	// ---------------------------------------------------------------
	{id: "logic.proof_theory.natural_deduction", label: "Dedução natural", families: [3]logicFamily{
		fam1("nd_proof_tree_nodes", 3, 120, func(a int) int { return 2*a - 1 },
			"Uma árvore de prova de dedução natural binária completa tem %d folhas de suposição. Quantos nós a árvore inteira tem? (digite um número).",
			"Para uma árvore de prova binária completa com %d folhas, as folhas mais os nós internos, que são um a menos, dão %d nós no total."),
		fam2("nd_pending_assumptions", 8, 40, 2, 7, func(a, b int) int { return a - b },
			"Uma prova de dedução natural começa com %d suposições abertas e descarrega %d delas por meio de introduções de implicação. Quantas suposições permanecem abertas? (digite um número).",
			"Começando com %d suposições abertas e descarregando %d, restam %d ainda abertas."),
		fam2("nd_rule_checks", 2, 10, 2, 8, func(a, b int) int { return b * ipow(2, a) },
			"Uma regra de dedução natural é verificada em todas as atribuições de verdade para %d letras proposicionais, e isso é repetido para %d regras. Quantas verificações de tabela-verdade são realizadas no total? (digite um número).",
			"Cada uma das %d letras produz um conjunto de linhas que é uma potência de dois, e testar %d regras dá %d verificações no total."),
	}},
	{id: "logic.proof_theory.sequent_calculus", label: "Cálculo de sequentes", families: [3]logicFamily{
		fam2("sc_sequent_exact_atoms", 2, 4, 5, 30, func(a, b int) int { return choose(b, a) * ipow(2, a) },
			"Um sequente usa exatamente %d de %d fórmulas atômicas disponíveis, cada uma colocada à esquerda ou à direita. Quantos sequentes distintos são possíveis? (digite um número).",
			"Escolha %d dos %d átomos e coloque cada um em um dos dois lados, obtendo %d sequentes."),
		fam2("sc_proof_tree_leaves", 2, 5, 2, 6, func(a, b int) int { return ipow(a, b) },
			"Uma árvore de prova completa do cálculo de sequentes tem ramificação %d em cada inferência e altura %d. Quantas folhas ela tem? (digite um número).",
			"Ramificando por %d em cada um dos %d níveis, obtém-se %d folhas."),
		fam1("sc_cut_free_internal", 3, 120, func(a int) int { return a - 1 },
			"Uma prova de sequentes sem corte tem uma árvore binária completa com %d folhas de axioma iniciais. Quantos passos de inferência ela contém? (digite um número).",
			"Uma árvore binária completa com %d folhas tem um nó de inferência interno a menos, dando %d passos de inferência."),
	}},
	{id: "logic.proof_theory.cut_elimination", label: "Eliminação do corte", families: [3]logicFamily{
		fam2("cut_elim_subformula_occurrences", 2, 25, 2, 12, func(a, b int) int { return a * b },
			"A eliminação do corte expande uma fórmula com %d conectivos em ocorrências para %d subfórmulas por conectivo. Quantas ocorrências de subfórmulas são rastreadas? (digite um número).",
			"Os %d conectivos, juntamente com %d ocorrências de subfórmulas rastreadas cada, contribuem para um total de %d ocorrências."),
		fam2("cut_elim_remaining_leaves", 10, 80, 1, 8, func(a, b int) int { return a - b },
			"Uma árvore de prova tem %d folhas, das quais %d são folhas de corte removidas durante a eliminação do corte. Quantas folhas permanecem? (digite um número).",
			"De %d folhas, remover %d folhas de corte deixa %d folhas."),
		fam1("cut_elim_nested_branches", 1, 15, func(a int) int { return ipow(2, a) },
			"Cada passo aninhado de eliminação de corte binário dobra o número atual de ramos. Começando de um único ramo e aplicando %d cortes, quantos ramos resultam? (digite um número).",
			"Dobrar %d vezes a partir de um ramo dá %d ramos."),
	}},
	{id: "logic.proof_theory.peano_axioms", label: "Axiomas de Peano", families: [3]logicFamily{
		fam2("pa_successor_product", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"A aritmética de Peano representa a e b por numerais unários S repetidos %d e %d vezes. Que número natural seu produto denota? (digite um número).",
			"O produto dos numerais para %d e %d é %d."),
		fam1("pa_induction_range", 5, 200, func(a int) int { return a + 1 },
			"Uma prova por indução de Peano estabelece uma propriedade em 0 e a preserva sob o sucessor. Quantos números de 0 até %d satisfazem a propriedade? (digite um número).",
			"Incluindo tanto 0 quanto %d, obtém-se %d números no intervalo."),
		fam2("pa_fragment_axioms", 2, 20, 2, 20, func(a, b int) int { return 5 + a*b },
			"Um fragmento finito da AP de primeira ordem tem 5 axiomas básicos e uma instância de indução para cada par de %d predicados e %d fórmulas. Quantos axiomas há no fragmento? (digite um número).",
			"O fragmento combina os 5 axiomas básicos com %d vezes %d instâncias de indução, dando %d axiomas."),
	}},
	{id: "logic.proof_theory.representability", label: "Representabilidade de funções recursivas", families: [3]logicFamily{
		fam3("rep_linear_recurrence", 1, 20, 2, 15, 3, 40, func(a, b, c int) int { return a + b*c },
			"Uma função recursiva satisfaz f(0) = %d e f(n+1) = f(n) + %d. Qual é f(%d)? (digite um número).",
			"Começando de %d com incremento %d, após %d passos o valor é %d."),
		fam2("rep_bounded_tuples", 2, 5, 2, 10, func(a, b int) int { return ipow(b, a) },
			"Uma busca limitada enumera todas as tuplas de comprimento %d com entradas de 0 até %d menos 1. Quantas tuplas candidatas existem? (digite um número).",
			"Cada uma das %d posições escolhe um de %d valores independentemente, dando %d tuplas."),
		fam2("rep_beta_sequence", 2, 5, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Uma codificação pela função beta de uma tupla de comprimento %d usa módulos, cada um com %d escolhas possíveis de resíduo. Quantas sequências de resíduos são possíveis? (digite um número).",
			"Cada uma das %d entradas da tupla escolhe um de %d resíduos independentemente, dando %d sequências."),
	}},
	{id: "logic.proof_theory.godel_numbering", label: "Numeração de Gödel e diagonalização", families: [3]logicFamily{
		fam3("gn_prime_triple", 1, 5, 1, 4, 1, 3, func(a, b, c int) int { return ipow(2, a) * ipow(3, b) * ipow(5, c) },
			"Uma numeração de Gödel atribui expoentes %d, %d e %d aos primos 2, 3 e 5. Qual é o código resultante? (digite um número).",
			"O código é 2 elevado a %d vezes 3 elevado a %d vezes 5 elevado a %d, o que é igual a %d."),
		fam3("gn_suffix_encodings", 1, 4, 6, 15, 2, 6, func(a, b, c int) int { return ipow(c, b-a) },
			"Um código de Gödel fixa as primeiras %d de %d posições de símbolos, e cada posição restante tem %d códigos de símbolos possíveis. Quantos códigos restam? (digite um número).",
			"Após fixar %d posições de %d, cada uma das posições restantes tem %d escolhas, resultando em %d códigos."),
		fam2("gn_binary_blocks", 2, 8, 1, 4, func(a, b int) int { return ipow(ipow(2, b), a) },
			"Uma codificação de Gödel usa %d blocos de símbolos, cada um uma cadeia binária de comprimento %d. Quantas codificações são possíveis? (digite um número).",
			"Cada um dos %d blocos tem 2 elevado a %d cadeias, e multiplicando entre os blocos obtém-se %d codificações."),
	}},
	{id: "logic.proof_theory.first_incompleteness", label: "Primeiro teorema da incompletude de Gödel", families: [3]logicFamily{
		fam2("g1_diagonal_pairs", 2, 30, 2, 20, func(a, b int) int { return a * b },
			"Uma tabela de diagonalização tem %d fórmulas e cada fórmula tem %d espaços livres para substituição. Quantos pares fórmula-espaço devem ser tratados? (digite um número).",
			"Emparelhar cada uma das %d fórmulas com cada um dos %d espaços resulta em %d pares."),
		fam2("g1_excluded_models", 6, 15, 1, 50, func(a, b int) int { return ipow(2, a) - b },
			"Uma extensão consistente da aritmética decide %d letras proposicionais e exclui %d atribuições de verdade por meio de seus axiomas. Quantas atribuições de verdade restam? (digite um número).",
			"Com %d letras, o número total de atribuições é uma potência de dois, e excluindo %d restam %d atribuições."),
		fam2("g1_formula_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"Uma sentença na linguagem da aritmética tem %d conectivos binários e %d nós de quantificador em sua árvore sintática. Quantos nós a árvore inteira tem? (digite um número).",
			"Com %d nós de conectivo binário e %d nós de quantificador, adicionando uma folha atômica a mais por ramo binário obtém-se %d nós."),
	}},
	{id: "logic.proof_theory.second_incompleteness", label: "Segundo teorema da incompletude de Gödel", families: [3]logicFamily{
		fam2("g2_code_strings", 2, 8, 2, 8, func(a, b int) int { return ipow(b, a) },
			"Uma sentença de consistência Con(T) é uma cadeia de comprimento %d sobre um alfabeto de %d símbolos. Quantas cadeias candidatas dessa forma existem? (digite um número).",
			"Cada uma das %d posições escolhe um dos %d símbolos, resultando em %d cadeias candidatas."),
		fam2("g2_derivability_checks", 2, 20, 2, 10, func(a, b int) int { return 3 * a * b },
			"Verificar as condições de derivabilidade de Hilbert-Bernays para %d sentenças requer 3 condições por sentença, cada uma verificada em %d casos sintáticos. Quantas verificações são realizadas no total? (digite um número).",
			"As %d sentenças e os %d casos exigem, cada um, 3 condições, resultando em %d verificações no total."),
		fam2("g2_consistency_branches", 2, 6, 2, 6, func(a, b int) int { return ipow(a, b) },
			"Uma derivação de consistência ramifica em %d casos em cada um dos %d níveis. Quantos ramos terminais ela tem? (digite um número).",
			"Ramificar por %d em cada um dos %d níveis resulta em %d ramos terminais."),
	}},
	{id: "logic.proof_theory.tarski_undefinability", label: "Teorema da indefinibilidade de Tarski", families: [3]logicFamily{
		fam2("tarski_truth_candidates", 8, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"Um predicado de verdade sobre uma estrutura de %d elementos teria que destacar um subconjunto definível de tamanho %d. Quantos subconjuntos candidatos desse tamanho existem? (digite um número).",
			"A partir dos %d elementos, escolher %d para um conjunto de verdade definível resulta em %d subconjuntos candidatos."),
		fam2("tarski_diagonal_instances", 2, 30, 2, 20, func(a, b int) int { return a * b },
			"A construção diagonal produz uma sentença mentirosa para cada uma de %d fórmulas e cada uma de %d variáveis em uma linguagem. Quantas instâncias diagonais são geradas? (digite um número).",
			"Emparelhar %d fórmulas com %d variáveis resulta em %d instâncias diagonais."),
		fam2("tarski_undefinable_subsets", 5, 12, 1, 20, func(a, b int) int { return ipow(2, a) - b },
			"Uma linguagem finita tem %d sentenças, e %d subconjuntos de suas sentenças são definíveis por uma fórmula candidata. Quantos conjuntos de verdade permanecem indefiníveis? (digite um número).",
			"Para %d sentenças há um número de conjuntos de verdade que é uma potência de dois, e subtraindo %d conjuntos definíveis restam %d conjuntos indefiníveis."),
	}},
	{id: "logic.proof_theory.lob_theorem", label: "Teorema de Löb", families: [3]logicFamily{
		fam2("lob_modal_formula_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"Uma fórmula modal na linguagem da lógica da demonstratibilidade tem %d conectivos binários e %d modalidades caixa. Quantos nós sua árvore sintática tem? (digite um número).",
			"Com %d conectivos binários e %d nós caixa, a árvore sintática completa com uma folha atômica a mais por ramo binário tem %d nós."),
		fam1("lob_gl_chain_pairs", 4, 80, func(a int) int { return choose(a, 2) },
			"Um quadro GL finito é uma cadeia transitiva de %d mundos. Quantos pares ordenados w R v sua relação de acessibilidade contém? (digite um número).",
			"Uma cadeia transitiva de %d mundos relaciona cada mundo anterior a cada mundo posterior, resultando em %d pares acessíveis."),
		fam1("lob_modal_proof_tree", 3, 80, func(a int) int { return 2*a - 1 },
			"Uma árvore de prova modal binária completa em GL tem %d folhas. Quantos nós ela tem no total? (digite um número).",
			"Com %d folhas em uma árvore binária completa, o número total de nós, incluindo os nós internos, que são um a menos, é %d."),
	}},

	// ---------------------------------------------------------------
	// logic.set_theory
	// ---------------------------------------------------------------
	{id: "logic.set_theory.zfc_axioms", label: "Axiomas de ZFC", families: [3]logicFamily{
		fam2("zfc_cartesian_product", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"O Axioma do Par constrói pares ordenados. Se o conjunto A tem %d elementos e o conjunto B tem %d elementos, quantos elementos A vezes B tem? (digite um número).",
			"Cada um dos %d elementos de A se emparelha com cada um dos %d elementos de B, resultando em %d pares ordenados."),
		fam2("zfc_replacement_functions", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"Uma instância de Substituição escolhe, para cada um dos %d elementos do domínio, uma imagem em um contradomínio de %d elementos. Quantas funções podem testemunhar a substituição em todo o domínio? (digite um número).",
			"Cada um dos %d elementos do domínio escolhe uma entre %d imagens, resultando em %d funções."),
		fam3("zfc_union_size", 4, 30, 4, 30, 1, 3, func(a, b, c int) int { return a + b - c },
			"Os conjuntos A e B têm %d e %d elementos, com interseção de %d elementos. Qual é o tamanho da união? (digite um número).",
			"O tamanho da união é %d mais %d menos %d, o que é igual a %d."),
	}},
	{id: "logic.set_theory.ordinals", label: "Ordinais e boa ordenação", families: [3]logicFamily{
		fam2("ordinal_finite_add", 2, 60, 1, 60, func(a, b int) int { return a + b },
			"Usando os ordinais de von Neumann, qual é a soma ordinal dos ordinais finitos %d e %d? (digite um número).",
			"Em ordinais finitos, a adição ordinal coincide com a adição comum, então %d mais %d é igual a %d."),
		fam1("ordinal_successor_elements", 2, 100, func(a int) int { return a + 1 },
			"Quantos elementos contém o ordinal sucessor do ordinal finito %d? (digite um número).",
			"Adicionar o novo maior elemento aos %d elementos do ordinal finito resulta em %d elementos."),
		fam2("ordinal_block_sum", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"A soma ordinal coloca %d blocos finitos consecutivos de tamanho %d em sequência. Qual ordinal finito é o tipo de ordem? (digite um número).",
			"O tipo de ordem de %d blocos de tamanho %d é o produto deles, que é igual a %d."),
	}},
	{id: "logic.set_theory.transfinite_induction", label: "Indução e recursão transfinitas", families: [3]logicFamily{
		fam2("ti_proof_obligations", 3, 30, 1, 10, func(a, b int) int { return a + b + 1 },
			"Uma prova por indução transfinita tem %d passos sucessores e %d passos limite, além do caso base. Quantas obrigações de prova distintas existem? (digite um número).",
			"Somando os %d passos sucessores e %d passos limite mais um caso base, obtêm-se %d obrigações."),
		fam3("ti_recursion_values", 1, 30, 2, 20, 3, 40, func(a, b, c int) int { return a + b*c },
			"Uma recursão transfinita sobre ordinais finitos define f(0) = %d e f(n+1) = f(n) + %d. Qual é f(%d)? (digite um número).",
			"Começando de %d com incremento %d, após %d passos o valor é %d."),
		fam1("ti_order_comparisons", 4, 80, func(a int) int { return choose(a, 2) },
			"Um conjunto bem ordenado tem %d elementos. Quantos pares ordenados x < y existem entre elementos distintos? (digite um número).",
			"Escolher dois elementos distintos entre %d fixa uma comparação estrita x < y, resultando em %d pares."),
	}},
	{id: "logic.set_theory.cardinals", label: "Aritmética cardinal de conjuntos", families: [3]logicFamily{
		fam2("card_product_size", 2, 50, 2, 50, func(a, b int) int { return a * b },
			"Os conjuntos finitos A e B têm cardinalidades %d e %d. Qual é a cardinalidade do produto cartesiano deles? (digite um número).",
			"A cardinalidade do produto é %d vezes %d, o que é igual a %d."),
		fam3("card_union_size", 4, 50, 4, 50, 1, 3, func(a, b, c int) int { return a + b - c },
			"Os conjuntos finitos A e B têm tamanhos %d e %d, com tamanho da interseção %d. Qual é a cardinalidade da união deles? (digite um número).",
			"O princípio da inclusão-exclusão dá %d mais %d menos %d, o que é igual a %d."),
		fam2("card_function_space", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"Quantas funções existem de um conjunto de %d elementos para um conjunto de %d elementos? (digite um número).",
			"Cada uma das %d entradas escolhe uma entre %d saídas, resultando em %d funções."),
	}},
	{id: "logic.set_theory.cofinality", label: "Cofinalidade e cardinais regulares", families: [3]logicFamily{
		fam1("cof_cofinal_subsets", 4, 35, func(a int) int { return ipow(2, a-1) },
			"Uma ordem linear finita tem %d elementos. Quantos subconjuntos são cofinais nela? (digite um número).",
			"Um subconjunto cofinal de uma ordem finita com %d elementos deve conter seu máximo, então os outros elementos são livres e há %d subconjuntos cofinais."),
		fam2("cof_finite_sequences", 2, 5, 5, 50, func(a, b int) int { return choose(b-1, a-1) },
			"Uma sequência estritamente crescente de comprimento %d termina no máximo de uma ordem finita com %d elementos. Quantas sequências assim existem? (digite um número).",
			"Com %d posições na sequência, incluindo o máximo fixo, escolher as outras posições da ordem de %d elementos em ordem crescente resulta em %d sequências."),
		fam2("cof_order_maps", 2, 6, 6, 60, func(a, b int) int { return choose(b, a) },
			"Uma aplicação estritamente crescente vai de uma cadeia de comprimento %d para uma cadeia finita de comprimento %d. Quantas aplicações assim existem? (digite um número).",
			"Escolher %d elementos da cadeia de %d elementos determina a aplicação crescente, resultando em %d aplicações."),
	}},
	{id: "logic.set_theory.axiom_of_choice", label: "Axioma da escolha e equivalentes", families: [3]logicFamily{
		fam2("ac_choice_functions", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"Uma família finita tem %d conjuntos não vazios, cada um de tamanho %d. Quantas funções de escolha selecionam um elemento de cada conjunto? (digite um número).",
			"Cada um dos %d conjuntos contribui com %d escolhas independentes, resultando em %d funções de escolha."),
		fam1("ac_strict_subset_pairs", 2, 25, func(a int) int { return ipow(3, a) - ipow(2, a) },
			"Para um conjunto de %d elementos, quantos pares ordenados (A,B) de subconjuntos satisfazem A estritamente contido em B? (digite um número).",
			"Cada elemento tem três padrões de pertinência para um conjunto de %d elementos e os dois padrões de subconjuntos iguais são excluídos, resultando em %d pares."),
		fam2("ac_transversals", 2, 5, 5, 30, func(a, b int) int { return falling(b, a) },
			"Uma família tem %d conjuntos, cada um de tamanho %d. Quantos sistemas ordenados de representantes distintos podem ser escolhidos? (digite um número).",
			"Escolher representantes distintos para os %d conjuntos a partir de %d elementos disponíveis, em ordem, resulta em %d transversais ordenadas."),
	}},
	{id: "logic.set_theory.continuum_hypothesis", label: "Hipótese do contínuo", families: [3]logicFamily{
		fam2("ch_subset_tuples", 2, 10, 2, 5, func(a, b int) int { return ipow(2, a*b) },
			"Um conjunto tem %d elementos e escolhemos uma tupla ordenada de %d subconjuntos dele. Quantas tuplas de subconjuntos existem? (digite um número).",
			"Cada um dos %d elementos tem pertinência independente em %d subconjuntos, resultando em %d tuplas."),
		fam2("ch_subset_at_most", 6, 50, 1, 5, func(a, b int) int { return sumBinom(a, b) },
			"Um conjunto tem %d elementos. Quantos subconjuntos têm tamanho no máximo %d? (digite um número).",
			"Entre os %d elementos, somar as contagens de subconjuntos de tamanho no máximo %d resulta em %d subconjuntos."),
		fam1("ch_nontrivial_subsets", 3, 30, func(a int) int { return ipow(2, a) - 2 },
			"Um conjunto tem %d elementos. Quantos subconjuntos não são vazios nem o conjunto todo? (digite um número).",
			"O conjunto de %d elementos tem um número de subconjuntos que é potência de dois, e remover o conjunto vazio e o conjunto todo deixa %d."),
	}},
	{id: "logic.set_theory.constructible", label: "Universo construtível L", families: [3]logicFamily{
		fam2("L_stage_pairs", 5, 50, 2, 30, func(a, b int) int { return a * b },
			"Um nível construtível tem %d elementos e %d fórmulas são usadas para definir subconjuntos sobre ele. Quantos pares fórmula-elemento são verificados? (digite um número).",
			"Emparelhar cada um dos %d elementos com cada uma das %d fórmulas resulta em %d pares."),
		fam1("L_ordered_pairs", 2, 100, func(a int) int { return a * a },
			"Um estágio construtível contém %d elementos e é fechado sob emparelhamento ordenado. Quantos pares ordenados de elementos ele contém no máximo? (digite um número).",
			"Um conjunto de elementos de tamanho %d gera um par ordenado para cada escolha ordenada de dois elementos, totalizando %d pares."),
		fam1("L_ordinal_levels", 2, 100, func(a int) int { return a + 1 },
			"Quantos níveis construtíveis do estágio 0 até o estágio finito %d existem? (digite um número).",
			"Contar o estágio 0 junto com os %d estágios sucessores posteriores resulta em %d níveis."),
	}},
	{id: "logic.set_theory.forcing", label: "Forçamento e extensões genéricas", families: [3]logicFamily{
		fam1("forcing_chain_downsets", 3, 100, func(a int) int { return a + 1 },
			"Uma ordem de forçamento linear tem %d condições. Quantos subconjuntos fechados para baixo ela tem? (digite um número).",
			"Um subconjunto fechado para baixo da cadeia de %d condições é um segmento inicial, e incluir o subconjunto vazio resulta em %d escolhas."),
		fam2("forcing_grid_antichains", 2, 20, 2, 20, func(a, b int) int { return choose(a+b, a) },
			"Um poset de forçamento é o produto de uma cadeia de comprimento %d e uma cadeia de comprimento %d. Quantas anticadeias o poset produto tem? (digite um número).",
			"Ideais de ordem no produto de uma %d-cadeia e uma %d-cadeia correspondem a caminhos em reticulado, e há %d deles, cada um determinado por sua anticadeia de elementos maximais."),
		fam1("forcing_bit_conditions", 2, 30, func(a int) int { return ipow(2, a) },
			"Condições de forçamento finitas para um real de Cohen são cadeias binárias de comprimento %d. Quantas condições existem? (digite um número).",
			"Cada uma das %d posições é 0 ou 1, resultando em %d condições binárias."),
	}},
	{id: "logic.set_theory.independence_ch", label: "Independência da hipótese do contínuo", families: [3]logicFamily{
		fam2("ind_truth_patterns", 5, 30, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"Existem %d afirmações independentes da teoria dos conjuntos e %d delas têm valores-verdade fixos. Quantos padrões completos de valores-verdade restam? (digite um número).",
			"Entre %d afirmações com %d fixas, os valores-verdade restantes são livres, resultando em %d padrões completos de valores-verdade."),
		fam1("ind_cohen_conditions", 2, 16, func(a int) int { return ipow(3, a) },
			"Uma condição de Cohen finita especifica 0, 1 ou indefinido para cada uma das %d coordenadas. Quantas condições existem? (digite um número).",
			"Cada uma das %d coordenadas tem 3 estados possíveis, resultando em %d condições."),
		fam2("ind_intermediate_subsets", 8, 50, 2, 6, func(a, b int) int { return choose(a, b) },
			"Em um modelo finito de forçamento cardinal, um conjunto tem %d elementos. Quantos subconjuntos de tamanho %d poderiam testemunhar um cardinal intermediário? (digite um número).",
			"Dos %d elementos, escolher %d resulta em %d subconjuntos."),
	}},

	// ---------------------------------------------------------------
	// logic.computability_types
	// ---------------------------------------------------------------
	{id: "logic.computability_types.recursive_functions", label: "Funções recursivas e computáveis", families: [3]logicFamily{
		fam3("rec_exponential_recurrence", 1, 10, 2, 5, 2, 8, func(a, b, c int) int { return a * ipow(b, c) },
			"Uma função recursiva primitiva satisfaz f(0) = %d e f(n+1) = f(n) vezes %d. Qual é f(%d)? (digite um número).",
			"Multiplicar o valor inicial %d por %d durante %d passos resulta em %d."),
		fam2("rec_bounded_tuples", 2, 5, 2, 15, func(a, b int) int { return ipow(b, a) },
			"Uma busca limitada enumera todas as tuplas de comprimento %d com entradas de um conjunto de %d elementos. Quantas tuplas candidatas existem? (digite um número).",
			"Cada uma das %d posições escolhe uma entre %d entradas, resultando em %d tuplas."),
		fam2("rec_nested_loops", 2, 6, 2, 20, func(a, b int) int { return ipow(b, a) },
			"Um procedimento recursivo tem %d laços aninhados, cada um executando %d iterações. Quantas iterações são realizadas no total? (digite um número).",
			"Cada um dos %d níveis de laço executa %d iterações, resultando em %d iterações no total."),
	}},
	{id: "logic.computability_types.turing_machines", label: "Máquinas de Turing e computabilidade", families: [3]logicFamily{
		fam3("tm_configurations", 3, 12, 2, 4, 2, 5, func(a, b, c int) int { return c * a * ipow(b, a) },
			"Uma máquina de Turing tem %d células, um alfabeto de fita de %d símbolos e %d estados. Quantas configurações existem em uma janela fixa do cabeçote? (digite um número).",
			"Com %d células, %d símbolos de fita e %d estados, as escolhas de estado, cabeçote e fita se multiplicam para %d configurações."),
		fam2("tm_transition_choices", 2, 20, 2, 10, func(a, b int) int { return 2 * a * b },
			"Uma máquina de Turing tem %d estados e um alfabeto de fita de %d símbolos. Para uma única entrada estado-símbolo, quantas transições possíveis (próximo estado, símbolo escrito e direção) existem? (digite um número).",
			"Escolher um próximo estado entre %d, um símbolo escrito entre %d e uma de duas direções resulta em %d transições."),
		fam2("tm_branching_tree", 2, 5, 2, 8, func(a, b int) int { return ipow(a, b) },
			"Uma máquina de Turing não determinística tem no máximo %d sucessores por configuração e executa até a profundidade %d. Quantas folhas tem sua árvore de computação? (digite um número).",
			"Ramificando por %d em cada um dos %d níveis, obtém-se %d folhas."),
	}},
	{id: "logic.computability_types.halting_problem", label: "Indecidibilidade do problema da parada", families: [3]logicFamily{
		fam1("halt_diagonal_offdiag", 3, 60, func(a int) int { return a * (a - 1) },
			"Uma tabela quadrada de parada para %d programas tem uma entrada para cada par programa-entrada. Quantas entradas fora da diagonal existem? (digite um número).",
			"As %d entradas da diagonal são excluídas do quadrado completo, deixando %d entradas fora da diagonal."),
		fam2("halt_program_strings", 2, 10, 2, 6, func(a, b int) int { return ipow(b, a) },
			"Programas em uma enumeração de comprimento fixo são cadeias de comprimento %d sobre um alfabeto de %d símbolos. Quantos programas existem? (digite um número).",
			"Cada uma das %d posições escolhe um entre %d símbolos, resultando em %d programas."),
		fam2("halt_bounded_steps", 2, 50, 2, 100, func(a, b int) int { return a * b },
			"Um simulador de parada limitada executa cada um dos %d programas por %d passos. Quantos passos simulados são realizados no total? (digite um número).",
			"Simular %d programas por %d passos cada realiza %d passos no total."),
	}},
	{id: "logic.computability_types.rice_theorem", label: "Teorema de Rice", families: [3]logicFamily{
		fam2("rice_behavior_properties", 10, 40, 2, 15, func(a, b int) int { return ipow(2, b) },
			"Entre %d programas existem %d classes distintas de comportamento extensional. Quantas propriedades extensionais (uniões de classes) existem? (digite um número).",
			"Os %d programas se dividem em %d classes de comportamento, e escolher quais classes pertencem a uma propriedade resulta em %d propriedades extensionais."),
		fam1("rice_pair_checks", 5, 80, func(a int) int { return choose(a, 2) },
			"Um conjunto finito de %d programas é verificado aos pares quanto à equivalência extensional. Quantos pares não ordenados são verificados? (digite um número).",
			"Escolher dois programas entre os %d programas resulta em %d pares não ordenados."),
		fam1("rice_nontrivial_subset_properties", 3, 30, func(a int) int { return ipow(2, a) - 2 },
			"Existem %d programas em um universo finito. Quantos subconjuntos não triviais de programas existem? (digite um número).",
			"Os %d programas têm um número de subconjuntos que é potência de dois, e excluir o subconjunto vazio e o subconjunto completo deixa %d subconjuntos não triviais."),
	}},
	{id: "logic.computability_types.turing_degrees", label: "Graus de Turing", families: [3]logicFamily{
		fam2("tdeg_subset_tuples", 2, 10, 2, 5, func(a, b int) int { return ipow(2, a*b) },
			"Um análogo finito dos graus de Turing usa subconjuntos de um conjunto de %d elementos. Quantas %d-uplas ordenadas de subconjuntos existem? (digite um número).",
			"Cada um dos %d elementos tem uma escolha independente de dentro ou fora para cada um dos %d subconjuntos, resultando em %d tuplas."),
		fam2("tdeg_reduction_functions", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"Uma redução computável mapeia um conjunto de %d elementos de programas para um conjunto de %d elementos de índices. Quantas funções poderiam servir como reduções? (digite um número).",
			"Cada um dos %d elementos do domínio escolhe um entre %d índices, resultando em %d funções de redução."),
		fam1("tdeg_incomparable_pairs", 5, 80, func(a int) int { return choose(a, 2) },
			"Uma estrutura de graus finita tem %d graus dois a dois incomparáveis. Quantos pares não ordenados podem ser comparados? (digite um número).",
			"Escolher dois dos %d graus resulta em %d pares não ordenados."),
	}},
	{id: "logic.computability_types.arithmetical_hierarchy", label: "Hierarquia aritmética", families: [3]logicFamily{
		fam2("ah_quantifier_variables", 1, 10, 1, 12, func(a, b int) int { return a * b },
			"Uma fórmula prenex tem %d blocos de quantificadores, cada um contendo %d variáveis. Quantas variáveis ocorrem em seu prefixo? (digite um número).",
			"Multiplicar %d blocos por %d variáveis por bloco resulta em %d variáveis de prefixo."),
		fam2("ah_alternation_prefixes", 8, 20, 1, 6, func(a, b int) int { return 2 * choose(a-1, b) },
			"Quantas cadeias de prefixo de quantificadores de comprimento %d sobre existe e para todo têm exatamente %d alternâncias? (digite um número).",
			"Um prefixo de comprimento %d tem duas escolhas para seu primeiro quantificador e %d posições de alternação entre suas lacunas, resultando em %d prefixos."),
		fam2("ah_bounded_search_steps", 2, 30, 2, 100, func(a, b int) int { return a * (b + 1) },
			"Uma busca existencial limitada testa cada uma das %d entradas contra todos os valores de 0 até %d. Quantas verificações de candidatos são realizadas? (digite um número).",
			"Cada uma das %d entradas testa %d mais 1 valores, resultando em %d verificações no total."),
	}},
	{id: "logic.computability_types.lambda_untyped", label: "Cálculo lambda não tipado", families: [3]logicFamily{
		fam2("lam_tree_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"Um termo lambda não tipado tem %d nós de aplicação binária e %d nós de abstração. Quantos nós tem sua árvore sintática? (digite um número).",
			"Com %d nós de aplicação e %d nós de abstração, a árvore de aplicação contribui com uma folha de variável a mais que os nós de aplicação, resultando em %d nós no total."),
		fam2("lam_church_exponent", 2, 8, 2, 6, func(a, b int) int { return ipow(a, b) },
			"Nos numerais de Church, aplicar o termo exponencial ao numeral %d e ao numeral %d produz o numeral de qual número natural? (digite um número).",
			"A exponenciação de Church de base %d elevada ao expoente %d resulta em %d."),
		fam2("lam_substitution_occurrences", 2, 20, 2, 20, func(a, b int) int { return a * b },
			"Um termo lambda contém %d ocorrências livres de uma variável x e um termo com %d ocorrências de variável é substituído por x. Quantas ocorrências de variável aparecem nos locais substituídos? (digite um número).",
			"Substituir cada uma das %d ocorrências por uma cópia do termo com %d ocorrências de variável produz %d ocorrências de variável."),
	}},
	{id: "logic.computability_types.lambda_typed", label: "Cálculo lambda simplesmente tipado", families: [3]logicFamily{
		fam2("ltyped_function_inhabitants", 2, 8, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Um tipo finito A tem %d habitantes e o tipo B tem %d habitantes. Quantos habitantes tem o tipo de função de A para B? (digite um número).",
			"Cada uma das %d entradas em A escolhe uma das %d saídas em B, resultando em %d funções."),
		fam2("ltyped_product_inhabitants", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"Um tipo produto A vezes B tem componentes com %d e %d habitantes. Quantos habitantes tem o tipo produto? (digite um número).",
			"Um habitante do produto é um par com %d escolhas para A e %d para B, resultando em %d habitantes."),
		fam2("ltyped_tree_nodes", 1, 15, 1, 12, func(a, b int) int { return 2*a + b + 1 },
			"Um termo lambda simplesmente tipado tem %d nós de aplicação e %d nós de abstração. Quantos nós tem sua árvore sintática? (digite um número).",
			"Com %d nós de aplicação e %d nós de abstração, a árvore sintática tem uma folha de variável a mais que os nós de aplicação, resultando em %d nós no total."),
	}},
	{id: "logic.computability_types.curry_howard", label: "Correspondência de Curry-Howard", families: [3]logicFamily{
		fam2("ch_proof_tree_nodes", 1, 30, 1, 20, func(a, b int) int { return 2*a + b + 1 },
			"Sob Curry-Howard, um termo de prova tem %d nós de aplicação e %d nós de abstração. Quantos nós tem sua árvore sintática? (digite um número).",
			"Com %d nós de aplicação e %d nós de abstração, a árvore de aplicação contribui com uma folha de variável a mais por contagem de aplicação, resultando em %d nós no total."),
		fam2("ch_function_proofs", 2, 7, 2, 12, func(a, b int) int { return ipow(b, a) },
			"O tipo A tem %d termos de prova e o tipo B tem %d termos de prova. Sob Curry-Howard, quantos termos de prova habitam a implicação de A para B? (digite um número).",
			"Uma prova de A para B mapeia cada uma das %d provas de A para uma das %d provas de B, resultando em %d termos de prova."),
		fam2("ch_disjunction_proofs", 2, 50, 2, 50, func(a, b int) int { return a + b },
			"O tipo A tem %d termos de prova e o tipo B tem %d termos de prova. Sob Curry-Howard, quantos termos de prova habitam a disjunção A ou B? (digite um número).",
			"Uma prova da disjunção é marcada com uma das %d provas de A ou uma das %d provas de B, resultando em %d termos de prova."),
	}},
	{id: "logic.computability_types.dependent_types", label: "Tipos dependentes e assistentes de prova", families: [3]logicFamily{
		fam2("dep_vector_count", 2, 8, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Um tipo vetor dependente tem comprimento %d e entradas de um alfabeto de tamanho %d. Quantos vetores ele contém? (digite um número).",
			"Um vetor de comprimento %d tem essa quantidade de posições independentes, cada uma escolhendo uma das %d entradas, resultando em %d vetores."),
		fam2("dep_sigma_count", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"Um tipo par dependente tem um tipo base com %d elementos e cada fibra tem %d elementos. Quantos pares dependentes existem? (digite um número).",
			"Escolher o elemento base (%d escolhas) e depois o elemento da fibra (%d escolhas) resulta em %d pares dependentes."),
		fam2("dep_pi_count", 2, 8, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Um tipo de função dependente Pi tem %d elementos base e cada fibra tem %d elementos. Quantas funções dependentes existem? (digite um número).",
			"Cada um dos %d elementos base escolhe um dos %d elementos da fibra independentemente, resultando em %d funções dependentes."),
	}},
}

// Register binds all 50 logic generators to reg.
func Register(reg *generator.Registry) {
	for i := range logicConcepts {
		g := &logicConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *logicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	f := g.families[kp-1]
	vals := [3]int{}
	for i := 0; i < f.params; i++ {
		vals[i] = limit(f.ranges[i][0], f.ranges[i][1])
	}
	ans := f.formula(vals[0], vals[1], vals[2])
	var question, explanation string
	switch f.params {
	case 1:
		question = fmt.Sprintf(f.question, vals[0])
		explanation = fmt.Sprintf(f.explanation, vals[0], ans)
	case 2:
		question = fmt.Sprintf(f.question, vals[0], vals[1])
		explanation = fmt.Sprintf(f.explanation, vals[0], vals[1], ans)
	case 3:
		question = fmt.Sprintf(f.question, vals[0], vals[1], vals[2])
		explanation = fmt.Sprintf(f.explanation, vals[0], vals[1], vals[2], ans)
	}
	facts := map[string]string{
		"concept": g.id,
		"kp":      strconv.Itoa(kp),
		"kind":    f.kind,
		"answer":  strconv.Itoa(ans),
	}
	keys := [3]string{"a", "b", "c"}
	for i := 0; i < f.params; i++ {
		facts[keys[i]] = strconv.Itoa(vals[i])
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(ans),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func choose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func catalan(n int) int {
	if n < 0 {
		return 0
	}
	return choose(2*n, n) / (n + 1)
}

func sumBinom(n, k int) int {
	out := 0
	for i := 0; i <= k && i <= n; i++ {
		out += choose(n, i)
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func countCongruence(mod, res, n int) int {
	first := res
	if res == 0 {
		first = mod
	}
	if first > n || mod <= 0 {
		return 0
	}
	return (n-first)/mod + 1
}
