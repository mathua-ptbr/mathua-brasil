# Intervalos

![Reta numérica com notação de intervalos](svg/number-line-intervals.svg)

## Definição

Um intervalo é um subconjunto da reta real com a propriedade de que, sempre que dois pontos pertencem a ele, todo ponto situado entre eles também pertence a ele. Mais precisamente, um subconjunto \( I \subseteq \mathbb{R} \) é um intervalo se, e somente se, para todo par de pontos \( a, b \in I \) com \( a < b \), o conjunto \( \{x \in \mathbb{R} : a \leq x \leq b\} \) está inteiramente contido em \( I \). Essa propriedade, conhecida como convexidade na reta real, distingue os intervalos de subconjuntos arbitrários de \( \mathbb{R} \), como conjuntos finitos ou uniões de partes desconexas.

Os intervalos estão entre os objetos mais fundamentais da análise matemática. Eles aparecem como domínios de funções, como regiões de integração, como conjuntos nos quais se estudam continuidade e diferenciabilidade e como blocos de construção para descrever subconjuntos mais complexos da reta real.

Os intervalos são classificados conforme seus extremos sejam incluídos ou excluídos e conforme sejam limitados ou se estendam indefinidamente em uma ou em ambas as direções.

## Intervalos limitados

Um intervalo limitado é aquele que está contido em uma porção finita da reta real, isto é, aquele para o qual existem números reais \( a \) e \( b \) com \( a \leq b \) tais que o intervalo é um subconjunto de \( [a, b] \). O intervalo aberto com extremos \( a \) e \( b \) é o conjunto de todos os números reais estritamente entre \( a \) e \( b \), excluindo ambos os extremos. Ele é definido da seguinte forma:
\[
(a, b) = \{x \in \mathbb{R} : a < x < b\}
\]


O intervalo fechado com extremos \( a \) e \( b \) é o conjunto de todos os números reais entre \( a \) e \( b \), incluindo ambos os extremos. Ele é definido da seguinte forma:
\[
[a, b] = \{x \in \mathbb{R} : a \leq x \leq b\}
\]


Os dois intervalos semiabertos com extremos \( a \) e \( b \) incluem um extremo e
excluem o outro. Eles são definidos da seguinte forma:
\[
[a, b) = \{x \in \mathbb{R} : a \leq x < b\}
\]


\[
(a, b] = \{x \in \mathbb{R} : a < x \leq b\}
\]


Um intervalo degenerado é o caso especial \( [a, a] = \\{a\\} \), que contém exatamente um ponto. Ele satisfaz a definição de intervalo de forma vazia, pois não existem dois pontos distintos entre os quais pontos adicionais poderiam ser exigidos.

## Intervalos ilimitados

Um intervalo ilimitado se estende indefinidamente em pelo menos uma direção. Como o infinito não é
um número real, os símbolos \( +\infty \) e \( -\infty \) são usados puramente como convenções
notacionais para indicar que o intervalo não tem limite finito na direção correspondente.
Consequentemente, os extremos \( +\infty \) e \( -\infty \) são sempre excluídos, e
o colchete correspondente é sempre um parêntese. Os quatro intervalos ilimitados são definidos da seguinte forma.
\[
[a, +\infty) = \{x \in \mathbb{R} : x \geq a\}
\]


\[
(a, +\infty) = \{x \in \mathbb{R} : x > a\}
\]


\[
(-\infty, b] = \{x \in \mathbb{R} : x \leq b\}
\]


\[
(-\infty, b) = \{x \in \mathbb{R} : x < b\}
\]


Por fim, a própria reta real é um intervalo, denotado \( (-\infty, +\infty) = \mathbb{R} \), que contém todos os números reais e não tem restrição de qualquer tipo.

## Operações com intervalos

Dados dois intervalos, pode-se formar novos conjuntos combinando-os por meio das operações
conjuntistas usuais de interseção e união. A interseção \( I \cap J \) é o conjunto de todos os pontos que pertencem simultaneamente aos dois intervalos. A interseção de dois intervalos é sempre um intervalo, possivelmente vazio ou degenerado. Considere, por exemplo, \( I = (1, 5) \) e \( J = (3, 7) \). Os valores que pertencem a ambos são precisamente os de \( (3, 5) \).


A terceira linha mostra a interseção \( (3, 5) \), que é a porção compartilhada pelos dois
intervalos.


A união \( I \cup J \) é o conjunto de todos os pontos que pertencem a pelo menos um dos dois
intervalos. Diferentemente da interseção, a união de dois intervalos nem sempre é um intervalo: ela é
um intervalo se, e somente se, os dois intervalos se sobrepõem ou compartilham um extremo. Considere o mesmo
exemplo, \( I = (1, 5) \) e \( J = (3, 7) \). Como os dois intervalos se sobrepõem, sua
união é o intervalo \( (1, 7) \).


A terceira linha mostra a união \( (1, 7) \). Em contrapartida, a união \( (1, 3) \cup (5, 7) \)
não é um intervalo, porque os pontos entre 3 e 5 não pertencem a nenhum dos dois conjuntos.
## Intervalos e vizinhanças

Um conceito intimamente relacionado aos intervalos e central na análise matemática é o de
vizinhança de um ponto. Dado um ponto \( x_0 \in \mathbb{R} \) e um número real
\( \varepsilon > 0 \), o intervalo aberto:

\[
(x_0 - \varepsilon,\\, x_0 + \varepsilon)
\]

é chamado de \( \varepsilon \)-vizinhança de \( x_0 \), ou simplesmente uma vizinhança de
\( x_0 \). Ele consiste em todos os pontos cuja distância a \( x_0 \) é estritamente menor que
\( \varepsilon \), isto é, todos os \( x \) que satisfazem \( |x-x_0| < \varepsilon \),
em que \( |\cdot| \) denota o valor absoluto.


As vizinhanças fornecem a linguagem na qual as definições de limite, continuidade e diferenciabilidade são naturalmente expressas. Uma função \( f \) é contínua em \( x_0 \) se, para toda vizinhança de \( f(x_0) \), existe uma vizinhança de \( x_0 \) cuja imagem por \( f \) está contida na primeira. Essa formulação é equivalente à definição clássica \( \varepsilon \)-\( \delta \) e torna explícito o papel dos intervalos.

Diz-se que um ponto \( x_0 \) é interior a um conjunto \( S \subseteq \mathbb{R} \) se alguma vizinhança de \( x_0 \) está inteiramente contida em \( S \). Todo ponto de um intervalo aberto é interior a ele, o que é uma das razões pelas quais os intervalos abertos desempenham um papel privilegiado na análise. Em contrapartida, os extremos de um intervalo fechado não são pontos interiores: toda
vizinhança de um extremo contém pontos fora do intervalo.

## Comprimento de um intervalo

O comprimento de um intervalo limitado com extremos \( a \) e \( b \) é definido como \( b - a \), independentemente de os extremos serem incluídos ou excluídos. Isto é, os quatro intervalos \( (a, b) \), \( [a, b) \), \( (a, b] \) e \( [a, b] \) têm todos o mesmo comprimento, dado pela seguinte expressão.

\[
\ell(I) = b-a
\]

Isso reflete o fato de que um único ponto não tem extensão: acrescentar ou remover um número finito de pontos de um intervalo não altera seu comprimento. Um intervalo degenerado \( [a, a] \) tem comprimento \( \ell([a,a]) = 0 \), de forma consistente com essa observação. Intervalos ilimitados têm comprimento infinito, no sentido de que, para todo \( M > 0 \), existem pontos no
intervalo cuja distância excede \( M \), de modo que nenhum valor finito pode ser atribuído como seu comprimento.

Essa noção de comprimento é o ponto de partida para a teoria da medida na reta real, que atribui uma noção generalizada de tamanho a subconjuntos arbitrários de \( \mathbb{R} \). A medida de um intervalo \( [a, b] \) coincide com seu comprimento \( b - a \), e a extensão dessa atribuição a conjuntos mais complexos, por meio da noção de medida exterior e mensurabilidade, constitui a base da integral de Lebesgue.

## Caracterização dos intervalos

Diz-se que um subconjunto da reta real é conexo se não puder ser escrito como a união de
dois conjuntos abertos disjuntos não vazios. O teorema a seguir fornece uma caracterização completa
dos intervalos em termos dessa propriedade. Um subconjunto \( S \subseteq \mathbb{R} \) é um intervalo se, e somente se, é conexo.

Esse resultado torna precisa a ideia intuitiva de que um intervalo é uma porção da reta real
sem lacunas. A condição de conexidade exclui conjuntos como \( (1, 2) \cup (3, 4) \),
que deixam de ser intervalos precisamente porque podem ser separados em duas partes abertas disjuntas.


> Os dois intervalos ocupam porções separadas e não sobrepostas da reta real e não podem ser unidos em uma única parte conexa, o que confirma que sua união não é um intervalo.
