// Package categorytheory generates concept-specific problems for all 50
// concepts (150 knowledge-point families) in the Category Theory domain.
// Every family computes a finite categorical count or cardinality from
// explicit objects, morphisms and universal properties. It records every
// operand and the answer in Facts for independent recomputation.

package categorytheory

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type categoryGen struct {
	id, label string
	kinds     [3]string
}

var categoryConcepts = []categoryGen{
	{id: "cat.basics.category", label: "Categorias e composição", kinds: [3]string{"cat_homsets_total", "cat_chain_composable_pairs", "cat_set_functions"}},
	{id: "cat.basics.morphisms", label: "Monomorfismos e epimorfismos", kinds: [3]string{"morph_mono_injections", "morph_epi_surjections", "morph_mono_epi_bijections"}},
	{id: "cat.basics.isomorphisms", label: "Isomorfismos e morfismos divididos", kinds: [3]string{"iso_bijections_nm", "iso_split_retractions", "iso_groupoid_inverse_pairs"}},
	{id: "cat.basics.opposite", label: "Categorias opostas", kinds: [3]string{"opp_homsets_total", "opp_epi_count", "opp_composable_pairs"}},
	{id: "cat.basics.subcategory", label: "Subcategorias e subcategorias plenas", kinds: [3]string{"subcat_full_total", "subcat_full_exact_size", "subcat_full_morphisms"}},
	{id: "cat.basics.concrete", label: "Categorias concretas", kinds: [3]string{"concrete_set_morphisms", "concrete_mono_injections", "concrete_iso_bijections"}},
	{id: "cat.basics.slice", label: "Categorias de fatia e cofatia", kinds: [3]string{"slice_chain_morphisms", "coslice_chain_morphisms", "slice_general_objects"}},
	{id: "cat.basics.universal", label: "Propriedades universais", kinds: [3]string{"universal_product_card", "universal_coproduct_card", "universal_product_maps"}},
	{id: "cat.basics.thin", label: "Categorias finas e monoides", kinds: [3]string{"thin_product_morphisms", "thin_order_preserving_maps", "thin_monoid_functors"}},
	{id: "cat.basics.groupoid", label: "Groupoids", kinds: [3]string{"groupoid_disjoint_morphisms", "groupoid_disjoint_inverse_pairs", "groupoid_connected_morphisms"}},
	{id: "cat.functors.functor", label: "Funtores covariantes", kinds: [3]string{"functor_discrete_count", "functor_chain_monotone", "functor_group_homs"}},
	{id: "cat.functors.contravariant", label: "Funtores contravariantes", kinds: [3]string{"contra_chain_reversing", "contra_discrete_count", "contra_group_homs"}},
	{id: "cat.functors.faithful", label: "Funtores fiéis", kinds: [3]string{"faithful_discrete_functors", "faithful_chain_functors", "faithful_chain_to_discrete"}},
	{id: "cat.functors.full", label: "Funtores plenos", kinds: [3]string{"full_chain_surjections", "full_faithful_chain_functors", "full_discrete_functors"}},
	{id: "cat.functors.essentially_surjective", label: "Funtores essencialmente sobrejetores", kinds: [3]string{"esssurj_discrete_count", "esssurj_discrete_equivalence", "esssurj_groupoid_functors"}},
	{id: "cat.functors.natural_transformation", label: "Transformações naturais", kinds: [3]string{"nat_trans_discrete_chain", "nat_trans_constant_sets", "nat_trans_discrete_sets"}},
	{id: "cat.functors.natural_iso", label: "Isomorfismos naturais", kinds: [3]string{"nat_iso_discrete_sets", "nat_iso_discrete_chain", "nat_iso_representables"}},
	{id: "cat.functors.functor_category", label: "Categorias de funtores", kinds: [3]string{"funcat_discrete_objects", "funcat_discrete_chain_morphisms", "funcat_discrete_chain_isomorphisms"}},
	{id: "cat.functors.equivalence", label: "Equivalência de categorias", kinds: [3]string{"equivalence_discrete_count", "equivalence_quasi_inverse_pairs", "equivalence_groupoid_skeleton_morphisms"}},
	{id: "cat.functors.skeleton", label: "Esqueletos de categorias", kinds: [3]string{"skeleton_uniform_classes", "skeleton_groupoid_morphisms", "skeleton_thin_product_morphisms"}},
	{id: "cat.yoneda.hom_functor", label: "Funtores Hom", kinds: [3]string{"hom_functor_total_size", "hom_functor_contra_size", "hom_functor_chain_size"}},
	{id: "cat.yoneda.representable", label: "Funtores representáveis", kinds: [3]string{"representable_total_size", "representable_yoneda_transformations", "representable_natural_isos"}},
	{id: "cat.yoneda.universal_element", label: "Elementos universais", kinds: [3]string{"universal_element_tuples", "universal_element_isos_in_hom", "universal_element_groupoid"}},
	{id: "cat.yoneda.yoneda_lemma", label: "Lema de Yoneda", kinds: [3]string{"yoneda_nat_trans_value", "yoneda_contra_presheaf", "yoneda_hom_to_hom"}},
	{id: "cat.yoneda.yoneda_embedding", label: "Imersão de Yoneda", kinds: [3]string{"yoneda_embedding_elts", "yoneda_embedding_nat_trans_representables", "yoneda_embedding_representables_up_to_iso"}},
	{id: "cat.yoneda.presheaf", label: "Presheaves", kinds: [3]string{"presheaf_subset_assignments", "presheaf_chain_reversing", "presheaf_morphism_count"}},
	{id: "cat.yoneda.presheaf_category", label: "Categorias de pré-feixes", kinds: [3]string{"presheaf_cat_objects", "presheaf_cat_morphisms", "presheaf_cat_natural_isos"}},
	{id: "cat.yoneda.fully_faithful", label: "Imersão de Yoneda plenamente fiel", kinds: [3]string{"yoneda_ff_hom_count", "yoneda_ff_discrete_injections", "yoneda_ff_group_homs"}},
	{id: "cat.yoneda.cayley", label: "Imersão de Cayley via Yoneda", kinds: [3]string{"cayley_image_size", "cayley_nonidentity_count", "cayley_index_sym"}},
	{id: "cat.yoneda.dedekind", label: "Completamento de Dedekind-MacNeille via Yoneda", kinds: [3]string{"dedekind_product_elements", "dedekind_boolean_elements", "dedekind_boolean_proper_cuts"}},
	{id: "cat.limits.initial_terminal", label: "Objetos inicial e terminal", kinds: [3]string{"initial_morphisms_product_poset", "terminal_morphisms_product_poset", "initial_indiscrete_objects"}},
	{id: "cat.limits.product", label: "Produtos categóricos", kinds: [3]string{"product_set_card", "product_set_maps", "product_poset_bottom_pairs"}},
	{id: "cat.limits.coproduct", label: "Coprodutos categóricos", kinds: [3]string{"coproduct_set_card", "coproduct_set_maps", "coproduct_poset_top_pairs"}},
	{id: "cat.limits.equalizer", label: "Equalizers", kinds: [3]string{"equalizer_affine_mod", "equalizer_mono_count", "equalizer_scalar_zero_mod"}},
	{id: "cat.limits.coequalizer", label: "Coequalizers", kinds: [3]string{"coequalizer_coset_count", "coequalizer_epi_count", "coequalizer_path_components"}},
	{id: "cat.limits.pullback", label: "Pullbacks", kinds: [3]string{"pullback_fiber_product", "pullback_poset_pairs", "pullback_injection_fiber"}},
	{id: "cat.limits.pushout", label: "Pushouts", kinds: [3]string{"pushout_inclusions_union", "pushout_poset_pairs", "pushout_surj_inj"}},
	{id: "cat.limits.cone", label: "Cones e limites categóricos", kinds: [3]string{"cone_discrete_apex", "cone_cospan_apex", "limit_discrete_card"}},
	{id: "cat.limits.colimit", label: "Cocones e colimites", kinds: [3]string{"colimit_discrete_apex", "colimit_span_pushout", "colimit_discrete_card"}},
	{id: "cat.limits.preserves_limits", label: "Preservação de limites", kinds: [3]string{"preserves_product_image", "preserves_power_image", "preserves_pullback_image"}},
	{id: "cat.adjunctions_monads.adjunction", label: "Funtores adjuntos", kinds: [3]string{"adjunction_hom_count", "adjunction_exp_hom_count", "adjunction_discrete_count"}},
	{id: "cat.adjunctions_monads.unit_counit", label: "Unidade e counidade de uma adjunção", kinds: [3]string{"unit_target_card", "counit_source_card", "unit_counit_discrete_adjunction"}},
	{id: "cat.adjunctions_monads.hom_set", label: "Definição de adjunção por hom-sets", kinds: [3]string{"homsets_hom_count", "homsets_nat_trans_count", "homsets_distinct_total"}},
	{id: "cat.adjunctions_monads.free_forgetful", label: "Adjunções livre-esquecimento", kinds: [3]string{"freevec_cardinality", "freevec_linear_maps", "freevec_nonzero_card"}},
	{id: "cat.adjunctions_monads.rapl_lacc", label: "Adjuntos à direita preservam limites", kinds: [3]string{"rapl_product_image", "lacc_coproduct_image", "rapl_pullback_image"}},
	{id: "cat.adjunctions_monads.kan_extension", label: "Extensões de Kan", kinds: [3]string{"kan_lan_colimit_card", "kan_ran_limit_card", "kan_nat_trans_count"}},
	{id: "cat.adjunctions_monads.monad", label: "Monads", kinds: [3]string{"monad_reader_card", "monad_reader_square_card", "monad_writer_square_card"}},
	{id: "cat.adjunctions_monads.kleisli", label: "Categoria de Kleisli de uma mônada", kinds: [3]string{"kleisli_powerset_homs", "kleisli_powerset_composable", "kleisli_reader_homs"}},
	{id: "cat.adjunctions_monads.eilenberg_moore", label: "Categoria de Eilenberg-Moore", kinds: [3]string{"em_free_powerset_card", "em_free_reader_card", "em_algebra_hom_count"}},
	{id: "cat.adjunctions_monads.abelian", label: "Funtores aditivos e categorias abelianas", kinds: [3]string{"abelian_biproduct_card", "abelian_kernel_card", "abelian_pullback_card"}},
}

func Register(reg *generator.Registry) {
	for i := range categoryConcepts {
		g := &categoryConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *categoryGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := generateKind(g.kinds[kp-1], kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["answer"] = p.Answer
	return p
}

func generateKind(kind string, kp int) generator.Problem {
	switch kind {
	case "cat_homsets_total":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := n*k + n*(n-1)*m
		question := fmt.Sprintf("Suponha que uma categoria finita tenha %d objetos. Cada objeto tem %d endomorfismos, incluindo sua identidade, e cada par ordenado de objetos distintos tem exatamente %d morfismos entre eles. Quantos morfismos a categoria tem no total?", n, k, m)
		ex := fmt.Sprintf("Os hom-sets particionam os morfismos. Os %d objetos contribuem com %d vezes %d = %d endomorfismos, e os %d vezes %d pares ordenados de objetos distintos contribuem com %d vezes %d vezes %d = %d morfismos. Somando, obtém-se %d.", n, n, k, n*k, n, n-1, n, n-1, m, n*(n-1)*m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "cat_chain_composable_pairs":
		n, k := limit(4, 9), limit(1, 4)
		ans := n * (n - 1) * (n - 2) * k * k
		question := fmt.Sprintf("Uma categoria finita tem %d objetos e exatamente %d morfismos em cada hom-set entre objetos distintos. Quantos pares composáveis de morfismos não identidade têm três objetos distintos em ordem?", n, k)
		ex := fmt.Sprintf("Escolha o objeto do meio e os extremos ordenados de %d vezes %d vezes %d maneiras. Cada um dos dois morfismos tem %d escolhas, então a contagem é %d vezes %d vezes %d vezes %d vezes %d = %d.", n, n-1, n-2, k, n, n-1, n-2, k, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "cat_set_functions":
		n, m := limit(2, 9), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, um conjunto de %d elementos é o domínio e um conjunto de %d elementos é o contradomínio. Quantos morfismos existem do conjunto de %d elementos para o conjunto de %d elementos?", n, m, n, m)
		ex := fmt.Sprintf("Um morfismo na categoria dos conjuntos é uma função. Cada um dos %d elementos do domínio escolhe um dos %d elementos do contradomínio de forma independente, resultando em %d elevado a %d = %d funções.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "morph_mono_injections":
		a := limit(2, 5)
		b := a + limit(1, 5)
		ans := falling(b, a)
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, quantos monomorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", a, b)
		ex := fmt.Sprintf("Um monomorfismo na categoria dos conjuntos é uma injeção. Atribua imagens distintas aos %d elementos do domínio, em ordem, a partir dos %d elementos do contradomínio, o que dá %d injeções.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "morph_epi_surjections":
		k := limit(2, 5)
		n := k + limit(0, 4)
		ans := countSurjections(n, k)
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, quantos epimorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", n, k)
		ex := fmt.Sprintf("Um epimorfismo na categoria dos conjuntos é uma sobrejeção. Contando todas as funções do conjunto de %d elementos para o conjunto de %d elementos e aplicando inclusão-exclusão sobre os %d elementos do alvo, obtém-se %d sobrejeções.", n, k, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "morph_mono_epi_bijections":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, quantos morfismos de um conjunto de %d elementos para um conjunto de %d elementos são simultaneamente monomorfismos e epimorfismos?", n, m)
		ex := fmt.Sprintf("Um morfismo em conjuntos é mono e epi exatamente quando é uma bijeção. Uma bijeção existe apenas entre conjuntos de mesma cardinalidade. Os conjuntos têm tamanhos %d e %d, então a contagem é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "iso_bijections_nm":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, quantos isomorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", n, m)
		ex := fmt.Sprintf("Um isomorfismo de conjuntos é uma bijeção, e uma bijeção força cardinalidades iguais. Os conjuntos têm tamanhos %d e %d, e o número de bijeções quando os tamanhos coincidem é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "iso_split_retractions":
		a := limit(1, 5)
		b := a + limit(0, 5)
		ans := falling(b, a) * ipow(a, b-a)
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, quantos pares consistem em um monomorfismo i de um conjunto X de %d elementos para um conjunto Y de %d elementos e uma retração r de Y para X satisfazendo r composto com i igual à identidade em X?", a, b)
		ex := fmt.Sprintf("Escolha a injeção i de %d maneiras. Todo elemento de X tem sua imagem fixada por r, e cada um dos %d elementos restantes de Y pode mapear para qualquer um dos %d elementos de X, resultando em %d retrações. O produto é %d vezes %d = %d.", falling(b, a), b-a, a, ipow(a, b-a), falling(b, a), ipow(a, b-a), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "iso_groupoid_inverse_pairs":
		n, k := limit(1, 6), limit(1, 8)
		fixed := 1
		if k%2 == 0 {
			fixed = 2
		}
		per := (k + fixed) / 2
		ans := n * per
		question := fmt.Sprintf("Um grupoide finito é a união disjunta de %d cópias do grupoide de um objeto cujos %d morfismos formam um grupo cíclico de ordem %d. Quantos pares inversos não ordenados de morfismos existem no total, contando um morfismo auto-inverso como um par consigo mesmo?", n, k, k)
		ex := fmt.Sprintf("Em um grupo cíclico de ordem %d, a equação g ao quadrado igual à identidade tem %d soluções. A inversão tem uma órbita fixa para cada solução e emparelha os outros %d morfismos em %d órbitas, então cada cópia tem (%d + %d) / 2 = %d pares inversos. Em %d cópias, o total é %d.", k, fixed, k-fixed, (k-fixed)/2, k, fixed, per, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "opp_homsets_total":
		n, k, m := limit(2, 8), limit(1, 4), limit(1, 3)
		ans := n*k + n*(n-1)*m
		question := fmt.Sprintf("A categoria oposta tem os mesmos morfismos com as setas invertidas. Se uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos entre cada par ordenado de objetos distintos, quantos morfismos sua categoria oposta tem no total?", n, k, m)
		ex := fmt.Sprintf("Inverter as setas preserva o número de endomorfismos e o número de morfismos entre cada par não ordenado de objetos distintos, pois ambas as direções são contadas. O total é %d vezes %d mais %d vezes %d vezes %d = %d.", n, k, n, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "opp_epi_count":
		n := limit(2, 8)
		m := limit(1, n)
		ans := falling(n, m)
		question := fmt.Sprintf("No oposto da categoria dos conjuntos finitos, um objeto A tem %d elementos e um objeto B tem %d elementos. Quantos epimorfismos vão de A para B?", n, m)
		ex := fmt.Sprintf("Um morfismo de A para B na categoria oposta é uma função do conjunto B de %d elementos para o conjunto A de %d elementos. Ele é epi na categoria oposta exatamente quando essa função é injetiva, então a contagem é %d.", m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "opp_composable_pairs":
		n, k := limit(4, 9), limit(1, 4)
		ans := n * (n - 1) * (n - 2) * k * k
		question := fmt.Sprintf("No oposto de uma categoria finita com %d objetos e %d morfismos em cada hom-set entre objetos distintos, quantos pares composáveis de morfismos não identidade têm três objetos distintos em ordem?", n, k)
		ex := fmt.Sprintf("Inverter as setas é uma bijeção sobre triplas ordenadas de objetos distintos e inverte a ordem de cada par composável. Há %d vezes %d vezes %d triplas e %d escolhas para cada um dos dois morfismos, resultando em %d.", n, n-1, n-2, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "subcat_full_total":
		n := limit(2, 15)
		ans := ipow(2, n)
		question := fmt.Sprintf("Uma categoria discreta tem %d objetos. Quantas subcategorias plenas ela tem?", n)
		ex := fmt.Sprintf("Uma subcategoria plena é determinada pela escolha de qualquer subconjunto dos %d objetos, mantendo todos os morfismos entre eles. Há 2 elevado a %d = %d subcategorias plenas.", n, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "subcat_full_exact_size":
		n := limit(3, 12)
		r := limit(1, n-1)
		ans := choose(n, r)
		question := fmt.Sprintf("Uma categoria discreta tem %d objetos. Quantas subcategorias plenas têm exatamente %d objetos?", n, r)
		ex := fmt.Sprintf("Uma subcategoria plena com exatamente %d objetos é obtida escolhendo %d dos %d objetos. O coeficiente binomial é %d.", r, r, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "r": r})
	case "subcat_full_morphisms":
		n := limit(3, 9)
		r := limit(1, n-1)
		k, m := limit(1, 4), limit(1, 3)
		ans := r*k + r*(r-1)*m
		question := fmt.Sprintf("Uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos entre cada par ordenado de objetos distintos. Escolhe-se uma subcategoria plena sobre %d objetos. Quantos morfismos pertencem a essa subcategoria plena?", n, k, m, r)
		ex := fmt.Sprintf("A subcategoria plena mantém todos os morfismos entre seus %d objetos escolhidos. Seus %d endomorfismos contribuem com %d vezes %d e seus %d vezes %d pares ordenados de objetos distintos contribuem com %d vezes %d vezes %d. O total é %d.", r, r, r, k, r, r-1, r, r-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "r": r, "k": k, "m": m})
	case "concrete_set_morphisms":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Na categoria concreta dos conjuntos finitos, o funtor esquecimento envia cada morfismo à sua função subjacente. Quantos morfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", n, m)
		ex := fmt.Sprintf("Cada um dos %d elementos do domínio escolhe um dos %d elementos do contradomínio, então as funções subjacentes totalizam %d elevado a %d = %d.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "concrete_mono_injections":
		a := limit(2, 5)
		b := a + limit(1, 5)
		ans := falling(b, a)
		question := fmt.Sprintf("Na categoria concreta dos conjuntos finitos, um morfismo é um monomorfismo exatamente quando sua função subjacente é injetora. Quantos monomorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", a, b)
		ex := fmt.Sprintf("Sob o funtor esquecimento, os monomorfismos correspondem a injeções. Escolher imagens distintas para os %d elementos dentre os %d elementos disponíveis dá %d injeções.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "concrete_iso_bijections":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Na categoria concreta dos conjuntos finitos, um isomorfismo é um morfismo cuja função subjacente é uma bijeção. Quantos isomorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", n, m)
		ex := fmt.Sprintf("A função subjacente deve ser uma bijeção. Entre conjuntos de tamanhos %d e %d, o número de bijeções é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "slice_chain_morphisms":
		n := limit(3, 12)
		j := limit(2, n)
		ans := j * (j + 1) / 2
		question := fmt.Sprintf("Seja C a categoria fina de uma cadeia com %d objetos numerados de 1 a %d. A categoria de fatia C/c é tomada sobre o %d-ésimo objeto c. Quantos morfismos C/c tem no total?", n, n, j)
		ex := fmt.Sprintf("Os objetos da fatia C/c são os morfismos x para c, um para cada um dos %d objetos x em c ou abaixo de c. Assim, C/c é uma cadeia com %d objetos e tem %d vezes %d mais 1 dividido por 2 = %d morfismos.", j, j, j, j, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "j": j})
	case "coslice_chain_morphisms":
		n := limit(3, 12)
		i := limit(1, n-1)
		m := n - i + 1
		ans := m * (m + 1) / 2
		question := fmt.Sprintf("Seja C a categoria fina de uma cadeia com %d objetos numerados de 1 a %d. A categoria de cofatia c/C é tomada sob o %d-ésimo objeto c. Quantos morfismos c/C tem no total?", n, n, i)
		ex := fmt.Sprintf("Os objetos da cofatia c/C são os morfismos c para x, um para cada um dos %d objetos em c ou acima de c. Assim, c/C é uma cadeia com %d objetos e tem %d morfismos.", n-i+1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "i": i})
	case "slice_general_objects":
		n := limit(2, 9)
		k, m := limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("Uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos de cada outro objeto para um objeto fixo c. Quantos objetos tem a categoria de fatia sobre c?", n, k, m)
		ex := fmt.Sprintf("Um objeto da fatia é um morfismo para c. Os %d endomorfismos de c, juntamente com os %d outros objetos, cada um contribuindo com %d morfismos, dão %d + %d vezes %d = %d objetos.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "universal_product_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("Na categoria dos conjuntos, pela propriedade universal, um produto de %d conjuntos, cada um de tamanho %d, tem quantos elementos?", n, k)
		ex := fmt.Sprintf("Um elemento do produto é uma tupla que escolhe um dos %d elementos de cada um dos %d conjuntos de forma independente. A cardinalidade é %d elevado a %d = %d.", k, n, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "universal_coproduct_card":
		n, k := limit(2, 12), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("Na categoria dos conjuntos, pela propriedade universal, um coproduto de %d conjuntos, cada um de tamanho %d, tem quantos elementos?", n, k)
		ex := fmt.Sprintf("O coproduto em conjuntos é a união disjunta. As %d cópias de um conjunto de %d elementos contribuem com %d vezes %d = %d elementos.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "universal_product_maps":
		n, k, a := limit(2, 5), limit(2, 5), limit(1, 4)
		ans := ipow(k, n*a)
		question := fmt.Sprintf("Na categoria dos conjuntos, quantas funções vão de um conjunto de %d elementos para um produto de %d conjuntos, cada um de tamanho %d?", a, n, k)
		ex := fmt.Sprintf("O produto tem %d elevado a %d = %d elementos. Uma função de um conjunto de %d elementos nele tem %d escolhas por elemento do domínio, dando %d elevado a %d = %d funções.", k, n, ipow(k, n), a, ipow(k, n), ipow(k, n), a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "a": a})
	case "thin_product_morphisms":
		a, b := limit(2, 8), limit(2, 8)
		ca, cb := a*(a+1)/2, b*(b+1)/2
		ans := ca * cb
		question := fmt.Sprintf("Uma categoria fina vem da ordem parcial produto sobre uma cadeia de %d elementos e uma cadeia de %d elementos. Quantos morfismos essa categoria tem no total?", a, b)
		ex := fmt.Sprintf("Um par comparável no produto é um par comparável coordenada a coordenada em cada cadeia. A primeira cadeia tem %d pares ordenados comparáveis e a segunda tem %d. Seu produto é %d vezes %d = %d morfismos.", ca, cb, ca, cb, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "thin_order_preserving_maps":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("Um funtor entre categorias finas é um mapa que preserva a ordem. Quantos mapas que preservam a ordem vão de uma cadeia de %d elementos para uma cadeia de %d elementos?", m, n)
		ex := fmt.Sprintf("Um mapa que preserva a ordem é uma sequência não decrescente de comprimento %d com valores em uma cadeia de %d elementos. A contagem por estrelas e barras dá o coeficiente binomial de %d mais %d menos 1 escolhe %d, que é %d.", m, n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "thin_monoid_functors":
		m, n := limit(2, 12), limit(2, 12)
		ans := gcd(m, n)
		question := fmt.Sprintf("Considere o grupo cíclico de ordem %d como uma categoria de um único objeto cujos morfismos são os elementos do grupo. Quantos funtores vão dessa categoria de um único objeto para a categoria de um único objeto correspondente do grupo cíclico de ordem %d?", m, n)
		ex := fmt.Sprintf("Um funtor entre categorias de um único objeto é um homomorfismo de monoides. Um homomorfismo do grupo cíclico de ordem %d para o grupo cíclico de ordem %d envia um gerador para qualquer elemento cuja ordem divide tanto %d quanto %d, então há %d tais funtores.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "groupoid_disjoint_morphisms":
		n, k := limit(1, 10), limit(2, 10)
		ans := n * k
		question := fmt.Sprintf("Um grupoide é uma união disjunta de %d cópias do grupoide de um único objeto cujos %d automorfismos formam um grupo cíclico de ordem %d. Quantos morfismos o grupoide tem no total?", n, k, k)
		ex := fmt.Sprintf("Cada uma das %d cópias contribui com seus %d automorfismos e não há morfismos entre cópias diferentes. O total é %d vezes %d = %d morfismos.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "groupoid_disjoint_inverse_pairs":
		n, k := limit(1, 6), limit(2, 10)
		fixed := 1
		if k%2 == 0 {
			fixed = 2
		}
		ans := n * (k + fixed) / 2
		question := fmt.Sprintf("Um grupoide é uma união disjunta de %d cópias do grupoide de um único objeto cujos %d automorfismos formam um grupo cíclico de ordem %d. Quantos pares inversos não ordenados de morfismos existem no total, contando os morfismos auto-inversos?", n, k, k)
		ex := fmt.Sprintf("Em um grupo cíclico de ordem %d, o mapa de quadrado tem %d elementos auto-inversos. Os %d morfismos restantes se agrupam em %d pares inversos, então cada cópia tem (%d + %d) / 2 = %d pares inversos não ordenados. Ao longo de %d cópias, o total é %d.", k, fixed, k-fixed, (k-fixed)/2, k, fixed, (k+fixed)/2, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "groupoid_connected_morphisms":
		n, k := limit(2, 8), limit(2, 8)
		ans := n * n * k
		question := fmt.Sprintf("Um grupoide conexo tem %d objetos e cada objeto tem exatamente %d automorfismos. Quantos morfismos o grupoide tem no total?", n, k)
		ex := fmt.Sprintf("Em um grupoide conexo, os morfismos de qualquer objeto x para qualquer objeto y formam um torsor para o grupo de automorfismos em y, então cada hom-conjunto tem %d elementos. Há %d vezes %d pares ordenados de objetos, dando %d vezes %d = %d morfismos.", k, n, n, n*n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "functor_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Um funtor covariante da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos é determinado por seus valores nos objetos. Quantos tais funtores existem?", n, m)
		ex := fmt.Sprintf("Os únicos morfismos são identidades, que devem mapear para identidades. Cada um dos %d objetos de origem escolhe independentemente um dos %d objetos de destino, dando %d elevado a %d = %d funtores.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "functor_chain_monotone":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("Um funtor covariante entre categorias finas é um mapa que preserva a ordem. Quantos funtores covariantes vão da cadeia de %d elementos para a cadeia de %d elementos?", m, n)
		ex := fmt.Sprintf("Mapas que preservam a ordem de uma cadeia de %d elementos para uma cadeia de %d elementos são sequências não decrescentes de comprimento %d com valores em %d, contadas pelo coeficiente binomial de %d mais %d menos 1 escolhe %d, que é %d.", m, n, m, n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "functor_group_homs":
		m, n := limit(2, 12), limit(2, 12)
		ans := gcd(m, n)
		question := fmt.Sprintf("Considere o grupo cíclico de ordem %d e o grupo cíclico de ordem %d como categorias de um único objeto. Quantos funtores covariantes vão da primeira categoria para a segunda?", m, n)
		ex := fmt.Sprintf("Um funtor covariante entre categorias de grupo de um único objeto é um homomorfismo de grupos. O gerador do grupo cíclico de ordem %d pode ser levado a qualquer elemento do grupo cíclico de ordem %d cuja ordem divide tanto %d quanto %d, então há %d funtores.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "contra_chain_reversing":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("Um funtor contravariante entre categorias finas é um mapa que inverte a ordem. Quantos funtores contravariantes vão de uma cadeia de %d elementos para uma cadeia de %d elementos?", m, n)
		ex := fmt.Sprintf("Inverter a cadeia alvo transforma mapas que invertem a ordem em mapas que preservam a ordem. O número de sequências não decrescentes de comprimento %d com valores em %d é o coeficiente binomial de %d mais %d menos 1 escolhe %d, que é %d.", m, n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "contra_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Um funtor contravariante da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos é determinado por seus valores nos objetos. Quantos funtores contravariantes desse tipo existem?", n, m)
		ex := fmt.Sprintf("A categoria discreta é isomorfa à sua oposta, e um funtor ainda é uma atribuição de um dos %d objetos alvo a cada um dos %d objetos fonte. Há %d elevado a %d = %d funtores.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "contra_group_homs":
		m, n := limit(2, 12), limit(2, 12)
		ans := gcd(m, n)
		question := fmt.Sprintf("Considere os grupos cíclicos de ordens %d e %d como categorias de um único objeto. Quantos funtores contravariantes vão da primeira categoria para a segunda?", m, n)
		ex := fmt.Sprintf("Um funtor contravariante da primeira categoria de um único objeto é um homomorfismo de monoides do oposto do grupo cíclico de ordem %d no grupo cíclico de ordem %d. O oposto é isomorfo ao mesmo grupo cíclico, então a contagem é o número de elementos cuja ordem divide tanto %d quanto %d, que é %d.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "faithful_discrete_functors":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Todo funtor de uma categoria discreta é fiel porque todo hom-set tem no máximo um elemento. Quantos funtores vão da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos?", n, m)
		ex := fmt.Sprintf("Cada um dos %d objetos fonte escolhe um dos %d objetos alvo, e todos esses funtores são automaticamente fiéis. A contagem é %d elevado a %d = %d.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "faithful_chain_functors":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("Todo funtor entre categorias finas é fiel porque todo hom-set tem no máximo um elemento. Quantos funtores vão da cadeia de %d elementos para a cadeia de %d elementos?", m, n)
		ex := fmt.Sprintf("Funtores entre categorias finas são mapas que preservam a ordem. Eles totalizam o coeficiente binomial de %d mais %d menos 1 escolhe %d, que é %d, e todos são fiéis.", m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "faithful_chain_to_discrete":
		m, n := limit(2, 9), limit(2, 9)
		ans := n
		question := fmt.Sprintf("Quantos funtores vão da categoria fina de uma cadeia com %d objetos para a categoria discreta sobre %d objetos? Todo funtor desse tipo é fiel.", m, n)
		ex := fmt.Sprintf("Como a cadeia é conexa, todos os %d objetos fonte devem ser levados ao mesmo objeto alvo para que cada morfismo não identidade da cadeia seja levado a uma identidade. Há %d escolhas de objeto alvo. Cada funtor constante é fiel, dando %d funtores.", m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "full_chain_surjections":
		m := limit(4, 12)
		n := limit(2, m-1)
		ans := choose(m-1, n-1)
		question := fmt.Sprintf("Um funtor entre categorias finas é pleno exatamente quando o mapa que preserva a ordem é sobrejetor. Quantos funtores plenos vão de uma cadeia de %d elementos sobre uma cadeia de %d elementos?", m, n)
		ex := fmt.Sprintf("Uma sobrejeção monótona de uma cadeia de %d elementos sobre uma cadeia de %d elementos é determinada pelos %d pontos de corte no domínio de %d elementos. O número de escolhas é o coeficiente binomial de %d escolhe %d, que é %d.", m, n, n-1, m-1, m-1, n-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "full_faithful_chain_functors":
		m, n := limit(2, 7), limit(2, 9)
		ans := 0
		if n >= m {
			ans = choose(n, m)
		}
		question := fmt.Sprintf("Um funtor entre categorias finas é plenamente fiel exatamente quando o mapa que preserva a ordem reflete a ordem. Quantos funtores plenamente fiéis vão de uma cadeia de %d elementos para uma cadeia de %d elementos?", m, n)
		ex := fmt.Sprintf("Um mapa estritamente crescente de uma cadeia de %d elementos para uma cadeia de %d elementos existe apenas quando o alvo tem pelo menos tantos elementos. O número é o coeficiente binomial de %d escolhe %d, que é %d.", m, n, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "full_discrete_functors":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Todo funtor de uma categoria discreta é pleno porque tanto os hom-sets fonte quanto alvo entre objetos distintos são vazios. Quantos funtores vão da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos?", n, m)
		ex := fmt.Sprintf("Cada um dos %d objetos fonte escolhe um dos %d objetos alvo independentemente, e todos esses funtores são plenos. A contagem é %d elevado a %d = %d.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "esssurj_discrete_count":
		m := limit(2, 5)
		n := limit(m, 9)
		ans := countSurjections(n, m)
		question := fmt.Sprintf("Um funtor entre categorias discretas é essencialmente sobrejetor exatamente quando seu mapa nos objetos é sobrejetor. Quantos funtores essencialmente sobrejetores vão da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos?", n, m)
		ex := fmt.Sprintf("Para categorias discretas, a sobrejetividade essencial é a sobrejetividade comum nos objetos. O número de sobrejeções de um conjunto de %d elementos para um conjunto de %d elementos é %d por inclusão-exclusão.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "esssurj_discrete_equivalence":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Um funtor entre categorias discretas é uma equivalência exatamente quando é essencialmente sobrejetor e plenamente fiel, o que força uma bijeção nos objetos. Quantas equivalências vão da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos?", n, m)
		ex := fmt.Sprintf("Uma equivalência entre categorias discretas deve ser uma bijeção nos objetos. Bijeções entre conjuntos de tamanhos %d e %d totalizam %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "esssurj_groupoid_functors":
		m := limit(2, 4)
		n := limit(m, 7)
		k := limit(1, 4)
		ans := countSurjections(n, m) * ipow(k, n)
		question := fmt.Sprintf("Seja D a união disjunta de %d grupoides conexos, cada um com %d objetos. Um funtor da categoria discreta sobre %d objetos para D é essencialmente sobrejetor exatamente quando seu mapa induzido para as %d classes de isomorfismo é sobrejetor. Quantos funtores essencialmente sobrejetores desse tipo existem?", m, k, n, m)
		ex := fmt.Sprintf("Escolha uma sobrejeção dos %d objetos fonte sobre as %d componentes de %d maneiras. Para cada um dos %d objetos fonte, escolha um dos %d objetos dentro de sua componente escolhida, dando %d elevado a %d maneiras. O total é %d vezes %d = %d.", n, m, countSurjections(n, m), n, k, k, n, countSurjections(n, m), ipow(k, n), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m, "k": k})
	case "nat_trans_discrete_chain":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m*(m+1)/2, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e seja C a categoria fina de uma cadeia com %d elementos. Quantos pares ordenados de funtores F e G de D para C admitem uma transformação natural de F para G?", n, m)
		ex := fmt.Sprintf("A naturalidade em um domínio discreto não impõe restrições além da condição das componentes. Em cada um dos %d objetos, o par de valores f e g deve satisfazer f menor ou igual a g, o que dá %d vezes %d mais 1 dividido por 2 = %d pares ordenados por objeto. A independência dá %d elevado a %d = %d pares.", n, m, m, m*(m+1)/2, m*(m+1)/2, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "nat_trans_constant_sets":
		n := limit(2, 5)
		a, b := limit(2, 6), limit(2, 7)
		ans := ipow(b, a)
		question := fmt.Sprintf("Seja D uma categoria com %d objetos. Seja o funtor constante com valor A usando um conjunto de %d elementos e o funtor constante com valor B usando um conjunto de %d elementos. Quantas transformações naturais vão do primeiro funtor constante para o segundo?", n, a, b)
		ex := fmt.Sprintf("A naturalidade com todo morfismo de D força todas as componentes a serem a mesma função de A para B. Cada um dos %d elementos de A escolhe um dos %d elementos de B, então há %d elevado a %d = %d transformações naturais.", a, b, b, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "b": b})
	case "nat_trans_discrete_sets":
		n := limit(2, 5)
		a, b := limit(1, 4), limit(2, 5)
		ans := ipow(b, a*n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos. Um funtor F de D para conjuntos associa um conjunto de %d elementos a cada objeto e um funtor G associa um conjunto de %d elementos a cada objeto. Quantas transformações naturais vão de F para G?", n, a, b)
		ex := fmt.Sprintf("Em cada um dos %d objetos, uma componente é uma função de um conjunto de %d elementos para um conjunto de %d elementos, dando %d elevado a %d = %d escolhas. A naturalidade na categoria discreta não acrescenta restrição, então o total é %d elevado a %d = %d.", n, a, b, b, a, ipow(b, a), ipow(b, a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "b": b})
	case "nat_iso_discrete_sets":
		n, a := limit(2, 4), limit(2, 5)
		ans := ipow(fact(a), n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos. Ambos os funtores F e G de D para conjuntos associam um conjunto de %d elementos a cada objeto. Quantos isomorfismos naturais vão de F para G?", n, a)
		ex := fmt.Sprintf("Um isomorfismo natural tem uma bijeção como componente em cada objeto. Há %d fatorial = %d bijeções em um conjunto de %d elementos, e os %d objetos escolhem independentemente, dando %d elevado a %d = %d isomorfismos naturais.", a, fact(a), a, n, fact(a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "nat_iso_discrete_chain":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e C a categoria fina de uma cadeia com %d elementos. Quantos pares ordenados de funtores F e G de D para C são naturalmente isomorfos?", n, m)
		ex := fmt.Sprintf("Isomorfismos naturais têm componentes isomorfas em cada objeto. Em uma categoria fina os únicos isomorfismos são identidades, então F e G devem coincidir em cada um dos %d objetos. Cada objeto escolhe um valor comum entre %d elementos, dando %d elevado a %d = %d pares.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "nat_iso_representables":
		a, b := limit(2, 8), limit(2, 8)
		ans := 0
		if a == b {
			ans = fact(a)
		}
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, sejam Hom(A,-) e Hom(B,-) funtores representáveis covariantes para um conjunto A de %d elementos e um conjunto B de %d elementos. Quantos isomorfismos naturais vão de Hom(A,-) para Hom(B,-)?", a, b)
		ex := fmt.Sprintf("Pelo lema de Yoneda, isomorfismos naturais entre esses representáveis correspondem a bijeções de B para A. Os tamanhos são %d e %d, então a contagem é %d.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "funcat_discrete_objects":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e E a categoria discreta sobre %d objetos. Quantos objetos tem a categoria de funtores cujos objetos são os funtores de D para E?", n, m)
		ex := fmt.Sprintf("Os objetos da categoria de funtores são funtores de D para E. Cada um dos %d objetos de origem escolhe um dos %d objetos de destino, dando %d elevado a %d = %d objetos.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "funcat_discrete_chain_morphisms":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m*(m+1)/2, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e C a categoria fina de uma cadeia com %d elementos. Quantos morfismos tem, no total, a categoria de funtores cujos objetos são os funtores de D para C?", n, m)
		ex := fmt.Sprintf("Um morfismo na categoria de funtores é uma transformação natural. Em cada um dos %d objetos, seus valores de origem e destino formam um par ordenado a no máximo b na cadeia, dando %d vezes %d mais 1 dividido por 2 = %d escolhas por objeto. Portanto o total é %d elevado a %d = %d morfismos.", n, m, m, m*(m+1)/2, m*(m+1)/2, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "funcat_discrete_chain_isomorphisms":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e C a categoria fina de uma cadeia com %d elementos. Quantos isomorfismos tem, no total, a categoria de funtores cujos objetos são os funtores de D para C?", n, m)
		ex := fmt.Sprintf("Em uma categoria fina todo isomorfismo é uma identidade. Assim, um isomorfismo natural existe apenas entre funtores iguais e é único. A categoria de funtores tem %d elevado a %d = %d objetos, então tem %d isomorfismos.", m, n, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "equivalence_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Quantas equivalências vão da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos?", n, m)
		ex := fmt.Sprintf("Uma equivalência entre categorias discretas é um funtor plenamente fiel e essencialmente sobrejetor, portanto uma bijeção sobre os objetos. Entre conjuntos de tamanhos %d e %d a contagem é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "equivalence_quasi_inverse_pairs":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Quantos pares ordenados de funtores F e G formam uma equivalência entre a categoria discreta sobre %d objetos e a categoria discreta sobre %d objetos, com G um quase-inverso de F?", n, m)
		ex := fmt.Sprintf("Cada equivalência é uma bijeção F sobre os objetos e seu quase-inverso G é a bijeção inversa. Entre conjuntos de tamanhos %d e %d o número de pares ordenados é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "equivalence_groupoid_skeleton_morphisms":
		c, k := limit(1, 8), limit(2, 8)
		ans := c * k
		question := fmt.Sprintf("Um grupoide finito tem %d componentes conexas. Cada componente é equivalente a um grupoide de um objeto com %d automorfismos. Quantos morfismos tem um esqueleto do grupoide?", c, k)
		ex := fmt.Sprintf("Um esqueleto tem um objeto para cada uma das %d componentes conexas e nenhum morfismo entre objetos diferentes. Cada objeto tem %d automorfismos, dando %d vezes %d = %d morfismos.", c, k, c, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "k": k})
	case "skeleton_uniform_classes":
		k := limit(2, 6)
		q := limit(1, 8)
		n := k * q
		ans := q
		question := fmt.Sprintf("Uma categoria finita tem %d objetos particionados em classes de isomorfismo de tamanho %d cada. Quantos objetos tem um esqueleto da categoria?", n, k)
		ex := fmt.Sprintf("Cada classe de isomorfismo contribui com exatamente um objeto para o esqueleto. Há %d dividido por %d = %d classes de isomorfismo, então o esqueleto tem %d objetos.", n, k, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "skeleton_groupoid_morphisms":
		c, k := limit(1, 8), limit(2, 8)
		ans := c * k
		question := fmt.Sprintf("Um grupoide finito tem %d componentes conexas e cada componente tem um esqueleto de um objeto cujo grupo de automorfismos tem %d elementos. Quantos morfismos tem um esqueleto do grupoide?", c, k)
		ex := fmt.Sprintf("O esqueleto tem um objeto para cada uma das %d componentes. Cada um desses objetos tem %d endomorfismos que são todos automorfismos, e não há morfismos entre componentes diferentes. O total é %d vezes %d = %d.", c, k, c, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "k": k})
	case "skeleton_thin_product_morphisms":
		a, b := limit(2, 8), limit(2, 8)
		ca, cb := a*(a+1)/2, b*(b+1)/2
		ans := ca * cb
		question := fmt.Sprintf("Uma categoria fina surge da ordem parcial produto sobre cadeias de %d e %d elementos. Seu esqueleto é a própria categoria. Quantos morfismos tem o esqueleto?", a, b)
		ex := fmt.Sprintf("Uma categoria fina antissimétrica não tem objetos isomorfos distintos, então ela é igual ao seu esqueleto. As duas cadeias contribuem com %d e %d pares ordenados comparáveis, dando %d vezes %d = %d morfismos.", ca, cb, ca, cb, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "hom_functor_total_size":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("Uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos de um objeto fixo c para cada outro objeto. Quantos elementos há na união disjunta dos conjuntos Hom(c,y) quando y percorre todos os objetos?", n, k, m)
		ex := fmt.Sprintf("O funtor hom covariante em c coleta todos os morfismos que saem de c. Os endomorfismos de c contribuem com %d e os %d outros objetos de destino contribuem com %d cada, dando %d + %d vezes %d = %d elementos.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "hom_functor_contra_size":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("Uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos de cada outro objeto para um objeto fixo c. Quantos elementos há na união disjunta de Hom(x,c) quando x percorre todos os objetos?", n, k, m)
		ex := fmt.Sprintf("O funtor hom contravariante em c coleta todos os morfismos que entram em c. Os endomorfismos de c contribuem com %d e os %d outros objetos de origem contribuem com %d cada, dando %d + %d vezes %d = %d elementos.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "hom_functor_chain_size":
		n := limit(2, 12)
		i := limit(1, n)
		ans := n - i + 1
		question := fmt.Sprintf("Seja C a categoria fina de uma cadeia com %d objetos numerados de 1 a %d. Para o %d-ésimo objeto c, quantos elementos tem, no total, o funtor hom covariante Hom(c,-) em todos os objetos?", n, n, i)
		ex := fmt.Sprintf("Em uma categoria fina, Hom(c,y) tem exatamente um elemento quando c está em ou abaixo de y e é vazio caso contrário. Exatamente os objetos numerados de %d a %d estão em ou acima de c, então há %d elementos.", i, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "i": i})
	case "representable_total_size":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("Um funtor representável sobre uma categoria finita é naturalmente isomorfo a um funtor hom. Se a categoria tem %d objetos, %d endomorfismos em cada objeto e %d morfismos do objeto representante para cada outro objeto, quantos elementos tem o funtor representável no total em todos os objetos?", n, k, m)
		ex := fmt.Sprintf("O funtor representável tem a mesma cardinalidade total que o funtor hom em seu objeto representante. Esse funtor hom contém %d endomorfismos no objeto representante mais %d vezes %d morfismos para outros objetos, dando %d elementos.", k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "representable_yoneda_transformations":
		n, k := limit(2, 8), limit(1, 4)
		ans := ipow(n, k)
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, seja F que envia um conjunto X ao seu produto cartesiano %d-ário e seja A um conjunto de %d elementos. Quantas transformações naturais vão de Hom(A,-) para F?", k, n)
		ex := fmt.Sprintf("Pelo lema de Yoneda, transformações naturais de Hom(A,-) para F correspondem a elementos de F(A). O conjunto F(A) é o produto cartesiano %d-ário de um conjunto de %d elementos com ele mesmo, então tem %d elevado a %d = %d elementos.", k, n, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "representable_natural_isos":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, A é um conjunto de %d elementos e B é um conjunto de %d elementos. Quantos isomorfismos naturais vão de Hom(A,-) para Hom(B,-)?", n, m)
		ex := fmt.Sprintf("Pelo lema de Yoneda, isomorfismos naturais de Hom(A,-) para Hom(B,-) correspondem a bijeções de B para A. Com tamanhos %d e %d a contagem é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "universal_element_tuples":
		n, m := limit(2, 7), limit(2, 7)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, seja F o funtor que leva um conjunto ao seu produto cartesiano %d-ário. Um elemento universal de F está em F(A) para um conjunto A de %d elementos e faz com que Hom(A,-) para F seja um isomorfismo natural. Quantos elementos universais F(A) contém?", m, n)
		ex := fmt.Sprintf("As transformações naturais de Hom(A,-) para F correspondem a elementos de F(A), o conjunto das %d-uplas de elementos de A. Tal elemento dá um isomorfismo natural exatamente quando a tupla lista todos os %d elementos de A sem repetição. A contagem é %d.", m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "universal_element_isos_in_hom":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Na categoria dos conjuntos finitos, A tem %d elementos e B tem %d elementos. Um elemento universal de Hom(A,-) que está em Hom(A,B) é um isomorfismo de A para B. Quantos desses elementos universais existem em Hom(A,B)?", n, m)
		ex := fmt.Sprintf("Pelo lema de Yoneda, os elementos de Hom(A,B) que induzem um isomorfismo natural são exatamente as bijeções de A para B. Com tamanhos %d e %d, existem %d tais elementos.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "universal_element_groupoid":
		n, k := limit(2, 8), limit(2, 8)
		ans := k
		question := fmt.Sprintf("Um grupoide finito conexo tem %d objetos e exatamente %d isomorfismos entre quaisquer dois objetos. Para objetos fixos A e B, quantos elementos universais de Hom(A,-) estão em Hom(A,B)?", n, k)
		ex := fmt.Sprintf("Em um grupoide conexo, todo morfismo entre dois objetos é um isomorfismo. Todos os %d elementos de Hom(A,B) são isomorfismos e cada um dá um isomorfismo natural de Hom(B,-) para Hom(A,-), então existem %d elementos universais.", k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "yoneda_nat_trans_value":
		n, k := limit(2, 8), limit(1, 4)
		ans := ipow(n, k)
		question := fmt.Sprintf("Na categoria dos conjuntos, seja F o funtor que leva um conjunto X ao seu produto cartesiano %d-ário e seja A um conjunto de %d elementos. Pelo lema de Yoneda, as transformações naturais de Hom(A,-) para F correspondem a elementos de F(A). Quantas dessas transformações naturais existem?", k, n)
		ex := fmt.Sprintf("A bijeção de Yoneda identifica transformações naturais com elementos de F(A). Como F(A) é o produto cartesiano %d-ário de um conjunto de %d elementos com ele mesmo, sua cardinalidade é %d elevado a %d = %d.", k, n, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "yoneda_contra_presheaf":
		n, m := limit(2, 8), limit(1, 4)
		ans := ipow(2, n*m)
		question := fmt.Sprintf("Seja F o pré-feixe contravariante sobre conjuntos finitos que leva um conjunto X a %d-uplas de subconjuntos de X. Para um conjunto A de %d elementos, quantas transformações naturais vão de Hom(-,A) para F?", m, n)
		ex := fmt.Sprintf("O Yoneda contravariante dá uma bijeção entre transformações naturais de Hom(-,A) para F e elementos de F(A). O conjunto A tem 2 elevado a %d = %d subconjuntos, então F(A) tem (2 elevado a %d) elevado a %d = 2 elevado a %d = %d elementos.", n, ipow(2, n), n, m, n*m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "yoneda_hom_to_hom":
		a, b := limit(2, 7), limit(2, 7)
		ans := ipow(a, b)
		question := fmt.Sprintf("Na categoria dos conjuntos, seja A um conjunto de %d elementos e B um conjunto de %d elementos. Quantas transformações naturais vão de Hom(A,-) para Hom(B,-)?", a, b)
		ex := fmt.Sprintf("Pelo lema de Yoneda, as transformações naturais de Hom(A,-) para Hom(B,-) correspondem a elementos de Hom(B,A). Uma função do conjunto B de %d elementos para o conjunto A de %d elementos tem %d escolhas para cada um dos %d elementos, dando %d elevado a %d = %d transformações.", b, a, a, b, a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "yoneda_embedding_elts":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("A categoria dos elementos do pré-feixe representável Hom(-,c) é a categoria das fatias sobre c. Uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos de cada outro objeto para c. Quantos objetos essa categoria dos elementos tem?", n, k, m)
		ex := fmt.Sprintf("Os objetos da categoria dos elementos são morfismos para c. Os endomorfismos de c contribuem com %d e os %d outros objetos contribuem com %d cada, dando %d + %d vezes %d = %d objetos.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "yoneda_embedding_nat_trans_representables":
		a, b := limit(2, 7), limit(2, 7)
		ans := ipow(b, a)
		question := fmt.Sprintf("Na categoria dos pré-feixes sobre conjuntos finitos, sejam y(A)=Hom(-,A) e y(B)=Hom(-,B) pré-feixes representáveis para um conjunto A de %d elementos e um conjunto B de %d elementos. Quantas transformações naturais vão de y(A) para y(B)?", a, b)
		ex := fmt.Sprintf("Pelo lema de Yoneda, as transformações naturais de Hom(-,A) para Hom(-,B) correspondem a elementos de Hom(A,B). Uma função do conjunto A de %d elementos para o conjunto B de %d elementos tem %d escolhas para cada um dos %d elementos, dando %d elevado a %d = %d transformações.", a, b, b, a, b, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "yoneda_embedding_representables_up_to_iso":
		k := limit(2, 5)
		q := limit(1, 6)
		n := k * q
		ans := q
		question := fmt.Sprintf("Uma categoria finita tem %d objetos particionados em classes de isomorfismo de tamanho %d cada. Quantos pré-feixes representáveis ela tem a menos de isomorfismo natural?", n, k)
		ex := fmt.Sprintf("Pré-feixes representáveis são isomorfos exatamente quando seus objetos representantes são isomorfos. Os %d objetos formam %d dividido por %d = %d classes de isomorfismo, então existem %d pré-feixes representáveis a menos de isomorfismo natural.", n, n, k, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "presheaf_subset_assignments":
		n, k := limit(2, 6), limit(1, 4)
		ans := ipow(2, n*k)
		question := fmt.Sprintf("Um pré-feixe sobre a categoria discreta com %d objetos associa a cada objeto um subconjunto de um conjunto fixo de %d elementos. Quantos desses pré-feixes existem?", n, k)
		ex := fmt.Sprintf("Cada um dos %d objetos escolhe independentemente um dos 2 elevado a %d = %d subconjuntos. O número de atribuições é (2 elevado a %d) elevado a %d = 2 elevado a %d = %d.", n, k, ipow(2, k), k, n, n*k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "presheaf_chain_reversing":
		n, m := limit(2, 8), limit(2, 8)
		ans := choose(n+m-1, n)
		question := fmt.Sprintf("Um pré-feixe sobre uma categoria fina com valores em uma cadeia é um funtor contravariante entre categorias finas, logo uma aplicação que inverte a ordem. Quantos pré-feixes existem da categoria fina de uma cadeia com %d elementos para a cadeia com %d elementos?", n, m)
		ex := fmt.Sprintf("Inverter a fonte ou o alvo transforma aplicações que invertem a ordem em aplicações que preservam a ordem. O número de sequências não decrescentes de comprimento %d com valores em %d é o coeficiente binomial de %d mais %d menos 1 escolhe %d, que é %d.", n, m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "presheaf_morphism_count":
		n, k, m := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(m, k*n)
		question := fmt.Sprintf("Na categoria discreta com %d objetos, um pré-feixe F associa um conjunto de %d elementos a cada objeto e um pré-feixe G associa um conjunto de %d elementos a cada objeto. Quantas transformações naturais vão de F para G?", n, k, m)
		ex := fmt.Sprintf("Em cada um dos %d objetos, uma componente é uma função de um conjunto de %d elementos para um conjunto de %d elementos, dando %d elevado a %d escolhas. Como o domínio é discreto, essas escolhas são independentes, então o total é %d elevado a %d = %d.", n, k, m, m, k, ipow(m, k), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "presheaf_cat_objects":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e E a categoria discreta sobre %d objetos. Quantos objetos tem a categoria dos pré-feixes de funtores contravariantes de D para E?", n, m)
		ex := fmt.Sprintf("Um pré-feixe sobre D com valores em E é um funtor do oposto de D para E. Como D é discreta, seu oposto é ela mesma, então cada um dos %d objetos fonte escolhe um dos %d objetos alvo. A contagem é %d elevado a %d = %d objetos.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "presheaf_cat_morphisms":
		n, a, b := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(b, a*n)
		question := fmt.Sprintf("Na categoria discreta com %d objetos, dois pré-feixes associam cada um um conjunto de %d elementos a cada objeto e o pré-feixe alvo associa um conjunto de %d elementos a cada objeto. Quantos morfismos vão do primeiro pré-feixe para o segundo na categoria dos pré-feixes?", n, a, b)
		ex := fmt.Sprintf("Um morfismo na categoria dos pré-feixes é uma transformação natural. Em cada um dos %d objetos, sua componente é uma função de um conjunto de %d elementos para um conjunto de %d elementos, dando %d elevado a %d escolhas. A independência resulta em %d elevado a %d = %d morfismos.", n, a, b, b, a, ipow(b, a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "b": b})
	case "presheaf_cat_natural_isos":
		n, a := limit(2, 4), limit(2, 5)
		ans := ipow(fact(a), n)
		question := fmt.Sprintf("Na categoria discreta com %d objetos, dois pré-feixes associam cada um um conjunto de %d elementos a cada objeto. Quantos isomorfismos naturais vão do primeiro pré-feixe para o segundo na categoria dos pré-feixes?", n, a)
		ex := fmt.Sprintf("Em cada objeto, um isomorfismo natural tem uma bijeção entre dois conjuntos de %d elementos, com %d fatorial = %d escolhas. Os %d objetos escolhem independentemente, dando %d elevado a %d = %d isomorfismos naturais.", a, a, fact(a), n, fact(a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "yoneda_ff_hom_count":
		n, k, m := limit(3, 9), limit(1, 5), limit(1, 4)
		ans := m
		question := fmt.Sprintf("Uma categoria finita tem %d objetos, %d endomorfismos em cada objeto e %d morfismos entre quaisquer dois objetos distintos. Escolha dois objetos distintos A e B. Quantas transformações naturais vão do pré-feixe representável y(A) para y(B)?", n, k, m)
		ex := fmt.Sprintf("O mergulho de Yoneda é plenamente fiel, então as transformações naturais de y(A) para y(B) estão em bijeção com os morfismos de A para B. Objetos distintos têm %d morfismos entre si, então existem %d transformações naturais.", m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "yoneda_ff_discrete_injections":
		n, m := limit(2, 5), limit(2, 8)
		ans := 0
		if m >= n {
			ans = falling(m, n)
		}
		question := fmt.Sprintf("Um funtor entre categorias discretas é plenamente fiel exatamente quando é injetivo sobre os objetos. Quantos funtores plenamente fiéis vão da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos?", n, m)
		ex := fmt.Sprintf("Um funtor plenamente fiel entre categorias discretas deve ser injetivo sobre os objetos. Escolher imagens distintas para os %d objetos fonte entre os %d objetos alvo dá %d funtores.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "yoneda_ff_group_homs":
		m, n := limit(2, 8), limit(2, 12)
		ans := 0
		if n%m == 0 {
			ans = phi(m)
		}
		question := fmt.Sprintf("Considere os grupos cíclicos de ordens %d e %d como categorias com um único objeto. Um funtor entre eles é plenamente fiel exatamente quando o homomorfismo de grupos induzido é injetivo. Quantos funtores plenamente fiéis vão do grupo cíclico de ordem %d para o grupo cíclico de ordem %d?", m, n, m, n)
		ex := fmt.Sprintf("Um homomorfismo injetivo do grupo cíclico de ordem %d para o grupo cíclico de ordem %d existe exatamente quando %d divide %d. Seu gerador pode ser levado a qualquer elemento de ordem %d no alvo, e há o totiente de Euler de %d = %d tais elementos.", m, n, m, n, m, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "cayley_image_size":
		a, b := limit(2, 8), limit(2, 8)
		ans := a * b
		question := fmt.Sprintf("Seja G o produto direto de grupos cíclicos de ordens %d e %d. Sob o mergulho de Cayley de G no grupo simétrico sobre seu conjunto subjacente, quantas permutações estão no subgrupo imagem?", a, b)
		ex := fmt.Sprintf("O mergulho de Cayley é injetivo e sua imagem tem a mesma cardinalidade que G. O produto direto tem %d vezes %d = %d elementos, então o subgrupo imagem tem %d permutações.", a, b, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "cayley_nonidentity_count":
		a, b := limit(2, 8), limit(2, 8)
		ans := a*b - 1
		question := fmt.Sprintf("Seja G o produto direto de grupos cíclicos de ordens %d e %d. Sob o mergulho de Cayley de G no grupo simétrico sobre seu conjunto subjacente, quantas permutações não identidade estão no subgrupo imagem?", a, b)
		ex := fmt.Sprintf("O subgrupo imagem tem o mesmo tamanho que G, que é %d vezes %d = %d. Removendo a permutação identidade restam %d permutações não identidade.", a, b, a*b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "cayley_index_sym":
		g := limit(3, 8)
		ans := fact(g - 1)
		question := fmt.Sprintf("Seja G um grupo de ordem %d. O mergulho de Cayley realiza G como um subgrupo do grupo simétrico sobre seu conjunto subjacente, que tem ordem %d fatorial. Quantas classes laterais à esquerda do subgrupo imagem existem no grupo simétrico?", g, g)
		ex := fmt.Sprintf("O subgrupo imagem tem ordem %d e o grupo simétrico tem ordem %d fatorial. Por Lagrange o número de classes laterais à esquerda é %d fatorial dividido por %d, que é igual a %d fatorial = %d.", g, g, g, g, g-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"g": g})
	case "dedekind_product_elements":
		n, m := limit(2, 7), limit(2, 8)
		ans := ipow(2, n) * m
		question := fmt.Sprintf("O completamento de Dedekind-MacNeille de um reticulado finito é ele mesmo. Para o reticulado obtido como o produto do reticulado booleano dos subconjuntos de um conjunto de %d elementos e uma cadeia com %d elementos, quantos elementos tem o completamento?", n, m)
		ex := fmt.Sprintf("Um reticulado finito já é completo, então seu completamento de Dedekind-MacNeille é ele mesmo. O reticulado booleano tem 2 elevado a %d = %d elementos e a cadeia tem %d elementos, dando %d vezes %d = %d elementos.", n, ipow(2, n), m, ipow(2, n), m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "dedekind_boolean_elements":
		n := limit(2, 12)
		ans := ipow(2, n)
		question := fmt.Sprintf("Para um conjunto com %d elementos o reticulado booleano de todos os subconjuntos já é completo. Quantos elementos tem seu completamento de Dedekind-MacNeille?", n)
		ex := fmt.Sprintf("Todo subconjunto é um elemento do reticulado booleano, então ele tem 2 elevado a %d = %d elementos. Como é completo, seu completamento de Dedekind-MacNeille é o próprio reticulado e também tem %d elementos.", n, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "dedekind_boolean_proper_cuts":
		n := limit(2, 12)
		ans := ipow(2, n) - 2
		question := fmt.Sprintf("Para um conjunto com %d elementos o reticulado booleano de todos os subconjuntos já é completo, então todo corte em seu completamento de Dedekind-MacNeille é principal. Quantos cortes próprios não vazios existem?", n)
		ex := fmt.Sprintf("O reticulado booleano tem 2 elevado a %d = %d subconjuntos. Excluindo o conjunto vazio e o conjunto todo restam %d menos 2 = %d cortes próprios não vazios.", n, ipow(2, n), ipow(2, n), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "initial_morphisms_product_poset":
		a, b := limit(2, 8), limit(2, 8)
		ans := a * b
		question := fmt.Sprintf("Seja C a categoria fina da ordem parcial produto sobre cadeias de %d e %d elementos. Quantos morfismos saem do objeto inicial no total?", a, b)
		ex := fmt.Sprintf("O poset produto tem %d vezes %d = %d objetos e seu elemento mínimo é inicial. Em uma categoria fina há exatamente um morfismo do objeto inicial para cada objeto, então há %d morfismos saindo dele.", a, b, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "terminal_morphisms_product_poset":
		a, b := limit(2, 8), limit(2, 8)
		ans := a * b
		question := fmt.Sprintf("Seja C a categoria fina da ordem parcial produto sobre cadeias de %d e %d elementos. Quantos morfismos entram no objeto terminal no total?", a, b)
		ex := fmt.Sprintf("O poset produto tem %d vezes %d = %d objetos e seu elemento máximo é terminal. Em uma categoria fina há exatamente um morfismo de cada objeto para o objeto terminal, então há %d morfismos entrando nele.", a, b, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "initial_indiscrete_objects":
		n := limit(2, 30)
		ans := n
		question := fmt.Sprintf("Seja C a categoria indiscreta sobre %d objetos, com exatamente um morfismo entre cada par ordenado de objetos. Quantos objetos iniciais C tem?", n)
		ex := fmt.Sprintf("Para qualquer objeto x escolhido e qualquer objeto y há exatamente um morfismo de x para y, já que todo hom-set é um singleton. Assim, cada um dos %d objetos é inicial, então a contagem é %d.", n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "product_set_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("Na categoria dos conjuntos, um produto de %d conjuntos cada um de cardinalidade %d tem quantos elementos?", n, k)
		ex := fmt.Sprintf("Um elemento do produto escolhe um dos %d elementos de cada um dos %d fatores independentemente. A cardinalidade é %d elevado a %d = %d.", k, n, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "product_set_maps":
		n, k, a := limit(2, 5), limit(2, 5), limit(1, 4)
		ans := ipow(k, n*a)
		question := fmt.Sprintf("Na categoria dos conjuntos, quantas funções vão de um conjunto de %d elementos para um produto de %d conjuntos cada um de cardinalidade %d?", a, n, k)
		ex := fmt.Sprintf("O produto tem %d elevado a %d = %d elementos. Uma função de um conjunto de %d elementos para ele tem %d escolhas por elemento do domínio, então há %d elevado a %d = %d funções.", k, n, ipow(k, n), a, ipow(k, n), ipow(k, n), a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "a": a})
	case "product_poset_bottom_pairs":
		a, b := limit(2, 8), limit(2, 8)
		ans := (2*a - 1) * (2*b - 1)
		question := fmt.Sprintf("Veja a ordem parcial produto sobre cadeias de %d e %d elementos como uma categoria fina. Quantos pares ordenados de objetos têm produto categórico igual ao elemento mínimo?", a, b)
		ex := fmt.Sprintf("Em uma categoria fina o produto categórico é o ínfimo. Em uma cadeia de %d elementos o número de pares ordenados com mínimo igual ao elemento mínimo é %d ao quadrado menos %d ao quadrado = %d. O poset produto multiplica as duas contagens de coordenadas, dando %d vezes %d = %d.", a, a, a-1, 2*a-1, 2*a-1, 2*b-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "coproduct_set_card":
		n, k := limit(2, 15), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("Na categoria dos conjuntos, um coproduto de %d conjuntos cada um de cardinalidade %d tem quantos elementos?", n, k)
		ex := fmt.Sprintf("O coproduto em conjuntos é a união disjunta. Os %d conjuntos, cada um de tamanho %d, contribuem com %d vezes %d = %d elementos.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "coproduct_set_maps":
		n, k, m := limit(2, 4), limit(2, 4), limit(2, 5)
		ans := ipow(m, k*n)
		question := fmt.Sprintf("Na categoria dos conjuntos, quantas funções vão de um coproduto de %d conjuntos cada um de cardinalidade %d para um conjunto de %d elementos?", n, k, m)
		ex := fmt.Sprintf("O coproduto tem %d vezes %d = %d elementos. Cada elemento do coproduto escolhe uma das %d imagens independentemente, dando %d elevado a %d = %d funções.", n, k, n*k, m, m, n*k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "coproduct_poset_top_pairs":
		a, b := limit(2, 8), limit(2, 8)
		ans := (2*a - 1) * (2*b - 1)
		question := fmt.Sprintf("Veja a ordem parcial produto sobre cadeias de %d e %d elementos como uma categoria fina. Quantos pares ordenados de objetos têm coproduto categórico igual ao elemento máximo?", a, b)
		ex := fmt.Sprintf("Em uma categoria fina o coproduto categórico é o supremo. Em uma cadeia de %d elementos o número de pares ordenados com máximo igual ao elemento máximo é %d ao quadrado menos %d ao quadrado = %d. O poset produto multiplica as duas contagens de coordenadas, dando %d vezes %d = %d.", a, a, a-1, 2*a-1, 2*a-1, 2*b-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "equalizer_affine_mod":
		n, a := limit(4, 30), limit(2, 8)
		ans := gcd(a-1, n)
		question := fmt.Sprintf("Sobre o conjunto dos resíduos módulo %d defina f(x)=x e g(x)=%d x módulo %d. Quantos elementos há no igualador de f e g na categoria dos conjuntos?", n, a, n)
		ex := fmt.Sprintf("O igualador é o conjunto das soluções de x igual a %d x módulo %d, equivalentemente (%d menos 1) x igual a 0 módulo %d. O número de soluções é o máximo divisor comum de %d e %d, que é %d.", a, n, a, n, a-1, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "equalizer_mono_count":
		a := limit(2, 5)
		b := a + limit(1, 6)
		ans := falling(b, a)
		question := fmt.Sprintf("Na categoria dos conjuntos finitos um igualador é um monomorfismo. Quantos monomorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", a, b)
		ex := fmt.Sprintf("Monomorfismos em conjuntos são injeções. Escolhendo imagens distintas para os %d elementos do domínio a partir dos %d elementos do contradomínio obtém-se %d injeções.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "equalizer_scalar_zero_mod":
		n, d := limit(4, 35), limit(1, 6)
		ans := gcd(d, n)
		question := fmt.Sprintf("No conjunto dos resíduos módulo %d, seja f(x)=%d x módulo %d e seja g a aplicação constante nula. Quantos elementos há no igualador de f e g?", n, d, n)
		ex := fmt.Sprintf("O igualador é o conjunto das soluções de %d x igual a 0 módulo %d. Esse conjunto tem máximo divisor comum de %d e %d = %d elementos.", d, n, d, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "d": d})
	case "coequalizer_coset_count":
		n, d := limit(4, 35), limit(1, 8)
		ans := gcd(d, n)
		question := fmt.Sprintf("Na categoria dos conjuntos, considere as aplicações f e g de um conjunto de um elemento para os resíduos módulo %d com f do ponto igual a 0 e g do ponto igual a %d. Quantos elementos tem o coigualador de f e g?", n, d)
		ex := fmt.Sprintf("O coigualador identifica 0 com %d no grupo cíclico de ordem %d. A relação de equivalência gerada por esse par é a partição em classes laterais do subgrupo gerado por %d, que tem índice igual ao máximo divisor comum de %d e %d = %d.", d, n, d, d, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "d": d})
	case "coequalizer_epi_count":
		k := limit(2, 5)
		n := k + limit(0, 3)
		ans := countSurjections(n, k)
		question := fmt.Sprintf("Na categoria dos conjuntos, um coigualador é um epimorfismo. Quantos epimorfismos vão de um conjunto de %d elementos para um conjunto de %d elementos?", n, k)
		ex := fmt.Sprintf("Epimorfismos em conjuntos são sobrejeções. Contar funções de um conjunto de %d elementos sobre um conjunto de %d elementos por inclusão-exclusão dá %d.", n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "coequalizer_path_components":
		n := limit(3, 30)
		k := limit(1, n-1)
		ans := n - k
		question := fmt.Sprintf("Na categoria dos conjuntos, sejam f e g aplicações do conjunto com %d elementos indexados de 0 a %d nos resíduos módulo %d dadas por f(i)=i e g(i)=i+1, onde %d é menor que %d. Quantos elementos tem o coigualador de f e g?", k, k-1, n, k, n)
		ex := fmt.Sprintf("O coigualador identifica i com i+1 para cada um dos %d índices, formando uma classe a partir dos %d elementos de 0 a %d. Os %d elementos restantes permanecem como classes unitárias, então o número de classes é 1 mais %d = %d.", k, k+1, k, n-k-1, n-k-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "pullback_fiber_product":
		c, p, q := limit(2, 7), limit(1, 5), limit(1, 5)
		ans := c * p * q
		question := fmt.Sprintf("Na categoria dos conjuntos, duas aplicações em um conjunto de %d elementos têm fibras de tamanho %d e %d sobre cada ponto da base. Quantos elementos tem o pullback delas?", c, p, q)
		ex := fmt.Sprintf("Sobre cada um dos %d pontos da base, o pullback é o produto de uma fibra de %d elementos e uma fibra de %d elementos, dando %d vezes %d = %d pares. Somando sobre a base, obtém-se %d vezes %d vezes %d = %d elementos.", c, p, q, p, q, p*q, c, p, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "pullback_poset_pairs":
		n := limit(2, 15)
		c := limit(1, n)
		ans := 2*(n-c) + 1
		question := fmt.Sprintf("Seja C a categoria fina de uma cadeia com %d objetos numerados de 1 a %d. Quantos pares ordenados de objetos têm pullback categórico igual ao %d-ésimo objeto?", n, n, c)
		ex := fmt.Sprintf("Em uma categoria fina, o pullback é o ínfimo, que em uma cadeia é o mínimo. Pares ordenados com mínimo %d têm ambas as entradas pelo menos %d e não ambas estritamente maiores. A contagem é %d ao quadrado menos %d ao quadrado = %d.", c, c, n-c+1, n-c, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "c": c})
	case "pullback_injection_fiber":
		m := limit(2, 8)
		y := limit(1, m)
		f := limit(1, 4)
		ans := f * y
		question := fmt.Sprintf("Na categoria dos conjuntos, uma aplicação f de X para Z tem todas as fibras de tamanho %d sobre um conjunto Z com %d elementos e Y é um subconjunto de %d elementos de Z. Quantos elementos tem o pullback de f ao longo da inclusão de Y em Z?", f, m, y)
		ex := fmt.Sprintf("O pullback de f ao longo da inclusão é a pré-imagem de Y em X. Há %d pontos da base em Y e cada um tem uma fibra de tamanho %d, então o pullback tem %d vezes %d = %d elementos.", y, f, y, f, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "y": y, "f": f})
	case "pushout_inclusions_union":
		a, b := limit(2, 10), limit(2, 10)
		c := limit(1, a)
		if b < c {
			c = b
		}
		ans := a + b - c
		question := fmt.Sprintf("Na categoria dos conjuntos, as inclusões de um conjunto de %d elementos e de um conjunto de %d elementos em um conjunto comum se sobrepõem em %d elementos. Quantos elementos tem o pushout delas?", a, b, c)
		ex := fmt.Sprintf("O pushout é a união dos dois conjuntos com a parte compartilhada identificada. A inclusão-exclusão dá %d mais %d menos %d = %d elementos.", a, b, c, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b, "c": c})
	case "pushout_poset_pairs":
		n := limit(2, 15)
		c := limit(1, n)
		ans := 2*c - 1
		question := fmt.Sprintf("Seja C a categoria fina de uma cadeia com %d objetos numerados de 1 a %d. Quantos pares ordenados de objetos têm pushout categórico igual ao %d-ésimo objeto?", n, n, c)
		ex := fmt.Sprintf("Em uma categoria fina, o pushout é o supremo, que em uma cadeia é o máximo. Pares ordenados com máximo %d têm ambas as entradas no máximo %d e não ambas estritamente menores. A contagem é %d ao quadrado menos %d ao quadrado = %d.", c, c, c, c-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "c": c})
	case "pushout_surj_inj":
		x := limit(2, 8)
		z := x + limit(1, 5)
		y := z + limit(0, 5)
		ans := x + y - z
		for ans == x || ans == z || ans == y {
			y = z + limit(0, 5)
			ans = x + y - z
		}
		question := fmt.Sprintf("Na categoria dos conjuntos, seja f de Z para X uma sobrejeção com Z tendo %d elementos e X tendo %d elementos, e seja g de Z para Y uma injeção com Y tendo %d elementos. Quantos elementos tem o pushout de f e g?", z, x, y)
		ex := fmt.Sprintf("O pushout cola %d elementos de Y às suas imagens em X e colapsa as classes de fibras de f. Todo elemento de X permanece e os %d elementos de Y fora da imagem de g permanecem, dando %d mais %d menos %d = %d elementos.", y, y-z, x, y, z, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"z": z, "x": x, "y": y})
	case "cone_discrete_apex":
		n, a, k := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(k, a*n)
		question := fmt.Sprintf("Na categoria dos conjuntos, considere um diagrama discreto de %d conjuntos, cada um de cardinalidade %d. Quantos cones de um vértice de %d elementos para esse diagrama existem?", n, k, a)
		ex := fmt.Sprintf("Um cone é uma família de aplicações do vértice para cada um dos %d conjuntos do diagrama. Cada aplicação tem %d para as %d escolhas, e as %d escolhas são independentes, dando %d para as %d = %d cones.", n, k, a, n, k, a*n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "k": k})
	case "cone_cospan_apex":
		c, p, q := limit(2, 7), limit(1, 5), limit(1, 5)
		ans := c * p * q
		question := fmt.Sprintf("Na categoria dos conjuntos, considere um cospan de duas aplicações em uma base de %d elementos onde as fibras de ambas as aplicações sobre cada ponto da base têm tamanhos %d e %d. Quantos cones de um vértice unitário para esse cospan existem?", c, p, q)
		ex := fmt.Sprintf("Um cone de um vértice unitário escolhe um par de elementos com a mesma imagem na base. Sobre cada um dos %d pontos da base há %d vezes %d = %d tais pares, dando %d vezes %d vezes %d = %d cones.", c, p, q, p*q, c, p, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "limit_discrete_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("Na categoria dos conjuntos, qual é a cardinalidade do limite de um diagrama discreto consistindo de %d conjuntos, cada um de cardinalidade %d?", n, k)
		ex := fmt.Sprintf("O limite de um diagrama discreto de conjuntos é o seu produto. Escolher um dos %d elementos de cada um dos %d conjuntos dá %d para as %d = %d elementos.", k, n, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "colimit_discrete_apex":
		n, k, a := limit(2, 4), limit(2, 4), limit(2, 5)
		ans := ipow(a, k*n)
		question := fmt.Sprintf("Na categoria dos conjuntos, considere um diagrama discreto de %d conjuntos, cada um de cardinalidade %d. Quantos cocones desse diagrama para um vértice de %d elementos existem?", n, k, a)
		ex := fmt.Sprintf("Um cocone é uma família de aplicações de cada um dos %d conjuntos do diagrama para o vértice. Cada aplicação tem %d para as %d escolhas, e as %d escolhas são independentes, dando %d para as %d = %d cocones.", n, a, k, n, a, k*n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "a": a})
	case "colimit_span_pushout":
		x := limit(2, 8)
		z := x + limit(1, 5)
		y := z + limit(0, 5)
		ans := x + y - z
		question := fmt.Sprintf("Na categoria dos conjuntos, considere um span X de Z para Y onde a aplicação de Z para X é uma sobrejeção com X tendo %d elementos e Z tendo %d elementos, e a aplicação de Z para Y é uma injeção com Y tendo %d elementos. Quantos elementos tem o colimite desse span?", x, z, y)
		ex := fmt.Sprintf("O colimite é o pushout. Os %d elementos de Y na imagem da injeção são identificados com as %d fibras da sobrejeção, enquanto os %d elementos de X permanecem e os %d elementos de Y fora da imagem permanecem. A contagem é %d mais %d menos %d = %d.", y, x, x, y-z, x, y, z, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"z": z, "x": x, "y": y})
	case "colimit_discrete_card":
		n, k := limit(2, 15), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("Na categoria dos conjuntos, qual é a cardinalidade do colimite de um diagrama discreto consistindo de %d conjuntos, cada um de cardinalidade %d?", n, k)
		ex := fmt.Sprintf("O colimite de um diagrama discreto de conjuntos é o seu coproduto, que é a união disjunta. Os %d conjuntos, cada um de tamanho %d, contribuem com %d vezes %d = %d elementos.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "preserves_product_image":
		a, b := limit(2, 6), limit(2, 6)
		p, q := limit(2, 6), limit(2, 6)
		ans := p * q
		question := fmt.Sprintf("Um funtor que preserva produtos F de conjuntos para conjuntos envia um conjunto A de %d elementos para um conjunto de %d elementos e um conjunto B de %d elementos para um conjunto de %d elementos. Quantos elementos tem F(A vezes B)?", a, p, b, q)
		ex := fmt.Sprintf("A preservação do produto dá uma bijeção F(A vezes B) com F(A) vezes F(B). A imagem, portanto, tem %d vezes %d = %d elementos.", p, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b, "p": p, "q": q})
	case "preserves_power_image":
		n, k, m := limit(2, 6), limit(2, 5), limit(2, 6)
		ans := ipow(m, n)
		question := fmt.Sprintf("Um funtor que preserva limites F de conjuntos para conjuntos envia um conjunto de %d elementos para um conjunto de %d elementos. Ele preserva o produto de %d cópias de um conjunto de %d elementos. Quantos elementos tem a imagem desse produto?", k, m, n, k)
		ex := fmt.Sprintf("O produto de %d cópias de um conjunto de %d elementos tem %d elevado a %d elementos. A preservação desse produto faz com que sua imagem seja o produto de %d cópias de um conjunto com %d elementos, que tem %d elevado a %d = %d elementos.", n, k, k, n, n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "preserves_pullback_image":
		c, p, q := limit(2, 5), limit(1, 4), limit(1, 4)
		size := c * p * q
		ans := size * size
		question := fmt.Sprintf("O funtor F que envia um conjunto X para X vezes X preserva limites. Um pullback P de dois mapas sobre uma base de %d elementos tem fibras de tamanhos %d e %d sobre cada ponto da base. Quantos elementos F(P) tem?", c, p, q)
		ex := fmt.Sprintf("O pullback tem %d vezes %d vezes %d = %d elementos. Aplicando F obtemos P vezes P com %d ao quadrado = %d elementos.", c, p, q, size, size, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "adjunction_hom_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Em uma adjunção, os hom-conjuntos satisfazem uma bijeção natural entre Hom(F(A),Y) e Hom(A,G(Y)). Na categoria dos conjuntos finitos, F(A) é um conjunto de %d elementos e Y é um conjunto de %d elementos. Quantos morfismos há em Hom(F(A),Y)?", n, m)
		ex := fmt.Sprintf("Um morfismo em Hom(F(A),Y) é uma função do conjunto F(A) de %d elementos para o conjunto Y de %d elementos. Cada elemento do domínio escolhe uma entre %d imagens, dando %d elevado a %d = %d morfismos.", n, m, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "adjunction_exp_hom_count":
		a, x, y := limit(1, 4), limit(1, 4), limit(2, 5)
		ans := ipow(y, a*x)
		question := fmt.Sprintf("Na categoria dos conjuntos, o funtor produto que envia X para A vezes X é adjunto à esquerda do funtor que envia Y para o conjunto das funções de A para Y. Se A tem %d elementos, X tem %d elementos e Y tem %d elementos, quantos morfismos existem de X para o funtor aplicado a Y?", a, x, y)
		ex := fmt.Sprintf("O funtor aplicado a Y é o conjunto das funções de A para Y, que tem %d elevado a %d = %d elementos. Uma função do conjunto X de %d elementos nesse conjunto tem %d escolhas por elemento, dando %d elevado a %d = %d morfismos.", y, a, ipow(y, a), x, ipow(y, a), ipow(y, a), x, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "x": x, "y": y})
	case "adjunction_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Um funtor F da categoria discreta sobre %d objetos para a categoria discreta sobre %d objetos tem adjunto à direita exatamente quando é uma bijeção. Quantos funtores da categoria discreta com %d objetos para a categoria discreta com %d objetos têm adjunto à direita?", n, m, n, m)
		ex := fmt.Sprintf("Em categorias discretas, a condição de hom-conjuntos da adjunção força uma bijeção sobre os objetos, e toda bijeção tem uma inversa que é seu adjunto à direita. Com %d e %d objetos, a contagem é %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "unit_target_card":
		a, x := limit(1, 4), limit(1, 4)
		ans := ipow(a*x, a)
		question := fmt.Sprintf("Para a adjunção com adjunto à esquerda enviando X para A vezes X e adjunto à direita enviando Y para o conjunto das funções de A para Y, a componente da unidade em X tem como alvo o conjunto das funções de A para A vezes X. Se A tem %d elementos e X tem %d elementos, quantos elementos esse alvo tem?", a, x)
		ex := fmt.Sprintf("O conjunto A vezes X tem %d vezes %d = %d elementos. O conjunto das funções do conjunto A de %d elementos para um conjunto com %d elementos tem %d elevado a %d = %d elementos.", a, x, a*x, a, a*x, a*x, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "x": x})
	case "counit_source_card":
		a, y := limit(1, 4), limit(2, 5)
		ans := a * ipow(y, a)
		question := fmt.Sprintf("Para a adjunção com adjunto à esquerda enviando X para A vezes X e adjunto à direita enviando Y para o conjunto das funções de A para Y, a componente da counidade em Y tem como fonte A vezes o conjunto das funções de A para Y. Se A tem %d elementos e Y tem %d elementos, quantos elementos essa fonte tem?", a, y)
		ex := fmt.Sprintf("O conjunto das funções do conjunto A de %d elementos para o conjunto Y de %d elementos tem %d elevado a %d = %d elementos. Multiplicando pelo conjunto A de %d elementos obtemos %d vezes %d = %d elementos.", a, y, y, a, ipow(y, a), a, a, ipow(y, a), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "y": y})
	case "unit_counit_discrete_adjunction":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Entre categorias discretas sobre %d e %d objetos, uma adjunção é determinada por um funtor que é uma bijeção sobre os objetos, com componentes da unidade e da counidade todas isomorfismos. Quantos pares de funtores adjuntos existem da categoria discreta com %d objetos para a categoria discreta com %d objetos?", n, m, n, m)
		ex := fmt.Sprintf("Cada adjunção é determinada por uma bijeção sobre os objetos e sua inversa é o adjunto à direita. Com %d e %d objetos, há %d pares adjuntos.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "homsets_hom_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("A definição de adjunção por hom-conjuntos usa uma bijeção natural entre Hom(F(A),Y) e Hom(A,G(Y)). Na categoria dos conjuntos finitos, Hom(X,Y) tem tamanho igual ao tamanho do contradomínio elevado ao tamanho do domínio. Se X tem %d elementos e Y tem %d elementos, quantos morfismos há em Hom(X,Y)?", n, m)
		ex := fmt.Sprintf("Um morfismo de X para Y é uma função. Cada um dos %d elementos de X escolhe um dos %d elementos de Y independentemente, dando %d elevado a %d = %d morfismos.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "homsets_nat_trans_count":
		a, b := limit(2, 7), limit(2, 7)
		ans := ipow(a, b)
		question := fmt.Sprintf("Na categoria dos conjuntos, seja A um conjunto de %d elementos e B um conjunto de %d elementos. Quantas transformações naturais vão de Hom(A,-) para Hom(B,-)?", a, b)
		ex := fmt.Sprintf("Pelo lema de Yoneda, transformações naturais de Hom(A,-) para Hom(B,-) correspondem a morfismos de B para A. Uma função do conjunto B de %d elementos para o conjunto A de %d elementos tem %d escolhas por elemento, dando %d elevado a %d = %d transformações.", b, a, a, a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "homsets_distinct_total":
		n, k := limit(2, 10), limit(1, 4)
		ans := n * (n - 1) * k
		question := fmt.Sprintf("Uma categoria finita tem %d objetos e exatamente %d morfismos em cada hom-conjunto entre objetos distintos. Quantos morfismos estão em hom-conjuntos entre objetos distintos no total?", n, k)
		ex := fmt.Sprintf("Há %d vezes %d pares ordenados de objetos distintos e cada hom-conjunto contém %d morfismos. O total é %d vezes %d vezes %d = %d.", n, n-1, k, n, n-1, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "freevec_cardinality":
		qf := pickInt([]int{2, 3, 5, 7})
		n := limit(1, 8)
		ans := ipow(qf, n)
		question := fmt.Sprintf("Seja F o funtor espaço vetorial livre da categoria dos conjuntos para os espaços vetoriais sobre o corpo finito com %d elementos. Se S é um conjunto de %d elementos, quantos elementos o espaço vetorial livre F(S) tem?", qf, n)
		ex := fmt.Sprintf("O espaço vetorial livre sobre um conjunto de %d elementos tem dimensão %d sobre o corpo com %d elementos. Portanto, tem %d elevado a %d = %d elementos.", n, n, qf, qf, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n})
	case "freevec_linear_maps":
		qf := pickInt([]int{2, 3, 5, 7})
		n, m := limit(1, 4), limit(1, 4)
		ans := ipow(qf, m*n)
		question := fmt.Sprintf("Sobre o corpo finito com %d elementos, seja S um conjunto de %d elementos e seja V um espaço vetorial de dimensão %d. Quantas aplicações lineares vão do espaço vetorial livre F(S) para V?", qf, n, m)
		ex := fmt.Sprintf("O espaço vetorial livre tem dimensão %d e V tem %d elevado a %d = %d elementos. Uma aplicação linear é determinada pelas imagens de %d vetores da base, cada um com %d escolhas, dando %d elevado a %d = %d aplicações lineares.", n, qf, m, ipow(qf, m), n, ipow(qf, m), ipow(qf, m), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n, "m": m})
	case "freevec_nonzero_card":
		qf := pickInt([]int{2, 3, 5, 7})
		n := limit(1, 8)
		ans := ipow(qf, n) - 1
		question := fmt.Sprintf("Sobre o corpo finito com %d elementos, quantos elementos não nulos tem o espaço vetorial livre sobre um conjunto de %d elementos?", qf, n)
		ex := fmt.Sprintf("O espaço vetorial livre tem dimensão %d sobre o corpo com %d elementos, então tem %d elevado a %d = %d elementos no total. Removendo o vetor nulo, restam %d elementos não nulos.", n, qf, qf, n, ipow(qf, n), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n})
	case "rapl_product_image":
		n, k, m := limit(2, 6), limit(2, 5), limit(2, 6)
		ans := ipow(m, n)
		question := fmt.Sprintf("Um adjunto à direita R de conjuntos para conjuntos preserva limites. Ele envia um conjunto de %d elementos para um conjunto de %d elementos. Quantos elementos tem a imagem por R de um produto de %d cópias de um conjunto de %d elementos?", k, m, n, k)
		ex := fmt.Sprintf("A preservação de produtos identifica a imagem do produto com o produto de %d cópias de um conjunto com %d elementos. Esse produto tem %d elevado a %d = %d elementos.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "lacc_coproduct_image":
		n, k, m := limit(2, 10), limit(2, 5), limit(2, 6)
		ans := n * m
		question := fmt.Sprintf("Um adjunto à esquerda L de conjuntos para conjuntos preserva colimites. Ele envia um conjunto de %d elementos para um conjunto de %d elementos. Quantos elementos tem a imagem por L de um coproduto de %d cópias de um conjunto de %d elementos?", k, m, n, k)
		ex := fmt.Sprintf("A preservação de coprodutos identifica a imagem do coproduto com o coproduto de %d cópias de um conjunto com %d elementos. Em conjuntos, esse coproduto tem %d vezes %d = %d elementos.", n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "rapl_pullback_image":
		c, p, q := limit(2, 5), limit(1, 4), limit(1, 4)
		size := c * p * q
		ans := size * size
		question := fmt.Sprintf("O funtor que envia um conjunto Y para o conjunto das funções de um conjunto de dois elementos para Y é um adjunto à direita em conjuntos, então preserva limites. Um pullback P de dois mapas sobre uma base de %d elementos tem fibras de tamanhos %d e %d sobre cada ponto da base. Quantos elementos tem o funtor aplicado a P?", c, p, q)
		ex := fmt.Sprintf("O pullback tem %d vezes %d vezes %d = %d elementos. O funtor aplicado a P é o conjunto das funções de um conjunto de dois elementos para P, que tem %d ao quadrado = %d elementos.", c, p, q, size, size, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "kan_lan_colimit_card":
		n, k := limit(2, 12), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e seja F de D para conjuntos que associa um conjunto de %d elementos a cada objeto. A extensão de Kan à esquerda de F ao longo do funtor único de D para a categoria terminal é o colimite de F. Quantos elementos essa extensão de Kan à esquerda tem no objeto único?", n, k)
		ex := fmt.Sprintf("O colimite de um diagrama discreto de %d conjuntos, cada um de tamanho %d, é sua união disjunta, que tem %d vezes %d = %d elementos.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "kan_ran_limit_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e seja F de D para conjuntos que associa um conjunto de %d elementos a cada objeto. A extensão de Kan à direita de F ao longo do funtor único de D para a categoria terminal é o limite de F. Quantos elementos essa extensão de Kan à direita tem no objeto único?", n, k)
		ex := fmt.Sprintf("O limite de um diagrama discreto de %d conjuntos, cada um de tamanho %d, é o seu produto, que tem %d elevado a %d = %d elementos.", n, k, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "kan_nat_trans_count":
		n, k, m := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(m, k*n)
		question := fmt.Sprintf("Seja D a categoria discreta sobre %d objetos e seja F de D para conjuntos que associa a cada objeto um conjunto de %d elementos. Seja G o funtor constante de D para conjuntos com valor um conjunto de %d elementos. Quantas transformações naturais vão de F para G?", n, k, m)
		ex := fmt.Sprintf("Em cada um dos %d objetos uma componente é uma função de um conjunto de %d elementos para um conjunto de %d elementos, dando %d elevado a %d escolhas. A independência resulta em %d elevado a %d = %d transformações naturais.", n, k, m, m, k, ipow(m, k), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "monad_reader_card":
		n, a := limit(2, 8), limit(1, 5)
		ans := ipow(n, a)
		question := fmt.Sprintf("Seja T que envia um conjunto X ao conjunto das funções de um conjunto fixo A de %d elementos para X, a mônada leitora sobre conjuntos. Se X é um conjunto de %d elementos, quantos elementos T(X) tem?", a, n)
		ex := fmt.Sprintf("Um elemento de T(X) é uma função de A para X. Cada um dos %d elementos de A escolhe um dos %d elementos de X, dando %d elevado a %d = %d elementos.", a, n, n, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "monad_reader_square_card":
		n, a := limit(2, 8), limit(1, 4)
		ans := ipow(n, a*a)
		question := fmt.Sprintf("Seja T que envia um conjunto X ao conjunto das funções de um conjunto fixo A de %d elementos para X, a mônada leitora sobre conjuntos. Se X é um conjunto de %d elementos, quantos elementos T(T(X)) tem?", a, n)
		ex := fmt.Sprintf("T(X) tem %d elevado a %d = %d elementos. Aplicando T novamente obtém-se %d elevado a %d = %d elevado a %d = %d elementos.", n, a, ipow(n, a), ipow(n, a), a, ipow(n, a), a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "monad_writer_square_card":
		n, m := limit(1, 8), limit(2, 8)
		ans := n * m * m
		question := fmt.Sprintf("Seja M um monoide com %d elementos e seja T que envia um conjunto X ao produto de X com M, a mônada escritora sobre conjuntos. Se X é um conjunto de %d elementos, quantos elementos T(T(X)) tem?", m, n)
		ex := fmt.Sprintf("T(X) tem %d vezes %d elementos e aplicando T novamente obtém-se %d vezes %d vezes %d = %d elementos.", n, m, n, m, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "kleisli_powerset_homs":
		a, b := limit(1, 5), limit(1, 6)
		ans := ipow(2, a*b)
		question := fmt.Sprintf("Na categoria de Kleisli da mônada das partes covariante sobre conjuntos, um morfismo de Kleisli de A para B é uma função de A para o conjunto das partes de B. Se A tem %d elementos e B tem %d elementos, quantos morfismos de Kleisli vão de A para B?", a, b)
		ex := fmt.Sprintf("O conjunto das partes de B tem 2 elevado a %d = %d elementos. Uma função de A para esse conjunto das partes tem %d elevado a %d = 2 elevado a %d = %d escolhas.", b, ipow(2, b), ipow(2, b), a, a*b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "kleisli_powerset_composable":
		a, b, c := limit(1, 4), limit(1, 4), limit(1, 4)
		ans := ipow(2, b*(a+c))
		question := fmt.Sprintf("Na categoria de Kleisli da mônada das partes covariante sobre conjuntos, sejam A, B e C com %d, %d e %d elementos. Quantos pares composáveis de morfismos de Kleisli consistem em um morfismo de A para B seguido de um morfismo de B para C?", a, b, c)
		ex := fmt.Sprintf("Os morfismos de Kleisli de A para B são 2 elevado a %d = %d e os de B para C são 2 elevado a %d = %d. Qualquer par é composável, dando %d vezes %d = 2 elevado a %d = %d pares.", a*b, ipow(2, a*b), b*c, ipow(2, b*c), ipow(2, a*b), ipow(2, b*c), b*(a+c), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b, "c": c})
	case "kleisli_reader_homs":
		x, a, y := limit(1, 4), limit(1, 4), limit(1, 4)
		ans := ipow(y, x*a)
		question := fmt.Sprintf("Na categoria de Kleisli da mônada leitora que envia Y ao conjunto das funções de A para Y, um morfismo de Kleisli de X para Y é uma função de X para o conjunto das funções de A para Y. Se X tem %d elementos, A tem %d elementos e Y tem %d elementos, quantos morfismos de Kleisli vão de X para Y?", x, a, y)
		ex := fmt.Sprintf("O conjunto das funções de A para Y tem %d elevado a %d = %d elementos. Uma função do conjunto X de %d elementos nele tem %d elevado a %d escolhas, dando %d elevado a %d vezes %d = %d morfismos.", y, a, ipow(y, a), x, ipow(y, a), x, y, x, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"x": x, "a": a, "y": y})
	case "em_free_powerset_card":
		n := limit(2, 16)
		ans := ipow(2, n)
		question := fmt.Sprintf("Na categoria de Eilenberg-Moore da mônada das partes covariante sobre conjuntos, a álgebra livre sobre um conjunto de %d elementos é o conjunto das partes desse conjunto com a união. Quantos elementos essa álgebra livre tem?", n)
		ex := fmt.Sprintf("O conjunto das partes de um conjunto de %d elementos tem 2 elevado a %d = %d elementos. Esses subconjuntos com a união formam a álgebra livre de Eilenberg-Moore.", n, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "em_free_reader_card":
		n, a := limit(2, 8), limit(1, 5)
		ans := ipow(n, a)
		question := fmt.Sprintf("Na categoria de Eilenberg-Moore da mônada leitora que envia um conjunto X ao conjunto das funções de A para X, a álgebra livre sobre um conjunto X de %d elementos é o conjunto das funções de A para X. Se A tem %d elementos, quantos elementos essa álgebra livre tem?", n, a)
		ex := fmt.Sprintf("Uma função do conjunto A de %d elementos para o conjunto X de %d elementos é determinada escolhendo um dos %d valores em cada uma das %d entradas, dando %d elevado a %d = %d elementos.", a, n, n, a, n, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "em_algebra_hom_count":
		a, b := limit(1, 6), limit(1, 7)
		ans := ipow(2, a*b)
		question := fmt.Sprintf("Na categoria de Eilenberg-Moore da mônada das partes covariante sobre conjuntos, quantos homomorfismos de álgebra vão da álgebra livre sobre um conjunto de %d elementos para a álgebra livre sobre um conjunto de %d elementos?", a, b)
		ex := fmt.Sprintf("Os homomorfismos de álgebra entre álgebras livres de Eilenberg-Moore correspondem a funções do conjunto gerador de %d elementos para o conjunto das partes do conjunto de %d elementos. Esse conjunto das partes tem 2 elevado a %d = %d elementos, então há %d elevado a %d = 2 elevado a %d = %d homomorfismos.", a, b, b, ipow(2, b), ipow(2, b), a, a*b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "abelian_biproduct_card":
		qf := pickInt([]int{2, 3})
		n, k := limit(2, 5), limit(1, 4)
		ans := ipow(qf, n*k)
		question := fmt.Sprintf("Sobre o corpo finito com %d elementos, um funtor aditivo preserva biprodutos finitos. Quantos elementos tem a soma direta de %d cópias de um espaço vetorial de dimensão %d?", qf, n, k)
		ex := fmt.Sprintf("A soma direta tem dimensão %d vezes %d = %d sobre o corpo com %d elementos. Portanto tem %d elevado a %d = %d elementos.", n, k, n*k, qf, qf, n*k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n, "k": k})
	case "abelian_kernel_card":
		qf := pickInt([]int{2, 3})
		n, m := limit(2, 6), limit(2, 6)
		r := limit(1, minInt(n, m))
		ans := ipow(qf, n-r)
		question := fmt.Sprintf("Sobre o corpo finito com %d elementos, uma aplicação linear de um espaço vetorial de dimensão %d para um espaço vetorial de dimensão %d tem posto %d. Quantos elementos tem o seu núcleo?", qf, n, m, r)
		ex := fmt.Sprintf("Pelo teorema do núcleo e da imagem, o núcleo tem dimensão %d menos %d = %d. Sobre o corpo com %d elementos, um espaço vetorial dessa dimensão tem %d elevado a %d = %d elementos.", n, r, n-r, qf, qf, n-r, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n, "m": m, "r": r})
	case "abelian_pullback_card":
		qf := pickInt([]int{2, 3})
		v := limit(3, 6)
		w := limit(1, v-1)
		u := limit(1, 5)
		ans := ipow(qf, u+v-w)
		question := fmt.Sprintf("Sobre o corpo finito com %d elementos, seja f de V para W uma aplicação linear sobrejetora com dim V=%d e dim W=%d e seja g de U para W uma aplicação linear com dim U=%d. Quantos elementos tem o pullback de f e g na categoria dos espaços vetoriais?", qf, v, w, u)
		ex := fmt.Sprintf("O núcleo de f tem dimensão %d menos %d = %d. Para cada um dos %d elevado a %d elementos de U há %d elevado a %d pré-imagens em V, então o pullback tem dimensão %d mais %d = %d e %d elevado a %d = %d elementos.", v, w, v-w, qf, u, qf, v-w, u, v-w, u+v-w, qf, u+v-w, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "v": v, "w": w, "u": u})
	}
	return mk(kind, kp, "Família de teoria das categorias desconhecida", 0, "Nenhuma família foi selecionada.", nil)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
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

func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func phi(n int) int {
	count := 0
	for i := 1; i <= n; i++ {
		if gcd(i, n) == 1 {
			count++
		}
	}
	return count
}

func stirling2(n, k int) int {
	if k == 0 {
		if n == 0 {
			return 1
		}
		return 0
	}
	if n == 0 || k > n {
		return 0
	}
	prev := make([]int, k+1)
	prev[0] = 1
	for i := 1; i <= n; i++ {
		next := make([]int, k+1)
		for j := 1; j <= k && j <= i; j++ {
			next[j] = prev[j-1] + j*prev[j]
		}
		prev = next
	}
	return prev[k]
}

func countSurjections(n, k int) int {
	if k < 0 || n < k {
		return 0
	}
	return fact(k) * stirling2(n, k)
}

func mk(kind string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"answer": strconv.Itoa(answer),
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}
