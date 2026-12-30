// Package algebraicgeometry generates the Algebraic Geometry domain.
// Every family computes a numeric invariant from algebraic-geometry operands
// and publishes the operands and answer in Facts for independent recomputation.

package algebraicgeometry

import (
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type agOperand struct {
	name string
	lo   int
	hi   int
}

type agFamily struct {
	kind        string
	formula     string
	operands    []agOperand
	question    string
	explanation string
}

type agConcept struct {
	id       string
	label    string
	families [3]agFamily
}

var agConcepts = []agConcept{
	{
		id:    "ag.affine.variety",
		label: "Conjuntos algébricos afins",
		families: [3]agFamily{
			{kind: "ag_affine_variety_monomials_leq", formula: "choose_leq", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "Um conjunto algébrico afim em {a} variáveis é definido usando todos os monômios de grau total no máximo {b}. Quantos desses monômios ocorrem? (digite um número)", explanation: "Tuplas de expoentes fracamente crescentes de grau total no máximo {b} em {a} variáveis correspondem a escolher {b} itens de {a} + {b} posições, então a contagem é choose({a} + {b}, {b}) = {ans}."},
			{kind: "ag_affine_variety_hyperplane_points_fq", formula: "linear_affine", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 5}}, question: "Uma equação linear não nula define um hiperplano afim dentro do espaço afim de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos esse hiperplano contém? (digite um número)", explanation: "Uma coordenada é determinada pelas outras {b} - 1 coordenadas, cada uma com {a} escolhas, então o hiperplano tem {a} elevado à potência {b} - 1 = {ans} pontos."},
			{kind: "ag_affine_variety_two_equations_points_fq", formula: "two_linear", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 3, hi: 6}}, question: "Duas equações lineares independentes são impostas ao espaço afim de dimensão {b} sobre o corpo com {a} elementos. Quantas soluções comuns existem? (digite um número)", explanation: "Duas restrições independentes deixam {b} - 2 coordenadas livres sobre {a} elementos do corpo, dando {a} elevado à potência {b} - 2 = {ans} pontos."},
		},
	},
	{
		id:    "ag.affine.zariski",
		label: "Topologia de Zariski no espaço afim",
		families: [3]agFamily{
			{kind: "ag_affine_zariski_closed_subsets_finite_line", formula: "closed_line", operands: []agOperand{{name: "a", lo: 2, hi: 8}}, question: "Sobre o corpo finito com {a} elementos, a topologia de Zariski na reta afim é discreta porque os conjuntos de anulamento de polinômios são finitos. Quantos subconjuntos fechados a reta tem? (digite um número)", explanation: "A reta afim tem {a} pontos e todo subconjunto é fechado, então o conjunto das partes tem 2 elevado à potência {a} = {ans} elementos."},
			{kind: "ag_affine_zariski_principal_open_line", formula: "line_avoid", operands: []agOperand{{name: "a", lo: 5, hi: 16}, {name: "b", lo: 1, hi: 3}}, question: "Um aberto principal na reta afim sobre um corpo com {a} elementos remove as {b} raízes distintas de um polinômio não nulo. Quantos pontos restam? (digite um número)", explanation: "A reta tem {a} pontos e remover {b} raízes distintas deixa {a} - {b} = {ans} pontos."},
			{kind: "ag_affine_zariski_affine_space_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "O espaço afim de dimensão {b} sobre o corpo com {a} elementos é o espaço ambiente da topologia de Zariski. Quantos pontos fechados ele contém? (digite um número)", explanation: "Cada uma das {b} coordenadas é escolhida independentemente entre {a} elementos do corpo, dando {a} elevado à potência {b} = {ans} pontos."},
		},
	},
	{
		id:    "ag.affine.coordinate_ring",
		label: "Anéis de coordenadas de variedades afins",
		families: [3]agFamily{
			{kind: "ag_affine_coordinate_ring_zero_dimensional_basis", formula: "quotient_basis", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 7}}, question: "Um anel de coordenadas quociente de dimensão zero tem ideal definidor gerado pelas {a}-ésimas e {b}-ésimas potências de duas variáveis. Qual é sua dimensão como espaço vetorial sobre o corpo base? (digite um número)", explanation: "Os monômios padrão têm primeiro expoente menor que {a} e segundo expoente menor que {b}, então há {a} vezes {b} = {ans} elementos de base."},
			{kind: "ag_affine_coordinate_ring_bounded_degree_monomials", formula: "choose_leq", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "O anel de coordenadas de uma variedade afim em {a} variáveis é filtrado pelo grau do polinômio, e o grau no máximo {b} tem uma base de monômios. Quantos monômios têm grau total no máximo {b}? (digite um número)", explanation: "O número de monômios de grau total no máximo {b} em {a} variáveis é choose({a} + {b}, {b}) = {ans}."},
			{kind: "ag_affine_coordinate_ring_linear_quotient_points_fq", formula: "linear_affine", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 5}}, question: "O anel de coordenadas de um hiperplano no espaço afim de dimensão {b} sobre o corpo com {a} elementos é examinado em pontos fechados. Quantos pontos fechados o hiperplano tem? (digite um número)", explanation: "Resolver para uma coordenada entre {b} variáveis sobre {a} elementos do corpo deixa {a} elevado à potência {b} - 1 = {ans} pontos."},
		},
	},
	{
		id:    "ag.affine.nullstellensatz",
		label: "Nullstellensatz de Hilbert",
		families: [3]agFamily{
			{kind: "ag_affine_nullstellensatz_vanishing_conditions_dim", formula: "interpolation", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Polinômios de grau no máximo {a} na reta afim se anulam em {b} pontos distintos sobre um corpo infinito. Qual é a dimensão desse espaço de polinômios? (digite um número)", explanation: "Grau no máximo {a} dá dimensão {a} + 1, e {b} avaliações pontuais independentes impõem {b} condições, deixando {a} + 1 - {b} = {ans}."},
			{kind: "ag_affine_nullstellensatz_common_zero_hyperplane", formula: "linear_affine", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 5}}, question: "Um polinômio linear em {b} variáveis sobre o corpo algebricamente fechado com {a} elementos define seu conjunto de zeros comum. Quantos pontos estão nesse conjunto de zeros? (digite um número)", explanation: "Sobre o corpo com {a} elementos, uma coordenada é determinada pelas {b} - 1 coordenadas restantes, dando {a} elevado à potência {b} - 1 = {ans} pontos."},
			{kind: "ag_affine_nullstellensatz_radical_graded_monomials", formula: "choose_exact", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "Um ideal homogêneo radical em um anel de coordenadas em {a} variáveis tem parte graduada de grau {b} gerada por todos os monômios de grau exato {b}. Quantos monômios a geram? (digite um número)", explanation: "Monômios de grau exato {b} em {a} variáveis correspondem a composições fracas de {b} em {a} partes, dando choose({a} + {b} - 1, {b}) = {ans}."},
		},
	},
	{
		id:    "ag.affine.irreducible",
		label: "Variedades irredutíveis e componentes",
		families: [3]agFamily{
			{kind: "ag_affine_irreducible_line_arrangement_components", formula: "components", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma hipersuperfície redutível no espaço afim é a união de {a} hiperplanos lineares irredutíveis distintos sobre um corpo algebricamente fechado. Quantas componentes irredutíveis ela tem? (digite um número)", explanation: "Hiperplanos lineares distintos são irredutíveis e ocorrem como as componentes primas minimais da união, então a contagem de componentes é {a} = {ans}."},
			{kind: "ag_affine_irreducible_complete_intersection_dimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Uma variedade afim irredutível está contida no espaço afim de dimensão {a} e é definida por {b} equações de hipersuperfície independentes. Qual é sua dimensão? (digite um número)", explanation: "Cada hipersuperfície independente diminui a dimensão ambiente em um, então a dimensão é {a} - {b} = {ans}."},
			{kind: "ag_affine_irreducible_homogeneous_piece_monomials", formula: "choose_exact", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "O anel de coordenadas homogêneo de uma variedade irredutível em {a} variáveis tem parte de grau {b} com todos os monômios de grau {b}. Quantos monômios formam essa parte? (digite um número)", explanation: "O número de monômios de grau exato {b} em {a} variáveis é choose({a} + {b} - 1, {b}) = {ans}."},
		},
	},
	{
		id:    "ag.affine.morphisms",
		label: "Aplicações polinomiais e morfismos",
		families: [3]agFamily{
			{kind: "ag_affine_morphisms_polynomial_map_families_fq", formula: "poly_maps", operands: []agOperand{{name: "a", lo: 5, hi: 13}, {name: "b", lo: 1, hi: 3}}, question: "As aplicações polinomiais da reta afim sobre o corpo com {a} elementos são dadas por polinômios de grau no máximo {b}, onde {b} é menor que {a}. Quantos polinômios desse tipo existem? (digite um número)", explanation: "Um polinômio de grau no máximo {b} tem {b} + 1 coeficientes escolhidos entre {a} elementos do corpo, o que dá {a} elevado a {b} + 1 = {ans}."},
			{kind: "ag_affine_morphisms_composition_degree", formula: "comp_degree", operands: []agOperand{{name: "a", lo: 2, hi: 8}, {name: "b", lo: 2, hi: 8}}, question: "Um morfismo polinomial dominante de grau {a} entre retas afins é composto com um morfismo polinomial de grau {b}. Qual é o grau do morfismo composto? (digite um número)", explanation: "Os graus se multiplicam na composição de aplicações polinomiais dominantes, então o composto tem grau {a} vezes {b} = {ans}."},
			{kind: "ag_affine_morphisms_domain_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Um morfismo é definido no espaço afim de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos fechados o seu domínio contém? (digite um número)", explanation: "Cada uma das {b} coordenadas pode ser qualquer um dos {a} elementos do corpo, o que dá {a} elevado a {b} = {ans} pontos do domínio."},
		},
	},
	{
		id:    "ag.affine.hypersurface",
		label: "Hipersuperfícies afins",
		families: [3]agFamily{
			{kind: "ag_affine_hypersurface_hypersurface_dimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 3, hi: 13}, {name: "b", lo: 1, hi: 3}}, question: "Uma interseção completa afim é definida por {b} equações polinomiais independentes dentro do espaço afim de dimensão {a}. Qual é a dimensão da interseção completa? (digite um número)", explanation: "A codimensão é igual ao número de equações independentes, então a dimensão é {a} - {b} = {ans}."},
			{kind: "ag_affine_hypersurface_two_axes_points_fq", formula: "cross_points", operands: []agOperand{{name: "a", lo: 2, hi: 15}}, question: "A união de dois eixos coordenados distintos no plano afim sobre o corpo com {a} elementos é uma hipersuperfície afim. Quantos pontos fechados essa união tem? (digite um número)", explanation: "Cada eixo tem {a} pontos e eles compartilham a origem uma vez, então a união tem {a} + {a} - 1 = {ans} pontos."},
			{kind: "ag_affine_hypersurface_degree_bound_monomials", formula: "choose_leq", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "Uma hipersuperfície no espaço afim de dimensão {a} é examinada por meio de polinômios de grau total no máximo {b}. Quantos monômios podem aparecer em um polinômio desse tipo? (digite um número)", explanation: "Os monômios de grau total no máximo {b} em {a} variáveis são contados por choose({a} + {b}, {b}) = {ans}."},
		},
	},
	{
		id:    "ag.affine.linear_variety",
		label: "Variedades lineares e subespaços afins",
		families: [3]agFamily{
			{kind: "ag_affine_linear_variety_solution_dimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Uma variedade linear no espaço afim de dimensão {a} é definida por {b} equações lineares independentes. Qual é a sua dimensão? (digite um número)", explanation: "Cada equação linear independente remove um grau de liberdade, então a dimensão é {a} - {b} = {ans}."},
			{kind: "ag_affine_linear_variety_hyperplane_points_fq", formula: "linear_affine", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 6}}, question: "Um hiperplano linear no espaço afim de dimensão {b} sobre o corpo com {a} elementos é uma variedade linear. Quantos pontos ele contém? (digite um número)", explanation: "Fixando {b} - 1 coordenadas livremente de {a} maneiras, determina-se a última coordenada, o que dá {a} elevado a {b} - 1 = {ans} pontos."},
			{kind: "ag_affine_linear_variety_codimension_two_points_fq", formula: "two_linear", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 3, hi: 6}}, question: "Um subespaço linear de codimensão dois do espaço afim de dimensão {b} é definido sobre o corpo com {a} elementos. Quantos pontos ele contém? (digite um número)", explanation: "Duas equações lineares independentes deixam {b} - 2 coordenadas livres sobre {a} elementos, o que dá {a} elevado a {b} - 2 = {ans} pontos."},
		},
	},
	{
		id:    "ag.affine.vanishing_ideal",
		label: "Ideais de anulamento e correspondência ideal-variedade",
		families: [3]agFamily{
			{kind: "ag_affine_vanishing_ideal_interpolation_kernel_dim", formula: "interpolation", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "O ideal de anulamento de {b} pontos distintos na reta afim é intersectado com polinômios de grau no máximo {a}. Qual é a dimensão desse espaço limitado em grau? (digite um número)", explanation: "Os polinômios de grau no máximo {a} têm dimensão {a} + 1, e anular-se em {b} pontos distintos corta {b} dimensões independentes, deixando {ans}."},
			{kind: "ag_affine_vanishing_ideal_standard_monomial_dim", formula: "quotient_basis", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 7}}, question: "Um ideal de anulamento em duas variáveis contém as {a}-ésimas e {b}-ésimas potências das variáveis coordenadas. Qual é a dimensão do anel quociente? (digite um número)", explanation: "O quociente tem monômios padrão com expoentes menores que {a} e menores que {b}, então sua dimensão é {a} vezes {b} = {ans}."},
			{kind: "ag_affine_vanishing_ideal_degree_filtered_monomials", formula: "choose_leq", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "O anel de coordenadas de um padrão de anulamento finito em {a} variáveis é filtrado por grau total até {b}. Quantos monômios estão disponíveis até o grau {b}? (digite um número)", explanation: "O número de monômios de grau total no máximo {b} em {a} variáveis é choose({a} + {b}, {b}) = {ans}."},
		},
	},
	{
		id:    "ag.affine.groebner_geometry",
		label: "Bases de Groebner e formas normais",
		families: [3]agFamily{
			{kind: "ag_affine_groebner_geometry_standard_monomials_dim", formula: "quotient_basis", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 7}}, question: "Uma base de Groebner em duas variáveis tem monômios líderes x elevado a {a} e y elevado a {b}. Qual é a dimensão do espaço vetorial do quociente pelo ideal líder? (digite um número)", explanation: "Os monômios padrão evitam ambos os monômios líderes, então os expoentes variam abaixo de {a} e abaixo de {b}, o que dá {a} vezes {b} = {ans} formas normais."},
			{kind: "ag_affine_groebner_geometry_normal_forms_exact_degree", formula: "choose_exact", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "Uma base de Groebner graduada reduz polinômios de grau {b} em {a} variáveis a formas normais geradas por monômios de grau exato. Quantos monômios desse tipo existem? (digite um número)", explanation: "Os monômios de grau exato {b} em {a} variáveis são contados por composições fracas, o que dá choose({a} + {b} - 1, {b}) = {ans}."},
			{kind: "ag_affine_groebner_geometry_initial_degree_monomials", formula: "choose_leq", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "Um ideal inicial é filtrado por grau total no máximo {b} em um anel de polinômios em {a} variáveis. Quantos monômios de grau no máximo {b} podem aparecer? (digite um número)", explanation: "Pelo método das estrelas e barras, a contagem é choose({a} + {b}, {b}) = {ans}."},
		},
	},
	{
		id:    "ag.projective.space",
		label: "Espaço projetivo",
		families: [3]agFamily{
			{kind: "ag_projective_space_projective_points_fq", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "O espaço projetivo de dimensão {b} sobre o corpo com {a} elementos é o quociente dos vetores não nulos pelos escalares não nulos. Quantos pontos projetivos ele contém? (digite um número)", explanation: "O número de vetores não nulos é {a} elevado a {b} + 1, e cada reta contém {a} - 1 escalares não nulos, então a contagem é ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans}."},
			{kind: "ag_projective_space_affine_chart_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Uma carta afim padrão do espaço projetivo de dimensão {b} sobre o corpo com {a} elementos é o espaço afim de dimensão {b}. Quantos pontos essa carta contém? (digite um número)", explanation: "A carta é o espaço afim de dimensão {b} sobre {a} elementos, então ela tem {a} elevado à potência {b} = {ans} pontos."},
			{kind: "ag_projective_space_complement_of_divisor_points", formula: "line_avoid", operands: []agOperand{{name: "a", lo: 5, hi: 16}, {name: "b", lo: 1, hi: 3}}, question: "Uma curva racional dentro do espaço projetivo sobre um corpo com {a} elementos tem um divisor de zeros de grau {b} removido para formar um aberto afim. Quantos de seus {a} pontos afins permanecem? (digite um número)", explanation: "Remover {b} pontos distintos dos {a} pontos da reta afim deixa {a} - {b} = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.charts",
		label: "Cartas afins do espaço projetivo",
		families: [3]agFamily{
			{kind: "ag_projective_charts_chart_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Uma carta afim do espaço projetivo sobre o corpo com {a} elementos é isomorfa ao espaço afim de dimensão {b}. Quantos pontos estão nessa carta? (digite um número)", explanation: "O espaço afim de dimensão {b} sobre {a} elementos tem {a} elevado à potência {b} = {ans} pontos."},
			{kind: "ag_projective_charts_glued_projective_points", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "As cartas afins padrão cobrem o espaço projetivo de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos projetivos são cobertos no total? (digite um número)", explanation: "Contar os subespaços unidimensionais de {a} elevado a {b} + 1 vetores dá ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos projetivos."},
			{kind: "ag_projective_charts_chart_hyperplane_points", formula: "linear_affine", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 5}}, question: "Dentro de uma carta afim de dimensão {b} sobre o corpo com {a} elementos, um hiperplano recorta um subespaço linear afim. Quantos pontos essa fatia contém? (digite um número)", explanation: "Uma coordenada é fixada pela equação linear, deixando {b} - 1 coordenadas livres sobre {a} elementos e {a} elevado à potência {b} - 1 = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.projective_subspaces",
		label: "Subespaços projetivos e incidência",
		families: [3]agFamily{
			{kind: "ag_projective_projective_subspaces_subspace_dimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Um subespaço projetivo está no espaço projetivo de dimensão {a} e é recortado por {b} equações lineares independentes. Qual é sua dimensão projetiva? (digite um número)", explanation: "Cada hiperplano independente reduz a dimensão projetiva em um, então a dimensão é {a} - {b} = {ans}."},
			{kind: "ag_projective_projective_subspaces_subspace_points_fq", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Um subespaço projetivo de dimensão {b} é definido sobre o corpo com {a} elementos. Quantos pontos racionais ele contém? (digite um número)", explanation: "Um espaço projetivo de dimensão {b} sobre {a} elementos tem ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
			{kind: "ag_projective_projective_subspaces_incidence_affine_points", formula: "two_linear", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 3, hi: 6}}, question: "Duas equações lineares independentes definem um subespaço projetivo cuja carta afim padrão é um espaço afim de dimensão {b} - 2 sobre o corpo com {a} elementos. Quantos pontos estão na carta? (digite um número)", explanation: "A carta tem {b} - 2 coordenadas livres sobre {a} elementos, dando {a} elevado à potência {b} - 2 = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.homogeneous_ideal",
		label: "Ideais homogêneos e anéis de coordenadas graduados",
		families: [3]agFamily{
			{kind: "ag_projective_homogeneous_ideal_graded_piece_monomials", formula: "choose_exact", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "Um ideal homogêneo em um anel de polinômios graduado em {a} variáveis tem parte de grau {b} com todos os monômios de grau exato. Quantos monômios geram essa parte? (digite um número)", explanation: "Monômios de grau exato {b} em {a} variáveis são contados por choose({a} + {b} - 1, {b}) = {ans}."},
			{kind: "ag_projective_homogeneous_ideal_homogeneous_quotient_dim", formula: "quotient_basis", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 7}}, question: "Um quociente homogêneo de dimensão zero em duas variáveis tem geradores x elevado a {a} e y elevado a {b}. Qual é a dimensão total da sua função de Hilbert? (digite um número)", explanation: "Monômios padrão combinam um expoente menor que {a} com um expoente menor que {b}, dando {a} vezes {b} = {ans}."},
			{kind: "ag_projective_homogeneous_ideal_homogeneous_filtered_monomials", formula: "choose_leq", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "O anel de coordenadas homogêneo em {a} variáveis é examinado através de monômios de grau no máximo {b}. Quantos monômios podem aparecer? (digite um número)", explanation: "O método das estrelas e barras conta monômios de grau total no máximo {b} em {a} variáveis como choose({a} + {b}, {b}) = {ans}."},
		},
	},
	{
		id:    "ag.projective.projective_variety",
		label: "Variedades projetivas",
		families: [3]agFamily{
			{kind: "ag_projective_projective_variety_projective_points_fq", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Uma variedade projetiva está imersa no espaço projetivo de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos esse espaço projetivo ambiente contém? (digite um número)", explanation: "O espaço projetivo de dimensão {b} sobre {a} elementos tem ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
			{kind: "ag_projective_projective_variety_projective_line_open", formula: "proj_line_open", operands: []agOperand{{name: "a", lo: 3, hi: 16}, {name: "b", lo: 1, hi: 3}}, question: "Um divisor de grau {b} é removido da reta projetiva sobre um corpo com {a} elementos para deixar um aberto de uma variedade projetiva. Quantos pontos racionais permanecem? (digite um número)", explanation: "A reta projetiva tem {a} + 1 pontos e o divisor remove {b} pontos, deixando {a} + 1 - {b} = {ans}."},
			{kind: "ag_projective_projective_variety_hyperplane_section_points", formula: "linear_affine", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 5}}, question: "Uma carta afim padrão de uma seção hiperplana no espaço projetivo de dimensão {b} é um espaço afim de dimensão {b} - 1 sobre o corpo com {a} elementos. Quantos pontos estão nessa carta? (digite um número)", explanation: "A fatia afim tem {b} - 1 coordenadas livres sobre {a} elementos, dando {a} elevado à potência {b} - 1 = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.homogenization",
		label: "Homogeneização e desomogeneização",
		families: [3]agFamily{
			{kind: "ag_projective_homogenization_homogenized_monomials", formula: "homogeneous_monomials", operands: []agOperand{{name: "a", lo: 3, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "A homogeneização expressa um polinômio como um polinômio homogêneo de grau {b} em {a} variáveis homogêneas. Quantos monômios de grau {b} podem ocorrer? (digite um número)", explanation: "Monômios de grau {b} em {a} variáveis homogêneas são contados por choose({a} + {b} - 1, {b}) = {ans}."},
			{kind: "ag_projective_homogenization_homogenized_ambient_points", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Uma equação homogeneizada vive no espaço projetivo {b} sobre o corpo com {a} elementos. Quantos pontos projetivos o espaço ambiente contém? (digite um número)", explanation: "O número de retas no espaço de dimensão {a} elevado a {b} + 1 é ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans}."},
			{kind: "ag_projective_homogenization_dehomogenized_line_roots", formula: "line_avoid", operands: []agOperand{{name: "a", lo: 5, hi: 16}, {name: "b", lo: 1, hi: 3}}, question: "A desomogeneização no infinito coloca {b} raízes distintas na reta afim sobre um corpo com {a} elementos. Quantos pontos evitam essas raízes? (digite um número)", explanation: "A reta afim tem {a} pontos e {b} raízes removidas, restando {a} - {b} = {ans}."},
		},
	},
	{
		id:    "ag.projective.bezout",
		label: "Teorema de Bézout",
		families: [3]agFamily{
			{kind: "ag_projective_bezout_intersection_multiplicity_total", formula: "bezout", operands: []agOperand{{name: "a", lo: 2, hi: 8}, {name: "b", lo: 2, hi: 8}}, question: "Duas curvas projetivas planas de graus {a} e {b} não têm componente comum sobre um corpo algebricamente fechado. Quantos pontos de interseção o teorema de Bézout conta com multiplicidade? (digite um número)", explanation: "O teorema de Bézout multiplica os graus quando não existe componente comum, então o total é {a} vezes {b} = {ans}."},
			{kind: "ag_projective_bezout_affine_points_after_infinity", formula: "bezout_minus_c", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 6}, {name: "c", lo: 1, hi: 4}}, question: "Duas curvas projetivas planas de graus {a} e {b} se encontram com multiplicidade total de Bézout {a} vezes {b}, e {c} dessas interseções estão no infinito. Quantas interseções estão no plano afim? (digite um número)", explanation: "A multiplicidade total é {a} vezes {b} e remover {c} pontos no infinito deixa {a} vezes {b} - {c} = {ans}."},
			{kind: "ag_projective_bezout_ambient_projective_points", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "O teorema de Bézout é aplicado dentro do espaço projetivo {b} sobre o corpo com {a} elementos. Quantos pontos esse espaço ambiente tem? (digite um número)", explanation: "O espaço projetivo de dimensão {b} sobre {a} elementos tem ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.segre",
		label: "Mergulhos de Segre",
		families: [3]agFamily{
			{kind: "ag_projective_segre_ambient_dimension", formula: "segre", operands: []agOperand{{name: "a", lo: 1, hi: 5}, {name: "b", lo: 1, hi: 5}}, question: "O mergulho de Segre mapeia o produto de espaços projetivos de dimensões {a} e {b} em um espaço projetivo. Qual é a dimensão do espaço projetivo ambiente? (digite um número)", explanation: "O produto tensorial de espaços vetoriais de dimensões {a} + 1 e {b} + 1 tem dimensão ({a} + 1)({b} + 1), e projetivizar subtrai um, dando {ans}."},
			{kind: "ag_projective_segre_image_dimension", formula: "add", operands: []agOperand{{name: "a", lo: 1, hi: 8}, {name: "b", lo: 1, hi: 8}}, question: "A variedade de Segre dentro de seu espaço projetivo ambiente é a imagem de um produto de espaços projetivos de dimensões {a} e {b}. Qual é a dimensão da variedade de Segre? (digite um número)", explanation: "O produto de espaços de dimensões {a} e {b} tem dimensão {a} + {b} = {ans}."},
			{kind: "ag_projective_segre_chart_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Uma carta afim padrão do espaço projetivo ambiente de Segre é o espaço afim {b} sobre o corpo com {a} elementos. Quantos pontos essa carta contém? (digite um número)", explanation: "O espaço afim de dimensão {b} sobre {a} elementos tem {a} elevado à potência {b} = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.veronese",
		label: "Mergulhos de Veronese",
		families: [3]agFamily{
			{kind: "ag_projective_veronese_ambient_dimension", formula: "veronese", operands: []agOperand{{name: "a", lo: 1, hi: 4}, {name: "b", lo: 2, hi: 4}}, question: "O mergulho de Veronese de grau {b} mapeia o espaço projetivo {a} em um espaço projetivo maior usando todos os monômios de grau {b}. Qual é a dimensão do alvo ambiente? (digite um número)", explanation: "Há choose({a} + {b}, {b}) monômios de grau {b} em {a} + 1 variáveis, então a dimensão projetiva alvo é choose({a} + {b}, {b}) - 1 = {ans}."},
			{kind: "ag_projective_veronese_number_of_degree_monomials", formula: "homogeneous_monomials", operands: []agOperand{{name: "a", lo: 3, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "A construção de Veronese em grau {b} usa todos os monômios desse grau em {a} variáveis homogêneas. Quantos monômios existem? (digite um número)", explanation: "Monômios de grau {b} em {a} variáveis homogêneas totalizam choose({a} + {b} - 1, {b}) = {ans}."},
			{kind: "ag_projective_veronese_veronese_source_points_fq", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "O mergulho de Veronese é definido no espaço projetivo {b} sobre o corpo com {a} elementos. Quantos pontos de origem ele mapeia? (digite um número)", explanation: "O espaço projetivo {b} sobre {a} elementos contém ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
		},
	},
	{
		id:    "ag.projective.quadrics",
		label: "Cônicas e quádricas",
		families: [3]agFamily{
			{kind: "ag_projective_quadrics_quadratic_monomials", formula: "quadratic_monomials", operands: []agOperand{{name: "a", lo: 2, hi: 11}}, question: "Uma forma quadrática em {a} variáveis afins é construída a partir de monômios quadráticos. Quantos monômios quadráticos podem aparecer? (digite um número)", explanation: "Monômios quadráticos correspondem a pares não ordenados com repetição de {a} variáveis, dando {a}({a} + 1)/2 = {ans}."},
			{kind: "ag_projective_quadrics_projective_conic_points", formula: "add_one", operands: []agOperand{{name: "a", lo: 5, hi: 20}}, question: "Uma cônica lisa no plano projetivo sobre o corpo com {a} elementos é isomorfa à reta projetiva. Quantos pontos racionais ela tem? (digite um número)", explanation: "A reta projetiva sobre {a} elementos tem {a} + 1 = {ans} pontos, e uma cônica lisa é isomorfa a ela."},
			{kind: "ag_projective_quadrics_quadric_complete_intersection_dim", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 3, hi: 12}, {name: "b", lo: 1, hi: 3}}, question: "Uma interseção completa quádrica afim no espaço afim {a} é definida por {b} equações quádricas independentes. Qual é a sua dimensão? (digite um número)", explanation: "As {b} equações independentes reduzem a dimensão ambiente em {b}, então a dimensão é {a} - {b} = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.function_field",
		label: "Corpos de funções de variedades",
		families: [3]agFamily{
			{kind: "ag_local_geometry_function_field_transcendence_degree", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Uma variedade afim irredutível dentro do espaço afim {a} é definida por {b} equações independentes. Qual é o grau de transcendência de seu corpo de funções sobre o corpo base? (digite um número)", explanation: "O corpo de funções tem grau de transcendência igual à dimensão da variedade, que é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_function_field_monomial_field_coordinates", formula: "choose_exact", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 1, hi: 4}}, question: "O corpo de funções de uma variedade em {a} variáveis contém produtos de coordenadas de grau total {b}. Quantos monômios distintos de grau {b} ocorrem? (insira um número)", explanation: "Monômios exatos de grau {b} em {a} variáveis totalizam choose({a} + {b} - 1, {b}) = {ans}."},
			{kind: "ag_local_geometry_function_field_rational_function_constraints", formula: "interpolation", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Um elemento do corpo de funções representado por um polinômio de grau no máximo {a} na reta afim tem polos prescritos em {b} pontos distintos. Qual é a dimensão do espaço polinomial restante? (insira um número)", explanation: "Polinômios de grau no máximo {a} formam um espaço de dimensão {a} + 1, e {b} restrições de anulamento independentes deixam {a} + 1 - {b} = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.rational_map",
		label: "Aplicações racionais e equivalência birracional",
		families: [3]agFamily{
			{kind: "ag_local_geometry_rational_map_composition_degree", formula: "comp_degree", operands: []agOperand{{name: "a", lo: 2, hi: 8}, {name: "b", lo: 2, hi: 8}}, question: "Uma aplicação racional dominante de grau {a} entre curvas algébricas é composta com uma aplicação racional dominante de grau {b}. Qual é o grau da aplicação racional composta? (insira um número)", explanation: "Os graus se multiplicam sob composição de aplicações racionais dominantes, então {a} vezes {b} = {ans}."},
			{kind: "ag_local_geometry_rational_map_polynomial_representatives_fq", formula: "poly_maps", operands: []agOperand{{name: "a", lo: 5, hi: 13}, {name: "b", lo: 1, hi: 3}}, question: "Uma família de aplicações racionais na reta afim sobre o corpo com {a} elementos é dada por representantes polinomiais de grau no máximo {b}, com {b} menor que {a}. Quantos representantes existem? (insira um número)", explanation: "Um polinômio de grau no máximo {b} tem {b} + 1 coeficientes de {a} elementos, dando {a} elevado a {b} + 1 = {ans} representantes."},
			{kind: "ag_local_geometry_rational_map_target_projective_points", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Uma aplicação racional tem sua imagem no espaço projetivo {b} sobre o corpo com {a} elementos. Quantos pontos o espaço projetivo alvo contém? (insira um número)", explanation: "A contagem de pontos projetivos é ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.blowup",
		label: "Explosão e divisores excepcionais",
		families: [3]agFamily{
			{kind: "ag_local_geometry_blowup_standard_chart_count", formula: "linear_value", operands: []agOperand{{name: "a", lo: 2, hi: 10}}, question: "A explosão do espaço afim {a} na origem é coberta por cartas afins padrão indexadas por coordenadas. Quantas cartas há nessa cobertura? (insira um número)", explanation: "O divisor excepcional é o espaço projetivo {a} - 1, cuja cobertura afim padrão tem uma carta para cada direção coordenada, dando {a} = {ans} cartas."},
			{kind: "ag_local_geometry_blowup_exceptional_divisor_points_fq", formula: "blowup_exceptional", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 5}}, question: "O divisor excepcional da explosão do espaço afim {a} na origem é o espaço projetivo {a} - 1 sobre o corpo com {b} elementos. Quantos pontos racionais o divisor excepcional contém? (insira um número)", explanation: "O espaço projetivo {a} - 1 sobre {b} elementos tem ({b} elevado a {a} - 1) dividido por ({b} - 1) = {ans} pontos."},
			{kind: "ag_local_geometry_blowup_exceptional_line_points_fq", formula: "add_one", operands: []agOperand{{name: "a", lo: 4, hi: 20}}, question: "Explodir um ponto de uma superfície lisa produz uma curva excepcional isomorfa à reta projetiva sobre o corpo com {a} elementos. Quantos pontos racionais essa curva excepcional tem? (insira um número)", explanation: "A reta projetiva sobre {a} elementos tem {a} + 1 = {ans} pontos."},
		},
	},
	{
		id:    "ag.local_geometry.dimension",
		label: "Dimensão de variedades",
		families: [3]agFamily{
			{kind: "ag_local_geometry_dimension_complete_intersection_dim", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 4, hi: 14}, {name: "b", lo: 1, hi: 3}}, question: "Uma variedade no espaço afim {a} é definida por {b} equações independentes. Qual é sua dimensão de Krull? (insira um número)", explanation: "A dimensão de Krull é igual à dimensão ambiente menos a codimensão, então é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_dimension_local_ring_dimension", formula: "local_ring_dim", operands: []agOperand{{name: "a", lo: 1, hi: 10}}, question: "Em um ponto fechado liso de uma variedade {a}-dimensional, o anel local tem uma dimensão de Krull. Qual é essa dimensão? (insira um número)", explanation: "A localização em um ponto liso preserva a dimensão da variedade, então o anel local tem dimensão {a} = {ans}."},
			{kind: "ag_local_geometry_dimension_hypersurface_codimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 3, hi: 12}, {name: "b", lo: 1, hi: 2}}, question: "Uma subvariedade afim dentro do espaço afim {a} é recortada por {b} equações polinomiais independentes. Qual é sua dimensão? (insira um número)", explanation: "Cada equação independente diminui a dimensão em um, então a variedade tem dimensão {a} - {b} = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.tangent_space",
		label: "Espaço tangente de Zariski",
		families: [3]agFamily{
			{kind: "ag_local_geometry_tangent_space_jacobian_rank_tangent_dim", formula: "tangent_dim", operands: []agOperand{{name: "a", lo: 3, hi: 12}, {name: "b", lo: 1, hi: 3}}, question: "Em um ponto de uma variedade no espaço afim {a}, a matriz jacobiana das equações definidoras tem posto {b}. Qual é a dimensão do espaço tangente de Zariski? (insira um número)", explanation: "O espaço tangente de Zariski é o núcleo da aplicação jacobiana, então sua dimensão é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_tangent_space_smooth_tangent_dimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 3, hi: 12}, {name: "b", lo: 1, hi: 3}}, question: "Uma variedade lisa dentro do espaço afim {a} é definida por {b} equações independentes. Qual é a dimensão de seu espaço tangente em cada ponto? (insira um número)", explanation: "Para uma variedade lisa, a dimensão do espaço tangente é igual à dimensão da variedade, que é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_tangent_space_embedding_dimension_local", formula: "local_ring_dim", operands: []agOperand{{name: "a", lo: 1, hi: 10}}, question: "O espaço tangente de Zariski em um ponto liso de uma variedade {a}-dimensional tem dimensão igual ao número mínimo de parâmetros locais. Qual é essa dimensão? (insira um número)", explanation: "Em um ponto liso, o anel local é regular de dimensão {a}, então o espaço tangente tem dimensão {a} = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.smooth",
		label: "Pontos lisos e singulares",
		families: [3]agFamily{
			{kind: "ag_local_geometry_smooth_ordinary_line_singularities", formula: "arrangement_sing", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma curva plana é a união de {a} retas distintas em posição geral sobre um corpo algebricamente fechado. Quantos pontos de interseção dois a dois existem? (insira um número)", explanation: "Cada par não ordenado de retas se encontra uma vez e a posição geral exclui pontos triplos, dando {a}({a} - 1)/2 = {ans} pontos."},
			{kind: "ag_local_geometry_smooth_singular_jacobian_codim", formula: "tangent_dim", operands: []agOperand{{name: "a", lo: 3, hi: 11}, {name: "b", lo: 1, hi: 3}}, question: "Em um ponto de uma variedade no espaço afim de dimensão {a}, a matriz Jacobiana tem posto {b}. Qual é a dimensão do espaço tangente de Zariski nesse ponto? (digite um número)", explanation: "O espaço tangente é o núcleo da Jacobiana, então sua dimensão é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_smooth_node_axes_points_fq", formula: "cross_points", operands: []agOperand{{name: "a", lo: 2, hi: 16}}, question: "A curva plana formada por dois eixos coordenados distintos sobre um corpo com {a} elementos é singular na origem. Quantos pontos essa curva tem? (digite um número)", explanation: "Cada eixo contribui com {a} pontos e a origem é compartilhada uma vez, então o total é 2 vezes {a} - 1 = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.local_ring",
		label: "Anéis locais de variedades",
		families: [3]agFamily{
			{kind: "ag_local_geometry_local_ring_krull_dimension_smooth", formula: "local_ring_dim", operands: []agOperand{{name: "a", lo: 1, hi: 10}}, question: "Em um ponto liso de uma variedade de dimensão {a}, o anel local é regular. Qual é sua dimensão de Krull? (digite um número)", explanation: "Um anel local regular em um ponto liso tem dimensão igual à dimensão da variedade, que é {a} = {ans}."},
			{kind: "ag_local_geometry_local_ring_maximal_ideal_tangent_dim", formula: "tangent_dim", operands: []agOperand{{name: "a", lo: 2, hi: 11}, {name: "b", lo: 1, hi: 3}}, question: "O anel local em um ponto fechado de uma variedade no espaço afim de dimensão {a} tem dimensão de imersão determinada por uma Jacobiana de posto {b}. Qual é a dimensão de imersão? (digite um número)", explanation: "A dimensão do espaço tangente é a dimensão de imersão do anel local, então é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_local_ring_vanishing_order_product", formula: "vanishing_order", operands: []agOperand{{name: "a", lo: 1, hi: 9}, {name: "b", lo: 1, hi: 9}}, question: "Duas funções em um anel local se anulam com ordens {a} e {b} no mesmo ponto liso. Qual é a ordem de anulamento do produto delas? (digite um número)", explanation: "A valoração de ordem é aditiva sob multiplicação em um anel local regular, então o produto se anula com ordem {a} + {b} = {ans}."},
		},
	},
	{
		id:    "ag.local_geometry.multiplicity",
		label: "Multiplicidade de interseção",
		families: [3]agFamily{
			{kind: "ag_local_geometry_multiplicity_branch_intersection_order", formula: "vanishing_order", operands: []agOperand{{name: "a", lo: 1, hi: 9}, {name: "b", lo: 1, hi: 9}}, question: "Dois ramos de curva plana em um ponto encontram uma curva fixa com multiplicidades de interseção locais {a} e {b}. Qual é a multiplicidade de interseção da união deles com a curva fixa? (digite um número)", explanation: "As multiplicidades de interseção se somam ao longo de um produto, então o total é {a} + {b} = {ans}."},
			{kind: "ag_local_geometry_multiplicity_bezout_local_total", formula: "bezout", operands: []agOperand{{name: "a", lo: 2, hi: 8}, {name: "b", lo: 2, hi: 8}}, question: "Duas curvas planas de graus {a} e {b} sem componente comum se encontram em finitos pontos. Qual é a soma de todas as multiplicidades de interseção locais? (digite um número)", explanation: "O teorema de Bézout dá a soma das multiplicidades de interseção locais como o produto dos graus {a} vezes {b} = {ans}."},
			{kind: "ag_local_geometry_multiplicity_ordinary_multiple_point_local_order", formula: "branches", operands: []agOperand{{name: "a", lo: 2, hi: 12}}, question: "Um ponto {a}-múltiplo ordinário de uma curva plana é uma singularidade com direções tangentes distintas. Quantos ramos analíticos passam pelo ponto? (digite um número)", explanation: "Cada direção tangente distinta dá um ramo analítico liso, então um ponto {a}-múltiplo ordinário tem {a} = {ans} ramos."},
		},
	},
	{
		id:    "ag.local_geometry.normalization",
		label: "Normalização de curvas e variedades",
		families: [3]agFamily{
			{kind: "ag_local_geometry_normalization_branches_over_singularity", formula: "branches", operands: []agOperand{{name: "a", lo: 2, hi: 12}}, question: "Uma singularidade {a}-múltipla ordinária de uma curva plana é resolvida por normalização. Quantos ramos analíticos distintos estão sobre o ponto singular? (digite um número)", explanation: "Um ponto {a}-múltiplo ordinário tem um ramo para cada uma de suas {a} direções tangentes, dando {a} = {ans} ramos na normalização."},
			{kind: "ag_local_geometry_normalization_arithmetic_genus_plane", formula: "plane_genus", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma curva plana de grau {a} tem gênero aritmético fixado por seu grau. Qual é esse gênero aritmético? (digite um número)", explanation: "A fórmula do gênero para uma curva plana de grau {a} é ({a} - 1)({a} - 2)/2 = {ans}."},
			{kind: "ag_local_geometry_normalization_resolved_pair_intersections", formula: "arrangement_sing", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma curva plana tem {a} ramos lisos distintos que se encontram dois a dois em um ponto comum em posição geral. Quantas interseções dois a dois ocorrem antes que a normalização os separe? (digite um número)", explanation: "Escolher dois ramos entre {a} dá {a}({a} - 1)/2 = {ans} interseções dois a dois."},
		},
	},
	{
		id:    "ag.local_geometry.singular_locus",
		label: "Lugar singular e ideal Jacobiano",
		families: [3]agFamily{
			{kind: "ag_local_geometry_singular_locus_line_arrangement_singular_points", formula: "arrangement_sing", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "O ideal Jacobiano de uma união de {a} retas em posição geral define pontos de interseção dois a dois como o lugar singular. Quantos pontos singulares existem? (digite um número)", explanation: "Cada par de retas contribui com uma interseção e não ocorrem interseções triplas, dando {a}({a} - 1)/2 = {ans} pontos singulares."},
			{kind: "ag_local_geometry_singular_locus_tangent_dim_at_singularity", formula: "tangent_dim", operands: []agOperand{{name: "a", lo: 3, hi: 11}, {name: "b", lo: 1, hi: 3}}, question: "Em um ponto singular de uma variedade no espaço afim de dimensão {a}, a Jacobiana tem posto {b}. Qual é a dimensão do espaço tangente de Zariski nesse ponto? (digite um número)", explanation: "O espaço tangente é o espaço nulo de uma Jacobiana de posto {b} em {a} variáveis, então sua dimensão é {a} - {b} = {ans}."},
			{kind: "ag_local_geometry_singular_locus_singular_locus_codimension", formula: "variety_dim", operands: []agOperand{{name: "a", lo: 4, hi: 12}, {name: "b", lo: 1, hi: 3}}, question: "O lugar singular de uma variedade reduzida no espaço afim de dimensão {a} é definido por {b} equações adicionais independentes. Qual é sua dimensão? (digite um número)", explanation: "O lugar singular tem codimensão {b} dentro do espaço ambiente {a}, restando dimensão {a} - {b} = {ans}."},
		},
	},
	{
		id:    "ag.curves.curve",
		label: "Curvas algébricas",
		families: [3]agFamily{
			{kind: "ag_curves_curve_smooth_plane_curve_genus", formula: "plane_genus", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma curva plana projetiva lisa tem grau {a}. Qual é seu gênero? (digite um número)", explanation: "O gênero de uma curva plana lisa de grau {a} é ({a} - 1)({a} - 2)/2 = {ans}."},
			{kind: "ag_curves_curve_projective_space_points_fq", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Uma curva projetiva está imersa no espaço projetivo de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos o espaço projetivo ambiente contém? (insira um número)", explanation: "O espaço projetivo de dimensão {b} sobre {a} elementos tem ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
			{kind: "ag_curves_curve_curve_intersection_degree", formula: "bezout", operands: []agOperand{{name: "a", lo: 2, hi: 8}, {name: "b", lo: 2, hi: 8}}, question: "Duas curvas projetivas planas de graus {a} e {b} não têm componente comum. Qual é o seu número total de interseção contado com multiplicidade? (insira um número)", explanation: "O teorema de Bézout diz que o número de interseção é o produto dos graus, {a} vezes {b} = {ans}."},
		},
	},
	{
		id:    "ag.curves.valuations",
		label: "Valorações e anéis locais em curvas",
		families: [3]agFamily{
			{kind: "ag_curves_valuations_valuation_of_product", formula: "vanishing_order", operands: []agOperand{{name: "a", lo: 1, hi: 10}, {name: "b", lo: 1, hi: 10}}, question: "Em uma curva lisa, duas funções racionais têm ordens de anulamento {a} e {b} em um ponto. Qual é a ordem do produto delas nesse ponto? (insira um número)", explanation: "A valoração discreta em um ponto de uma curva lisa é aditiva, então o produto tem ordem {a} + {b} = {ans}."},
			{kind: "ag_curves_valuations_zero_order_total_two_points", formula: "vanishing_order", operands: []agOperand{{name: "a", lo: 1, hi: 10}, {name: "b", lo: 1, hi: 10}}, question: "Uma função regular em uma curva afim lisa tem um zero de ordem {a} em um ponto e um zero de ordem {b} em outro ponto. Qual é a ordem total do seu divisor de zeros? (insira um número)", explanation: "As ordens dos zeros se somam ao longo dos pontos de uma curva lisa, então o divisor de zeros tem ordem total {a} + {b} = {ans}."},
			{kind: "ag_curves_valuations_valuation_branches", formula: "branches", operands: []agOperand{{name: "a", lo: 2, hi: 12}}, question: "Uma singularidade de curva tem {a} ramos analíticos distintos passando por um ponto. Quantos lugares da normalização estão sobre esse ponto? (insira um número)", explanation: "Cada ramo analítico dá um lugar, então a normalização tem {a} = {ans} lugares sobre o ponto."},
		},
	},
	{
		id:    "ag.curves.weil_divisor",
		label: "Divisores de Weil",
		families: [3]agFamily{
			{kind: "ag_curves_weil_divisor_sections_weil_divisor_p1", formula: "effective_div", operands: []agOperand{{name: "a", lo: 1, hi: 30}}, question: "Na reta projetiva, o sistema linear completo de um divisor de Weil de grau {a} tem um espaço de seções globais gerado por monômios homogêneos. Qual é a sua dimensão? (insira um número)", explanation: "As seções globais do fibrado de retas de grau {a} na reta projetiva são polinômios homogêneos de grau {a} em duas variáveis, então a dimensão é {a} + 1 = {ans}."},
			{kind: "ag_curves_weil_divisor_divisor_degree_three_points", formula: "divisor_degree", operands: []agOperand{{name: "a", lo: 1, hi: 6}, {name: "b", lo: 1, hi: 6}, {name: "c", lo: 1, hi: 6}}, question: "Um divisor de Weil em uma curva é a soma formal de três pontos com coeficientes {a}, {b} e {c}. Qual é o seu grau? (insira um número)", explanation: "O grau de um divisor de Weil é a soma dos seus coeficientes, então {a} + {b} + {c} = {ans}."},
			{kind: "ag_curves_weil_divisor_divisor_order_product", formula: "vanishing_order", operands: []agOperand{{name: "a", lo: 1, hi: 9}, {name: "b", lo: 1, hi: 9}}, question: "Um divisor de Weil registra zeros de funções racionais de ordens {a} e {b} em um ponto liso. Qual é a ordem combinada desses zeros? (insira um número)", explanation: "As ordens dos zeros se somam na multiplicação de funções, dando {a} + {b} = {ans}."},
		},
	},
	{
		id:    "ag.curves.cartier_divisor",
		label: "Divisores de Cartier e fibrados de retas",
		families: [3]agFamily{
			{kind: "ag_curves_cartier_divisor_line_bundle_degree_sum", formula: "divisor_degree", operands: []agOperand{{name: "a", lo: 1, hi: 6}, {name: "b", lo: 1, hi: 6}, {name: "c", lo: 1, hi: 6}}, question: "Um divisor de Cartier em uma curva é a soma formal de três pontos com coeficientes {a}, {b} e {c}. Qual é o seu grau como torção de fibrado de retas? (insira um número)", explanation: "O grau de um divisor de Cartier é a soma dos seus coeficientes, então {a} + {b} + {c} = {ans}."},
			{kind: "ag_curves_cartier_divisor_cartier_sections_p1", formula: "effective_div", operands: []agOperand{{name: "a", lo: 1, hi: 30}}, question: "Um divisor de Cartier de grau {a} na reta projetiva define um fibrado de retas cujas seções globais são polinômios homogêneos. Qual é a dimensão do seu espaço de seções? (insira um número)", explanation: "Polinômios homogêneos de grau {a} em duas variáveis formam um espaço de dimensão {a} + 1 = {ans}."},
			{kind: "ag_curves_cartier_divisor_sections_direct_sum_line_bundles", formula: "h0_sum", operands: []agOperand{{name: "a", lo: 0, hi: 8}, {name: "b", lo: 0, hi: 8}}, question: "Um fibrado vetorial na reta projetiva é a soma direta de fibrados de retas de torções {a} e {b}. Qual é a dimensão do seu espaço de seções globais? (insira um número)", explanation: "Fibrados de retas de torções não negativas {a} e {b} na reta projetiva têm {a} + 1 e {b} + 1 seções, então o total é {a} + {b} + 2 = {ans}."},
		},
	},
	{
		id:    "ag.curves.linear_equivalence",
		label: "Equivalência linear e grupos de classes de divisores",
		families: [3]agFamily{
			{kind: "ag_curves_linear_equivalence_equivalent_divisor_degree", formula: "divisor_degree", operands: []agOperand{{name: "a", lo: 1, hi: 6}, {name: "b", lo: 1, hi: 6}, {name: "c", lo: 1, hi: 6}}, question: "Um divisor em uma curva é a soma de três pontos com coeficientes {a}, {b} e {c}. A equivalência linear preserva o seu grau. Qual é esse grau? (insira um número)", explanation: "Divisores principais têm grau zero, então divisores linearmente equivalentes compartilham o grau {a} + {b} + {c} = {ans}."},
			{kind: "ag_curves_linear_equivalence_linear_system_sections_p1", formula: "effective_div", operands: []agOperand{{name: "a", lo: 1, hi: 30}}, question: "O sistema linear completo de um divisor de grau {a} na reta projetiva é um espaço projetivo. Qual é a dimensão do espaço subjacente de seções globais? (insira um número)", explanation: "O fibrado de retas de grau {a} na reta projetiva tem espaço de seções de dimensão {a} + 1 = {ans}."},
			{kind: "ag_curves_linear_equivalence_canonical_divisor_degree_curve", formula: "canonical_degree", operands: []agOperand{{name: "a", lo: 2, hi: 16}}, question: "Uma curva projetiva lisa tem gênero {a}. Qual é o grau da sua classe de divisores canônicos? (insira um número)", explanation: "O divisor canônico em uma curva projetiva lisa de gênero {a} tem grau 2 vezes {a} - 2 = {ans}."},
		},
	},
	{
		id:    "ag.curves.genus",
		label: "Gênero de uma curva",
		families: [3]agFamily{
			{kind: "ag_curves_genus_plane_curve_genus_formula", formula: "plane_genus", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma curva plana projetiva lisa tem grau {a}. Qual é seu gênero? (digite um número)", explanation: "A fórmula do gênero de uma curva plana dá ({a} - 1)({a} - 2)/2 = {ans}."},
			{kind: "ag_curves_genus_canonical_degree_from_genus", formula: "canonical_degree", operands: []agOperand{{name: "a", lo: 2, hi: 16}}, question: "Uma curva projetiva lisa tem gênero {a}. Qual é o grau do seu divisor canônico? (insira um número)", explanation: "O grau do divisor canônico é 2g - 2, então 2 vezes {a} - 2 = {ans}."},
			{kind: "ag_curves_genus_riemann_roch_large_divisor", formula: "rr_l", operands: []agOperand{{name: "a", lo: 1, hi: 8}, {name: "b", lo: 0, hi: 6}}, question: "Em uma curva projetiva lisa de gênero {a}, um divisor tem grau 2 vezes {a} mais {b}. Qual é a dimensão do seu espaço de seções? (insira um número)", explanation: "Para grau pelo menos 2g - 1, Riemann-Roch dá l(D) = deg(D) + 1 - g, que é (2 vezes {a} + {b}) + 1 - {a} = {ans}."},
		},
	},
	{
		id:    "ag.curves.riemann_roch",
		label: "Teorema de Riemann-Roch",
		families: [3]agFamily{
			{kind: "ag_curves_riemann_roch_riemann_roch_large_degree", formula: "rr_l", operands: []agOperand{{name: "a", lo: 1, hi: 8}, {name: "b", lo: 0, hi: 6}}, question: "Uma curva projetiva lisa de gênero {a} possui um divisor de grau 2 vezes {a} mais {b}. Qual é a dimensão do seu espaço de seções? (insira um número)", explanation: "O grau é pelo menos 2g - 1, então Riemann-Roch dá l(D) = deg(D) + 1 - g = {a} + {b} + 1 = {ans}."},
			{kind: "ag_curves_riemann_roch_canonical_degree_riemann_roch", formula: "canonical_degree", operands: []agOperand{{name: "a", lo: 2, hi: 16}}, question: "Riemann-Roch usa o divisor canônico de uma curva projetiva lisa de gênero {a}. Qual é o grau desse divisor canônico? (insira um número)", explanation: "O grau do divisor canônico é 2g - 2 = 2 vezes {a} - 2 = {ans}."},
			{kind: "ag_curves_riemann_roch_riemann_roch_p1_dimension", formula: "effective_div", operands: []agOperand{{name: "a", lo: 1, hi: 30}}, question: "Na reta projetiva, uma classe de divisor de grau {a} tem um espaço de seções globais. Pelo teorema de Riemann-Roch, qual é a sua dimensão? (insira um número)", explanation: "Riemann-Roch em P1 para um divisor de grau {a} dá l(D) = {a} + 1 = {ans}."},
		},
	},
	{
		id:    "ag.curves.elliptic",
		label: "Curvas elípticas como variedades de grupo",
		families: [3]agFamily{
			{kind: "ag_curves_elliptic_torsion_points_closed_field", formula: "torsion", operands: []agOperand{{name: "a", lo: 2, hi: 15}}, question: "Considera-se uma curva elíptica sobre um corpo algebricamente fechado de característica zero e fixa-se um inteiro positivo {a}. Quantos pontos satisfazem a equação de {a}-torção? (insira um número)", explanation: "A multiplicação por {a} tem grau {a} ao quadrado e é separável em uma curva elíptica, então há {a} vezes {a} = {ans} pontos de torção."},
			{kind: "ag_curves_elliptic_line_bundle_sections_elliptic", formula: "linear_value", operands: []agOperand{{name: "a", lo: 1, hi: 30}}, question: "Em uma curva elíptica de gênero um, um fibrado de linhas de grau {a} tem um espaço de seções. Qual é a sua dimensão? (insira um número)", explanation: "Riemann-Roch em uma curva de gênero um com um divisor de grau {a} dá l(D) = {a} + 1 - 1 = {ans}."},
			{kind: "ag_curves_elliptic_cubic_intersection_degree", formula: "mul_three", operands: []agOperand{{name: "a", lo: 2, hi: 15}}, question: "Uma curva plana de grau {a} encontra uma cúbica elíptica sem componente comum. Quantos pontos de interseção são contados com multiplicidade? (insira um número)", explanation: "O teorema de Bézout multiplica os graus {a} e 3, dando 3 vezes {a} = {ans}."},
		},
	},
	{
		id:    "ag.curves.differentials",
		label: "Divisores canônicos e diferenciais",
		families: [3]agFamily{
			{kind: "ag_curves_differentials_holomorphic_differential_dimension", formula: "holomorphic", operands: []agOperand{{name: "a", lo: 1, hi: 16}}, question: "Uma curva projetiva lisa tem gênero {a}. Qual é a dimensão do espaço de diferenciais holomorfas? (insira um número)", explanation: "O espaço de diferenciais holomorfas em uma curva projetiva lisa tem dimensão igual ao gênero, dando {a} = {ans}."},
			{kind: "ag_curves_differentials_canonical_divisor_degree_curve", formula: "canonical_degree", operands: []agOperand{{name: "a", lo: 2, hi: 16}}, question: "Uma curva projetiva lisa tem gênero {a}. Qual é o grau do seu divisor canônico? (insira um número)", explanation: "O grau do divisor canônico é igual a 2g - 2, que é 2 vezes {a} - 2 = {ans}."},
			{kind: "ag_curves_differentials_sections_twisted_canonical", formula: "rr_l", operands: []agOperand{{name: "a", lo: 1, hi: 8}, {name: "b", lo: 0, hi: 6}}, question: "Uma curva projetiva lisa de gênero {a} tem um divisor de grau 2 vezes {a} mais {b}. Qual é a dimensão do seu espaço de seções? (insira um número)", explanation: "Riemann-Roch se aplica porque o grau é pelo menos 2g - 1, dando l(D) = deg(D) + 1 - g = {a} + {b} + 1 = {ans}."},
		},
	},
	{
		id:    "ag.curves.singular_curve",
		label: "Curvas singulares e gênero geométrico",
		families: [3]agFamily{
			{kind: "ag_curves_singular_curve_geometric_genus_delta", formula: "singular_genus", operands: []agOperand{{name: "a", lo: 4, hi: 12}, {name: "b", lo: 1, hi: 3}}, question: "Uma curva plana de grau {a} tem invariante delta total {b}. Qual é o seu gênero geométrico? (insira um número)", explanation: "O gênero aritmético é ({a} - 1)({a} - 2)/2 e subtrair delta = {b} dá o gênero geométrico {ans}."},
			{kind: "ag_curves_singular_curve_singular_curve_line_arrangement", formula: "arrangement_sing", operands: []agOperand{{name: "a", lo: 3, hi: 12}}, question: "Uma curva singular redutível é a união de {a} retas em posição geral sobre um corpo algebricamente fechado. Quantos pontos de interseção dois a dois ela tem? (insira um número)", explanation: "Cada par das {a} retas se encontra uma vez e não ocorrem pontos triplos, dando {a}({a} - 1)/2 = {ans} pontos singulares."},
			{kind: "ag_curves_singular_curve_normalization_places_singular", formula: "branches", operands: []agOperand{{name: "a", lo: 2, hi: 12}}, question: "Um ponto singular ordinário de multiplicidade {a} em uma curva plana é normalizado. Quantos ramos estão sobre esse ponto? (insira um número)", explanation: "Um ponto ordinário de multiplicidade {a} tem {a} direções tangentes distintas e, portanto, {a} = {ans} ramos na normalização."},
		},
	},
	{
		id:    "ag.sheaves_schemes.presheaf",
		label: "Pré-feixes em espaços topológicos",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_presheaf_discrete_presheaf_sections", formula: "discrete_sections", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um pré-feixe em um espaço discreto com {a} pontos associa um conjunto de {b} elementos a cada aberto. Quantas seções globais ele tem? (insira um número)", explanation: "Uma seção global escolhe um elemento independentemente em cada um dos {a} pontos, dando {b} elevado à potência {a} = {ans} seções."},
			{kind: "ag_sheaves_schemes_presheaf_constant_presheaf_stalk_size", formula: "constant_stalk", operands: []agOperand{{name: "a", lo: 2, hi: 20}}, question: "Um pré-feixe constante em um espaço conexo associa um conjunto de {a} elementos ao espaço. Após a feixificação, qual é o tamanho do seu talo? (insira um número)", explanation: "A feixificação de um pré-feixe constante em um espaço conexo tem talo do mesmo tamanho, então {a} = {ans}."},
			{kind: "ag_sheaves_schemes_presheaf_presheaf_assignment_families", formula: "discrete_sections", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um pré-feixe associa um dos {b} valores independentemente a cada um dos {a} abertos disjuntos. Quantas famílias de associações existem? (insira um número)", explanation: "Escolhas independentes em {a} abertos disjuntos dão {b} elevado à potência {a} = {ans} famílias."},
		},
	},
	{
		id:    "ag.sheaves_schemes.sheaf",
		label: "Feixes e colagem",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_sheaf_discrete_sheaf_global_sections", formula: "discrete_sections", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um feixe em um espaço discreto com {a} pontos tem talos de tamanho {b}. Quantas seções globais existem? (digite um número)", explanation: "As seções globais escolhem elementos dos talos independentemente em {a} pontos isolados, dando {b} elevado à potência {a} = {ans}."},
			{kind: "ag_sheaves_schemes_sheaf_gluing_compatible_sections", formula: "gluing", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Uma cobertura aberta tem {a} conjuntos abertos dois a dois disjuntos e cada conjunto aberto tem {b} seções admissíveis. Quantas famílias compatíveis colam para formar seções globais? (digite um número)", explanation: "Abertos disjuntos não impõem compatibilidade de sobreposição, então cada um dos {a} abertos escolhe uma das {b} seções independentemente, dando {b} elevado à potência {a} = {ans}."},
			{kind: "ag_sheaves_schemes_sheaf_fiber_product_rational_points", formula: "fiber_product", operands: []agOperand{{name: "a", lo: 2, hi: 10}, {name: "b", lo: 2, hi: 10}}, question: "Dois esquemas afins sobre um corpo têm {a} e {b} pontos racionais. Quantos pontos racionais tem o produto fibrado deles sobre o corpo? (digite um número)", explanation: "Um ponto racional do produto fibrado é um par de pontos racionais sobre o ponto base comum, então a contagem é {a} vezes {b} = {ans}."},
		},
	},
	{
		id:    "ag.sheaves_schemes.stalks",
		label: "Talos e germes",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_stalks_constant_stalk_size", formula: "constant_stalk", operands: []agOperand{{name: "a", lo: 2, hi: 20}}, question: "Um feixe em um espaço topológico conexo associa o mesmo conjunto de {a} elementos a todo conjunto aberto. Qual é o tamanho de um talo? (digite um número)", explanation: "Todo ponto tem o mesmo talo que o valor do feixe constante, então o talo tem {a} = {ans} elementos."},
			{kind: "ag_sheaves_schemes_stalks_germ_order_product", formula: "vanishing_order", operands: []agOperand{{name: "a", lo: 1, hi: 9}, {name: "b", lo: 1, hi: 9}}, question: "Dois germes de funções regulares em um ponto liso têm ordens de anulamento {a} e {b}. Qual é a ordem de anulamento do germe do produto deles? (digite um número)", explanation: "As ordens se somam na multiplicação de germes em um anel de valoração discreta, dando {a} + {b} = {ans}."},
			{kind: "ag_sheaves_schemes_stalks_local_ring_stalk_dimension", formula: "local_ring_dim", operands: []agOperand{{name: "a", lo: 1, hi: 10}}, question: "O talo do feixe estrutural em um ponto fechado liso de uma variedade de dimensão {a} é um anel local regular. Qual é a sua dimensão de Krull? (digite um número)", explanation: "Um talo em um ponto liso é o anel local da variedade, então sua dimensão é {a} = {ans}."},
		},
	},
	{
		id:    "ag.sheaves_schemes.sheafification",
		label: "Sheafification",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_sheafification_gluing_count_after_sheafification", formula: "gluing", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um feixe em {a} abertos disjuntos tem {b} seções em cada aberto após a feixificação. Quantas famílias globais compatíveis existem? (digite um número)", explanation: "Abertos disjuntos não têm relações de compatibilidade, então as seções globais feixificadas são {b} elevado à potência {a} = {ans}."},
			{kind: "ag_sheaves_schemes_sheafification_constant_stalk_after_sheafification", formula: "constant_stalk", operands: []agOperand{{name: "a", lo: 2, hi: 20}}, question: "Um pré-feixe constante em um espaço conexo tem conjunto de valores de tamanho {a}. Qual é o tamanho do talo após a feixificação? (digite um número)", explanation: "A feixificação preserva o tamanho do talo em um espaço conexo, dando {a} = {ans}."},
			{kind: "ag_sheaves_schemes_sheafification_discrete_space_sections_after_sheafification", formula: "discrete_sections", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um feixe em um espaço discreto com {a} pontos tem tamanhos de talo {b} após a feixificação. Quantas seções globais ele tem? (digite um número)", explanation: "Cada ponto contribui com um elemento de talo independente, então as seções globais são {b} elevado à potência {a} = {ans}."},
		},
	},
	{
		id:    "ag.sheaves_schemes.ringed_space",
		label: "Espaços anelados",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_ringed_space_structure_sheaf_sections_disjoint", formula: "ringed_sections", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um espaço anelado tem feixe estrutural que associa {b} seções a cada um de {a} abertos afins disjuntos. Quantas seções são associadas à união deles? (digite um número)", explanation: "O axioma de feixe cola seções independentemente sobre abertos disjuntos, dando {b} elevado à potência {a} = {ans} seções."},
			{kind: "ag_sheaves_schemes_ringed_space_ringed_space_global_sections", formula: "discrete_sections", operands: []agOperand{{name: "a", lo: 2, hi: 6}, {name: "b", lo: 2, hi: 7}}, question: "Um espaço anelado em um espaço discreto com {a} pontos tem feixe estrutural com tamanhos de talo {b}. Quantas seções globais ele tem? (digite um número)", explanation: "As seções globais escolhem um dos {b} elementos em cada um dos {a} pontos independentemente, dando {b} elevado à potência {a} = {ans}."},
			{kind: "ag_sheaves_schemes_ringed_space_quotient_coordinate_dimension", formula: "quotient_basis", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 7}}, question: "O feixe estrutural de um esquema afim de dimensão zero tem quociente de coordenadas com geradores x elevado a {a} e y elevado a {b}. Qual é a dimensão do espaço vetorial de suas seções globais? (digite um número)", explanation: "Monomiais padrão têm expoentes menores que {a} e menores que {b}, então a dimensão é {a} vezes {b} = {ans}."},
		},
	},
	{
		id:    "ag.sheaves_schemes.spec",
		label: "Espectro de um anel",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_spec_product_of_fields_points", formula: "spec_points", operands: []agOperand{{name: "a", lo: 2, hi: 12}}, question: "O espectro de um produto finito de {a} corpos é um esquema finito. Quantos pontos ele tem? (digite um número)", explanation: "Os ideais primos de um produto de {a} corpos são núcleos de projeções de coordenadas, dando {a} = {ans} pontos."},
			{kind: "ag_sheaves_schemes_spec_affine_plane_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Os pontos fechados do espaço afim de dimensão {b} sobre o corpo com {a} elementos são os ideais maximais de um anel de polinômios. Quantos pontos fechados existem? (digite um número)", explanation: "Cada uma das {b} coordenadas escolhe um dos {a} elementos do corpo independentemente, dando {a} elevado à potência {b} = {ans} pontos."},
			{kind: "ag_sheaves_schemes_spec_spec_line_closed_subsets", formula: "closed_line", operands: []agOperand{{name: "a", lo: 2, hi: 8}}, question: "A reta afim sobre o corpo finito com {a} elementos tem uma topologia de Zariski discreta. Quantos subconjuntos fechados seu espectro tem? (digite um número)", explanation: "O espectro tem {a} pontos fechados e todo subconjunto é fechado, então há 2 elevado à potência {a} = {ans} subconjuntos fechados."},
		},
	},
	{
		id:    "ag.sheaves_schemes.scheme",
		label: "Esquemas e esquemas afins",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_scheme_affine_scheme_rational_points_fq", formula: "scheme_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Um esquema afim é o espectro de um anel de polinômios em {b} variáveis sobre o corpo com {a} elementos. Quantos pontos racionais ele possui? (digite um número)", explanation: "Um ponto racional associa um elemento do corpo a cada uma das {b} coordenadas, resultando em {a} elevado a {b} = {ans} pontos."},
			{kind: "ag_sheaves_schemes_scheme_projective_scheme_points_fq", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Um esquema projetivo é um subesquema fechado do espaço projetivo de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos o espaço projetivo ambiente possui? (digite um número)", explanation: "O espaço projetivo {b} sobre {a} elementos contém ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
			{kind: "ag_sheaves_schemes_scheme_scheme_chart_points_fq", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "Examina-se uma carta afim de dimensão {b} dentro de um esquema sobre o corpo com {a} elementos. Quantos pontos racionais essa carta contém? (digite um número)", explanation: "A carta é o espaço afim de dimensão {b} sobre {a} elementos, então ela tem {a} elevado à potência {b} = {ans} pontos."},
		},
	},
	{
		id:    "ag.sheaves_schemes.fiber_product",
		label: "Produtos fibrados de esquemas",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_fiber_product_fiber_product_over_field", formula: "fiber_product", operands: []agOperand{{name: "a", lo: 2, hi: 10}, {name: "b", lo: 2, hi: 10}}, question: "Dois esquemas afins sobre um corpo têm {a} e {b} pontos racionais. Quantos pontos racionais tem o produto fibrado deles sobre o corpo? (digite um número)", explanation: "Os pontos racionais do produto fibrado são pares de pontos racionais com a mesma imagem na base, então a contagem é {a} vezes {b} = {ans}."},
			{kind: "ag_sheaves_schemes_fiber_product_fiber_product_affine_plane", formula: "affine_points", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 1, hi: 4}}, question: "O produto fibrado de duas cartas afins cujas dimensões somam {b} sobre o corpo com {a} elementos é o espaço afim de dimensão {b}. Quantos pontos racionais ele possui? (digite um número)", explanation: "Cada uma das {b} coordenadas escolhe um dos {a} elementos do corpo, resultando em {a} elevado a {b} = {ans} pontos."},
			{kind: "ag_sheaves_schemes_fiber_product_fiber_product_projective_target", formula: "projective_points", operands: []agOperand{{name: "a", lo: 2, hi: 5}, {name: "b", lo: 1, hi: 4}}, question: "Um produto fibrado de esquemas mapeia para o espaço projetivo de dimensão {b} sobre o corpo com {a} elementos. Quantos pontos projetivos na base estão disponíveis? (digite um número)", explanation: "O espaço projetivo de dimensão {b} sobre {a} elementos tem ({a} elevado a {b} + 1 - 1) dividido por ({a} - 1) = {ans} pontos."},
		},
	},
	{
		id:    "ag.sheaves_schemes.coherent_sheaves",
		label: "Feixes coerentes",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_coherent_sheaves_direct_sum_global_sections", formula: "h0_sum", operands: []agOperand{{name: "a", lo: 0, hi: 8}, {name: "b", lo: 0, hi: 8}}, question: "Um feixe coerente sobre a reta projetiva é a soma direta de fibrados de linhas de torções {a} e {b}. Qual é a dimensão de suas seções globais? (digite um número)", explanation: "Os fibrados de linhas de torções {a} e {b} sobre a reta projetiva contribuem com {a} + 1 e {b} + 1 seções globais, resultando em {a} + {b} + 2 = {ans}."},
			{kind: "ag_sheaves_schemes_coherent_sheaves_twisted_line_bundle_h0_p1", formula: "cohomology_h0", operands: []agOperand{{name: "a", lo: 0, hi: 24}}, question: "Um fibrado de linhas coerente de grau {a} sobre a reta projetiva tem um espaço de seções globais. Qual é a sua dimensão? (digite um número)", explanation: "As seções globais do fibrado de linhas de grau {a} sobre a reta projetiva são polinômios homogêneos de grau {a} em duas variáveis, resultando em {a} + 1 = {ans}."},
			{kind: "ag_sheaves_schemes_coherent_sheaves_coherent_quotient_basis_dim", formula: "quotient_basis", operands: []agOperand{{name: "a", lo: 2, hi: 7}, {name: "b", lo: 2, hi: 7}}, question: "Um feixe coerente de dimensão zero sobre um esquema afim tem módulo de coordenadas com limites prescritos de base monomial {a} e {b}. Qual é a dimensão do seu espaço vetorial? (digite um número)", explanation: "A base tem intervalos de expoentes de comprimentos {a} e {b}, então a dimensão é {a} vezes {b} = {ans}."},
		},
	},
	{
		id:    "ag.sheaves_schemes.sheaf_cohomology",
		label: "Cohomologia de feixes",
		families: [3]agFamily{
			{kind: "ag_sheaves_schemes_sheaf_cohomology_h0_line_bundle_p1", formula: "cohomology_h0", operands: []agOperand{{name: "a", lo: 0, hi: 24}}, question: "Para o fibrado de linhas de grau {a} sobre a reta projetiva, qual é a dimensão do seu grupo de cohomologia de feixes de ordem zero? (digite um número)", explanation: "O fibrado de linhas de grau {a} sobre P1 tem {a} + 1 seções globais, então h0 tem dimensão {a} + 1 = {ans}."},
			{kind: "ag_sheaves_schemes_sheaf_cohomology_h1_negative_twist_p1", formula: "cohomology_h1", operands: []agOperand{{name: "a", lo: 2, hi: 20}}, question: "Para o fibrado de linhas de grau menos {a} sobre a reta projetiva, qual é a dimensão do seu primeiro grupo de cohomologia de feixes? (digite um número)", explanation: "Uma torção negativa menos {a} sobre P1 tem h1 de dimensão {a} - 1 = {ans} pela dualidade de Serre e por Riemann-Roch."},
			{kind: "ag_sheaves_schemes_sheaf_cohomology_h0_direct_sum_p1", formula: "h0_sum", operands: []agOperand{{name: "a", lo: 0, hi: 8}, {name: "b", lo: 0, hi: 8}}, question: "Um feixe sobre a reta projetiva é a soma direta de fibrados de linhas de torções {a} e {b}. Qual é a dimensão do seu grupo de cohomologia de ordem zero? (digite um número)", explanation: "As duas torções têm {a} + 1 e {b} + 1 seções globais, então h0 tem dimensão {a} + {b} + 2 = {ans}."},
		},
	},
}

func Register(reg *generator.Registry) {
	for i := range agConcepts {
		g := &agConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *agConcept) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	return g.families[kp-1].generate(g.id, kp)
}

func (f *agFamily) generate(conceptID string, kp int) generator.Problem {
	facts := map[string]string{
		"concept": conceptID,
		"kp":      strconv.Itoa(kp),
		"kind":    f.kind,
	}
	vals := make([]int, len(f.operands))
	for i, op := range f.operands {
		v := op.lo + rand.Intn(op.hi-op.lo+1)
		vals[i] = v
		facts[op.name] = strconv.Itoa(v)
	}
	ans := evalFormula(f.formula, vals)
	facts["answer"] = strconv.Itoa(ans)
	question := interpolate(f.question, f.operands, vals, ans)
	explanation := interpolate(f.explanation, f.operands, vals, ans)
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(ans),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func interpolate(tmpl string, ops []agOperand, vals []int, ans int) string {
	out := tmpl
	for i, op := range ops {
		out = replaceAll(out, "{"+op.name+"}", strconv.Itoa(vals[i]))
	}
	out = replaceAll(out, "{ans}", strconv.Itoa(ans))
	return out
}

func replaceAll(s, old, new string) string {
	for {
		idx := indexOf(s, old)
		if idx < 0 {
			return s
		}
		s = s[:idx] + new + s[idx+len(old):]
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func evalFormula(name string, v []int) int {
	get := func(i int) int {
		if i < len(v) {
			return v[i]
		}
		return 0
	}
	a, b, c := get(0), get(1), get(2)
	switch name {
	case "add":
		return a + b
	case "sub":
		return a - b
	case "mul":
		return a * b
	case "mul_three":
		return 3 * a
	case "linear_value":
		return a
	case "add_one":
		return a + 1
	case "choose_leq":
		return choose(a+b, b)
	case "choose_exact":
		return choose(a+b-1, b)
	case "homogeneous_monomials":
		return choose(a+b-1, b)
	case "quadratic_monomials":
		return a * (a + 1) / 2
	case "projective_points":
		return (ipow(a, b+1) - 1) / (a - 1)
	case "affine_points":
		return ipow(a, b)
	case "scheme_points":
		return ipow(a, b)
	case "linear_affine":
		return ipow(a, b-1)
	case "two_linear":
		return ipow(a, b-2)
	case "line_avoid":
		return a - b
	case "proj_line_open":
		return a + 1 - b
	case "components":
		return a
	case "comp_degree":
		return a * b
	case "poly_maps":
		return ipow(a, b+1)
	case "quotient_basis":
		return a * b
	case "interpolation":
		return a + 1 - b
	case "cross_points":
		return 2*a - 1
	case "closed_line":
		return ipow(2, a)
	case "bezout":
		return a * b
	case "bezout_minus_c":
		return a*b - c
	case "segre":
		return (a+1)*(b+1) - 1
	case "veronese":
		return choose(a+b, b) - 1
	case "variety_dim":
		return a - b
	case "tangent_dim":
		return a - b
	case "arrangement_sing":
		return a * (a - 1) / 2
	case "local_ring_dim":
		return a
	case "vanishing_order":
		return a + b
	case "branches":
		return a
	case "plane_genus":
		return (a - 1) * (a - 2) / 2
	case "effective_div":
		return a + 1
	case "divisor_degree":
		return a + b + c
	case "rr_l":
		return a + b + 1
	case "torsion":
		return a * a
	case "canonical_degree":
		return 2*a - 2
	case "singular_genus":
		return (a-1)*(a-2)/2 - b
	case "discrete_sections":
		return ipow(b, a)
	case "constant_stalk":
		return a
	case "spec_points":
		return a
	case "fiber_product":
		return a * b
	case "h0_sum":
		return a + b + 2
	case "cohomology_h0":
		return a + 1
	case "cohomology_h1":
		return a - 1
	case "gluing":
		return ipow(b, a)
	case "ringed_sections":
		return ipow(b, a)
	case "blowup_exceptional":
		return (ipow(b, a) - 1) / (b - 1)
	case "holomorphic":
		return a
	}
	return 0
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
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
