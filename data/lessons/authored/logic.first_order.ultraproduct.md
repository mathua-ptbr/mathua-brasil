# Ultraprodutos e o teorema de Łoś

Dada uma família indexada de $\mathcal{L}$-estruturas $\{\mathcal{M}_i : i \in I\}$, o produto cartesiano comum $\prod_{i \in I} \mathcal{M}_i$ raramente preserva disjunções ou negações: um produto de corpos $\mathbb{F}_p \times \mathbb{F}_q$ tem divisores de zero e deixa de ser um corpo. Um **ultraproduto** corrige isso tomando um quociente do produto módulo um **ultrafiltro** $\mathcal{U}$ sobre $I$, que age como um sistema de votação decisivo declarando cada subconjunto de índices como "grande" ($\in \mathcal{U}$) ou "pequeno" ($\notin \mathcal{U}$). O teorema de Łoś mostra que uma sentença de primeira ordem vale no ultraproduto se e somente se o conjunto de coordenadas em que ela vale é grande, produzindo uma prova puramente algébrica da Compacidade e construções concretas dos números hiper-reais.

## Filtros, ultrafiltros e votação em índices finitos

Um **filtro** $\mathcal{F}$ sobre um conjunto não vazio de índices $I$ é uma família de subconjuntos de $I$ tal que $I \in \mathcal{F}$, $\emptyset \notin \mathcal{F}$, $\mathcal{F}$ é fechado sob interseções finitas ($A, B \in \mathcal{F} \implies A \cap B \in \mathcal{F}$) e $\mathcal{F}$ é fechado para cima ($A \in \mathcal{F}$ e $A \subseteq B \implies B \in \mathcal{F}$). Um filtro $\mathcal{U}$ é um **ultrafiltro** se, para todo $A \subseteq I$, exatamente um entre $A$ e $I \setminus A$ pertence a $\mathcal{U}$. Sobre um conjunto finito $I$ de tamanho $m$, todo ultrafiltro é **principal** ($\mathcal{U}_i = \{A \subseteq I : i \in A\}$ para um único $i \in I$), contendo exatamente $2^{m-1}$ subconjuntos; sobre um conjunto infinito $I$, o lema de Zorn estende o filtro cofinito (de Fréchet) a um ultrafiltro **não principal** que não contém nenhum conjunto finito.

## Produtos reduzidos e estruturas quociente de ultraproduto

Dadas estruturas $\{\mathcal{M}_i : i \in I\}$ e um ultrafiltro $\mathcal{U}$ sobre $I$, defina uma relação de equivalência $\sim_{\mathcal{U}}$ sobre $\prod_{i \in I} M_i$ por
$$f \sim_{\mathcal{U}} g \iff \{i \in I : f(i) = g(i)\} \in \mathcal{U}.$$
O **ultraproduto** $\mathcal{M} = \prod_{i \in I} \mathcal{M}_i / \mathcal{U}$ tem domínio $(\prod_{i \in I} M_i)/{\sim_{\mathcal{U}}}$, constantes $c^{\mathcal{M}} = [(c^{\mathcal{M}_i})_{i \in I}]$, funções $f^{\mathcal{M}}([g_1], \dots, [g_n]) = [(f^{\mathcal{M}_i}(g_1(i), \dots, g_n(i)))_{i \in I}]$ e relações $([g_1], \dots, [g_n]) \in R^{\mathcal{M}} \iff \{i \in I : (g_1(i), \dots, g_n(i)) \in R^{\mathcal{M}_i}\} \in \mathcal{U}$. Quando todos os $\mathcal{M}_i = \mathcal{N}$ são idênticos, o resultado é o **ultrapotência** $\mathcal{N}^I / \mathcal{U}$.

## O Teorema Fundamental de Łoś e a compacidade sem sintaxe

O teorema de Łoś estabelece que a verdade no ultraproduto é decidida coordenada a coordenada por $\mathcal{U}$: para toda fórmula $\varphi(x_1, \dots, x_k)$ e elementos $[g_1], \dots, [g_k]$,
$$\prod_{i \in I} \mathcal{M}_i / \mathcal{U} \models \varphi([g_1], \dots, [g_k]) \iff \{i \in I : \mathcal{M}_i \models \varphi(g_1(i), \dots, g_k(i))\} \in \mathcal{U}.$$
Em particular, o mergulho diagonal $a \mapsto [(a)_{i \in I}]$ mergulha elementarmente qualquer estrutura $\mathcal{N}$ em sua ultrapotência $\mathcal{N}^I / \mathcal{U}$. Além disso, tomando $I$ como o conjunto dos subconjuntos finitos de uma teoria finitamente satisfatível $\Gamma$, obtém-se uma prova puramente semântica do Teorema da Compacidade sem mencionar provas formais.

## Definição

Seja $I$ um conjunto não vazio. Um **ultrafiltro** $\mathcal{U} \subseteq \mathcal{P}(I)$ é uma coleção de subconjuntos de $I$ que satisfaz:
1. $\emptyset \notin \mathcal{U}$ e $I \in \mathcal{U}$;
2. $A, B \in \mathcal{U} \implies A \cap B \in \mathcal{U}$;
3. $A \in \mathcal{U}$ e $A \subseteq B \subseteq I \implies B \in \mathcal{U}$;
4. Para todo $A \subseteq I$, ou $A \in \mathcal{U}$ ou $I \setminus A \in \mathcal{U}$.
O **ultraproduto** $\prod_{i \in I} \mathcal{M}_i / \mathcal{U}$ é a estrutura quociente definida por $\sim_{\mathcal{U}}$ acima.

## Teorema

**Teorema de Łoś (Teorema Fundamental dos Ultraprodutos).** Sejam $\{\mathcal{M}_i : i \in I\}$ $\mathcal{L}$-estruturas e $\mathcal{U}$ um ultrafiltro sobre $I$. Para toda $\mathcal{L}$-fórmula $\varphi(x_1, \dots, x_k)$ e tuplas $g_1, \dots, g_k \in \prod_{i \in I} M_i$,
$$\prod_{i \in I} \mathcal{M}_i / \mathcal{U} \models \varphi([g_1], \dots, [g_k]) \iff \bigl\{i \in I : \mathcal{M}_i \models \varphi(g_1(i), \dots, g_k(i))\bigr\} \in \mathcal{U}.$$

## Demonstração

Proceda por indução estrutural sobre $\varphi$. Primeiro, a indução sobre termos mostra $t^{\mathcal{M}}([g_1], \dots, [g_k]) = [(t^{\mathcal{M}_i}(g_1(i), \dots, g_k(i)))_{i \in I}]$, de modo que as fórmulas atômicas de igualdade e de relação valem por definição de $\sim_{\mathcal{U}}$ e $R^{\mathcal{M}}$. Para a negação $\neg\psi$, seja $S = \{i : \mathcal{M}_i \models \psi(\bar{g}(i))\}$; então $\{i : \mathcal{M}_i \models \neg\psi(\bar{g}(i))\} = I \setminus S$, que pertence a $\mathcal{U}$ se e somente se $S \notin \mathcal{U}$ pela dicotomia do ultrafiltro, coincidindo com $\mathcal{M} \not\models \psi([\bar{g}])$ pela hipótese de indução. Para a conjunção $\psi_1 \land \psi_2$, $\{i : \mathcal{M}_i \models (\psi_1 \land \psi_2)(\bar{g}(i))\} = S_1 \cap S_2$, que pertence a $\mathcal{U}$ se e somente se $S_1 \in \mathcal{U}$ e $S_2 \in \mathcal{U}$ pelo fechamento sob interseção e para cima do filtro. Para $\exists y\,\psi(\bar{x}, y)$, se $\mathcal{M} \models \exists y\,\psi([\bar{g}], y)$, escolha $[h] \in M$ testemunhando $\psi([\bar{g}], [h])$; pela hipótese de indução, $A = \{i : \mathcal{M}_i \models \psi(\bar{g}(i), h(i))\} \in \mathcal{U}$, e $A \subseteq B = \{i : \mathcal{M}_i \models \exists y\,\psi(\bar{g}(i), y)\}$ implica $B \in \mathcal{U}$. Reciprocamente, se $B \in \mathcal{U}$, use o Axioma da Escolha para escolher $h(i) \in M_i$ satisfazendo $\psi(\bar{g}(i), h(i))$ para cada $i \in B$ e $h(i) \in M_i$ arbitrário para $i \notin B$; então $B \subseteq \{i : \mathcal{M}_i \models \psi(\bar{g}(i), h(i))\} \in \mathcal{U}$, logo $\mathcal{M} \models \psi([\bar{g}], [h])$ pela hipótese de indução.

## Exemplo resolvido

Seja $I = \{1, 2, 3, 4\}$ com estruturas de tamanhos $|M_1| = 2, |M_2| = 3, |M_3| = 5, |M_4| = 4$. O produto cartesiano bruto tem $2 \cdot 3 \cdot 5 \cdot 4 = 120$ tuplas. Qualquer ultrafiltro sobre o conjunto finito $I$ é principal, digamos $\mathcal{U}_3 = \{A \subseteq I : 3 \in A\}$, que contém $2^{4-1} = 8$ subconjuntos de $I$. Sob $\sim_{\mathcal{U}_3}$, duas tuplas $f, g$ são equivalentes se e somente se $f(3) = g(3)$, de modo que o ultraproduto colapsa isomorficamente a $\mathcal{M}_3$, de tamanho 5! Em contraste, sobre o conjunto infinito de índices $I = \mathbb{N}$ com um ultrafiltro não principal $\mathcal{U}$, o ultraproduto $\prod_{p \text{ primo}} \mathbb{F}_p / \mathcal{U}$ é um corpo de característica 0, pois para todo primo $q$, o conjunto $\{p : \mathbb{F}_p \models q \cdot 1 \neq 0\}$ é cofinito e, portanto, pertence a $\mathcal{U}$.

## Contraexemplo

O teorema de Łoś falha se $\mathcal{U}$ for apenas um filtro próprio em vez de um ultrafiltro. Tome $I = \{1, 2\}$, $\mathcal{M}_1 = \mathcal{M}_2 = (\mathbb{F}_2, +, \cdot, 0, 1)$ e o filtro trivial $\mathcal{F} = \{I\}$. Então $\prod_i \mathcal{M}_i / \mathcal{F} \cong \mathbb{F}_2 \times \mathbb{F}_2$. Ambas as coordenadas satisfazem a sentença de domínio de integridade $\forall x\,\forall y\,(xy = 0 \to (x = 0 \lor y = 0))$, de modo que seu conjunto de verdade é $I \in \mathcal{F}$, mas em $\mathbb{F}_2 \times \mathbb{F}_2$ os elementos $(1, 0)$ e $(0, 1)$ são não nulos com produto $(0, 0)$ — a disjunção não se transfere sem a propriedade de ultrafiltro.

### Erro comum

Os estudantes frequentemente pensam que um ultraproduto sobre um conjunto finito de índices $I$ pode produzir uma estrutura genuinamente nova "média". Como todo ultrafiltro sobre um conjunto finito é principal (se todo singleton estivesse fora de $\mathcal{U}$, sua união finita $I$ também estaria fora de $\mathcal{U}$), um ultraproduto finito é sempre isomorfo a um único fator $\mathcal{M}_{i_0}$.

## Conceitos relacionados

Esta aula se baseia no teorema da Compacidade e no lema de Zorn.
