# Estruturas o-minimais

Subconjuntos definíveis arbitrários de $\mathbb{R}$ podem ser extremamente patológicos quando $\mathbb{Z}$ é definível — como ocorre em $(\mathbb{R}, +, \cdot, \sin)$, em que $\sin(\pi x) = 0$ codifica os inteiros e toda a complexidade aritmética. A **o-minimalidade** ("minimalidade de ordem") isola expansões domesticadas de ordens lineares densas nas quais *todo* subconjunto da reta definível parametricamente é simplesmente uma união finita de pontos e intervalos abertos. Esse único axioma unidimensional força uma notável domesticidade geométrica em dimensões superiores, incluindo o Teorema da Monotonicidade e a decomposição finita em células, unificando a geometria algébrica real com expansões analíticas reais e exponenciais.

## Axioma o-minimal e conjuntos definíveis unidimensionais

Seja $\mathcal{M} = (M, <, \dots)$ uma estrutura linearmente ordenada densa sem extremos (possivelmente com funções e relações adicionais). $\mathcal{M}$ é **o-minimal** se todo subconjunto $X \subseteq M$ definível por uma fórmula de primeira ordem $\varphi(x, \bar{b})$ com parâmetros $\bar{b} \in M^k$ for uma união finita de pontos isolados $\{a\}$ e intervalos abertos $(c, d)$ (onde $c \in M \cup \{-\infty\}$ e $d \in M \cup \{+\infty\}$). Por exemplo, o corpo real ordenado $(\mathbb{R}, +, \cdot, <)$ é o-minimal pela eliminação de quantificadores de Tarski-Seidenberg, pois toda inequação polinomial de uma variável $p(x) > 0$ vale em finitos intervalos separados pelas raízes de $p$.

## Teorema da monotonicidade e decomposição em células em $M^n$

A o-minimalidade em dimensão 1 propaga-se para todas as dimensões finitas $M^n$. O **Teorema da Monotonicidade** afirma que, para qualquer função definível $f \colon (a, b) \to M$ em uma estrutura o-minimal, existem finitos pontos de divisão $a = c_0 < c_1 < \dots < c_m < c_{m+1} = b$ tais que, em cada subintervalo aberto $(c_i, c_{i+1})$, $f$ é contínua e é constante, estritamente crescente ou estritamente decrescente. Em $\mathbb{R}^n$, o **Teorema da Decomposição em Células** particiona todo conjunto definível $X \subseteq M^n$ em finitas **células** definíveis (construídas indutivamente como gráficos de funções definíveis contínuas ou faixas abertas entre duas dessas funções), cada uma homeomorfa a um cubo aberto $(0, 1)^d$ para algum $0 \le d \le n$.

## Característica de Euler, finitude uniforme e o teorema de Wilkie

Como todo conjunto definível se decompõe em finitas células, as estruturas o-minimais gozam de **finitude uniforme**: para qualquer família definível $\{X_{\bar{b}}\}_{\bar{b} \in M^k}$ de subconjuntos de $M$, existe um único inteiro finito $N$ que limita o número de componentes conexas (e cardinalidades finitas) para todos os parâmetros $\bar{b}$. Além disso, atribuir $(-1)^d$ a cada célula $d$-dimensional produz uma **característica de Euler o-minimal** aditiva bem definida $\chi(X) = \sum_{d=0}^n (-1)^d c_d$, invariante sob bijeções definíveis. De forma profunda, Alex Wilkie provou que $(\mathbb{R}, +, \cdot, <, \exp)$ também é o-minimal, estendendo a geometria domesticada muito além dos polinômios.

## Definição

Seja $\mathcal{M} = (M, <, \dots)$ uma estrutura que expande uma ordem linear densa sem extremos.
1. $\mathcal{M}$ é **o-minimal** se, e somente se, todo subconjunto $X \subseteq M$ definível com parâmetros de $M$ é uma união finita de pontos e intervalos abertos $(a, b)$ com $a, b \in M \cup \{-\infty, +\infty\}$.
2. Uma **0-célula** em $M^1$ é um ponto isolado $\{a\}$ e uma **1-célula** é um intervalo aberto $(a, b)$. Indutivamente, sobre uma célula $C \subseteq M^n$, uma célula em $M^{n+1}$ é ou o gráfico $\Gamma(f) = \{(\bar{x}, f(\bar{x})) : \bar{x} \in C\}$ de uma função definível contínua $f \colon C \to M$, ou uma faixa aberta $(f, g)_C = \{(\bar{x}, y) : \bar{x} \in C,\ f(\bar{x}) < y < g(\bar{x})\}$ em que $f, g$ são funções definíveis contínuas (ou $\pm\infty$) com $f < g$ em $C$.

## Teorema

**Finitude da fronteira e fechamento sob operações booleanas.** Seja $\mathcal{M} = (M, <, \dots)$ o-minimal.
1. Um subconjunto definível $X \subseteq M$ tem fronteira finita $\partial X = \overline{X} \setminus \operatorname{int}(X)$.
2. Se $X \subseteq M$ é definível e infinito, então $X$ contém um intervalo aberto não vazio; em particular, nenhum conjunto discreto infinito (como $\mathbb{Z}$ em $\mathbb{R}$) é definível em $\mathcal{M}$.

## Demonstração

Escreva $X = \bigcup_{i=1}^r I_i \cup \{p_1, \dots, p_s\}$ como uma união finita de intervalos abertos não vazios dois a dois disjuntos $I_i = (a_i, b_i)$ e pontos isolados $p_j$ que não estão no fecho de nenhum $I_i$ (fundindo intervalos sobrepostos ou adjacentes, se necessário). Para cada intervalo aberto $I_i = (a_i, b_i)$, seu interior é $I_i$ e seu fecho na topologia da ordem está contido em $[a_i, b_i]$, logo $\partial I_i \subseteq \{a_i, b_i\} \cap M$ tem no máximo 2 elementos. Cada ponto isolado $\{p_j\}$ é fechado com interior vazio (pois $<$ é densa), então $\partial\{p_j\} = \{p_j\}$. Como a fronteira de uma união finita está contida na união das fronteiras,
$$\partial X \subseteq \{p_1, \dots, p_s\} \cup \bigcup_{i=1}^r (\{a_i, b_i\} \cap M),$$
que tem no máximo $s + 2r < \infty$ elementos. Para (2), se $X$ é infinito, ele não pode consistir apenas de finitos pontos $\{p_1, \dots, p_s\}$, então ao menos um intervalo aberto não vazio $(a_1, b_1)$ deve aparecer em sua decomposição; portanto $X$ não pode ser discreto, pois todo ponto de $(a_1, b_1)$ é ponto de acumulação de $X$ pela densidade.

## Exemplo resolvido

Na estrutura o-minimal $(\mathbb{R}, +, \cdot, <)$, considere um polinômio $p(x)$ de grau $d$ com $d = 5$ raízes reais distintas $r_1 < r_2 < r_3 < r_4 < r_5$. As raízes particionam $\mathbb{R}$ em $d = 5$ células zero-dimensionais $\{r_i\}$ e $d + 1 = 6$ 1-células abertas $(-\infty, r_1), (r_1, r_2), \dots, (r_5, +\infty)$. A característica de Euler de $\mathbb{R}$ a partir dessa decomposição é $\chi(\mathbb{R}) = 5 \cdot (-1)^0 + 6 \cdot (-1)^1 = 5 - 6 = -1$, coincidindo com o único intervalo aberto $(-\infty, +\infty)$ ($\chi = (-1)^1 = -1$). No quadrado fechado $[0, 1]^2 \subset \mathbb{R}^2$, uma decomposição em células padrão usa 4 vértices (0-células), 4 arestas abertas (1-células) e 1 interior aberto (2-célula), resultando em $\chi([0, 1]^2) = 4 - 4 + 1 = 1$.

## Contraexemplo

A estrutura $(\mathbb{R}, +, \cdot, <, \sin)$ **não** é o-minimal. A fórmula $\varphi(x) \equiv (\sin(x) = 0)$ define o conjunto $\pi\mathbb{Z} = \{k\pi : k \in \mathbb{Z}\}$, que é um subconjunto discreto infinito de $\mathbb{R}$ que não contém nenhum intervalo aberto e, portanto, não pode ser expresso como união finita de pontos e intervalos abertos. De modo semelhante, $(\mathbb{Q}, +, \cdot, <)$ não é o-minimal: Julia Robinson provou que $\mathbb{Z}$ é definível em primeira ordem em $(\mathbb{Q}, +, \cdot)$, violando a o-minimalidade (embora $(\mathbb{Q}, <)$ sozinho *seja* o-minimal).

### Erro comum

Os estudantes frequentemente supõem que, se uma estrutura $\mathcal{M}$ é o-minimal, então todo *reduzido* falha ou toda *expansão* permanece o-minimal. Na verdade, todo reduzido de uma estrutura o-minimal que contém $<$ permanece o-minimal (menos fórmulas significam menos conjuntos definíveis), enquanto acrescentar até mesmo uma função periódica como $\sin(x)$ destrói imediatamente a o-minimalidade.

## Conceitos relacionados

Esta aula baseia-se em Eliminação de quantificadores e no Axioma da completude.
