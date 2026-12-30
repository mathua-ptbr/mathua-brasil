# Grupos


## Definição

Um grupo é uma das estruturas mais fundamentais da álgebra abstrata. O conceito surge quando se isolam as propriedades essenciais compartilhadas por muitos objetos matemáticos: os números inteiros sob adição, os números reais não nulos sob multiplicação, as simetrias de uma figura geométrica e as matrizes invertíveis de uma dada ordem exibem todos o mesmo padrão abstrato. Em termos formais, um grupo é um conjunto \(G\) junto com uma operação binária \(\cdot : G \times G \to G\) que satisfaz os quatro axiomas a seguir:

+ Fechamento: para todos \(a, b \in G\), o elemento \(a \cdot b\) pertence a \(G\).
+ Associatividade: para todos \(a, b, c \in G\), tem-se \((a \cdot b) \cdot c = a \cdot (b \cdot c)\).
+ Elemento neutro: existe um elemento \(e \in G\) tal que \(a \cdot e = e \cdot a = a\) para todo \(a \in G\).
+ Inversos: para cada \(a \in G\) existe um elemento \(a^{-1} \in G\) tal que \(a \cdot a^{-1} = a^{-1} \cdot a = e\).

Um grupo \((G, \cdot)\) é chamado abeliano, ou comutativo, se além disso \(a \cdot b = b \cdot a\) para todos \(a, b \in G\).

> O elemento neutro e o inverso de cada elemento são únicos. Ambos os fatos decorrem diretamente dos axiomas e são resultados iniciais padrão em qualquer tratamento da teoria de grupos.

## Propriedades

Várias consequências decorrem dos axiomas anteriores. Se \(a \cdot b = a \cdot c\) para certos \(a, b, c \in G\), então multiplicando ambos os lados à esquerda por \(a^{-1}\) obtém-se \(b = c\). Esta é a lei do cancelamento à esquerda. A lei do cancelamento à direita vale por um argumento análogo. Juntas, elas implicam que a equação \(a \cdot x = b\) tem uma única solução \(x = a^{-1} \cdot b\) em \(G\) para quaisquer \(a, b \in G\) dados. O inverso de um produto satisfaz a seguinte identidade:

\[
(a \cdot b)^{-1} = b^{-1} \cdot a^{-1}
\]

Essa inversão de ordem é uma consequência do axioma da associatividade e às vezes é chamada de propriedade "meia-calça-sapato". Para desfazer a operação de primeiro vestir uma meia e depois um sapato, deve-se primeiro tirar o sapato e depois a meia. A ordem de um grupo \(G\), denotada \(|G|\), é a cardinalidade do conjunto subjacente. Um grupo com finitos elementos é chamado de grupo finito; caso contrário, é infinito.

## Hierarquia algébrica

Os grupos são os objetos mais elementares na hierarquia das estruturas algébricas. Um grupo consiste em um conjunto equipado com uma única operação binária que satisfaz fechamento, associatividade, a existência de um elemento neutro e a existência de inversos. Quando uma segunda operação é introduzida e se exige que ela distribua sobre a primeira, a estrutura resultante é um anel.

Impor a condição adicional de que todo elemento não nulo seja invertível sob multiplicação produz então um corpo. As três estruturas formam uma cadeia de rigidez crescente:

- Um grupo carrega uma operação com inversos.
- Um anel carrega duas operações, com inversos garantidos apenas para a adição.
- Um corpo carrega duas operações, com inversos garantidos tanto para a adição quanto para todos os elementos não nulos sob multiplicação.

> Por exemplo, os números inteiros \(\\mathbb{Z}\) formam um anel, mas não um corpo. Os números racionais \(\\mathbb{Q}\) formam um corpo. Ambos estendem a estrutura de grupo ao adicionar uma segunda operação.

## Ordem de um elemento

A ordem de um elemento \(a\) em um grupo \(G\) é o menor inteiro positivo \(n\) tal que \(a^n = e\), onde \(e\) é o elemento neutro e a notação \(a^n\) denota o produto de \(a\) por si mesmo \(n\) vezes. Se tal inteiro não existe, diz-se que o elemento tem ordem infinita. A ordem de \(a\) é denotada por \(\mathrm{ord}(a)\).

Como exemplo, considere o grupo \((\mathbb{Z}/6\mathbb{Z}, +)\). O elemento 2 tem ordem 3, pois \(2+2+2 = 6 \equiv 0 \pmod{6}\) e nem 2 nem \(2+2 = 4\) é congruente a 0. O elemento 1 tem ordem 6, pois é preciso somar 1 a si mesmo seis vezes para obter 0. No grupo \((\mathbb{Z}, +)\) todo elemento não nulo tem ordem infinita, porque nenhuma soma finita de um inteiro não nulo fixo pode ser igual a 0.

> O operador módulo \(a \bmod n\) retorna o resto da divisão de \(a\) por \(n\). Por exemplo, \(7 \bmod 5 = 2\), pois \(7 = 1 \cdot 5 + 2\).

## Exemplos

O conjunto \(\mathbb{Z}\) equipado com a adição usual forma um grupo abeliano. O elemento neutro é 0, e o inverso de um inteiro \(n\) é \(-n\). Este é um grupo infinito e indiscutivelmente o exemplo mais natural de grupo na matemática elementar.

Seja \(n\) um inteiro positivo. O conjunto \(\mathbb{Z}/n\mathbb{Z} = \{0, 1, \ldots, n-1\}\) equipado com a adição módulo \(n\) forma um grupo abeliano finito de ordem \(n\). Por exemplo, em \(\mathbb{Z}/5\mathbb{Z}\) tem-se \(3+4=2\), pois \(7 \equiv 2 \pmod{5}\). O elemento neutro é 0 e o inverso de \(k\) é \(n-k\).


Seja \(F\) um corpo e seja \(n\) um inteiro positivo. O conjunto de todas as matrizes invertíveis \(n \times n\) com entradas em \(F\), denotado \(\mathrm{GL}(n, F)\), forma um grupo sob multiplicação de matrizes. O elemento neutro é a matriz identidade \(I_n\), e o inverso de uma matriz \(A\) é sua matriz inversa \(A^{-1}\). Este grupo não é abeliano para \(n \geq 2\), pois a multiplicação de matrizes não comuta em geral.

Dado um conjunto \(\{1, 2, \ldots, n\}\), uma permutação é uma bijeção desse conjunto nele mesmo. A coleção de todas essas permutações forma um grupo sob composição de funções, denotado \(S_n\) e chamado de grupo simétrico sobre \(n\) elementos. O elemento neutro é a permutação identidade, e o inverso de uma permutação \(\sigma\) é a função inversa \(\sigma^{-1}\). O grupo \(S_n\) tem ordem \(n!\) e é não abeliano para \(n \geq 3\).

Como ilustração concreta, considere \(S_3\), que tem ordem 6. Seja \(\sigma\) a permutação que envia \(1 \mapsto 2\), \(2 \mapsto 3\), \(3 \mapsto 1\), e seja \(\tau\) a permutação que envia \(1 \mapsto 2\), \(2 \mapsto 1\), \(3 \mapsto 3\).

\[
\sigma = \begin{pmatrix} 1 & 2 & 3 \\\\ 2 & 3 & 1 \end{pmatrix} \qquad
\tau = \begin{pmatrix} 1 & 2 & 3 \\\\ 2 & 1 & 3 \end{pmatrix}
\]

Para calcular \(\sigma \circ \tau\), aplica-se \(\tau\) primeiro e depois \(\sigma\).
O elemento 1 é enviado por \(\tau\) a 2, e então \(\sigma\) envia 2
a 3, logo \(1 \mapsto 3\). O elemento 2 é enviado por \(\tau\) a 1,
e então \(\sigma\) envia 1 a 2, logo \(2 \mapsto 2\). Por fim, 3
é fixado por \(\tau\), e \(\sigma\) envia 3 a 1, logo \(3 \mapsto 1\).
Assim

\[
\sigma \circ \tau = \begin{pmatrix} 1 & 2 & 3 \\\\ 3 & 2 & 1 \end{pmatrix}
\]

Um cálculo análogo fornece

\[
\tau \circ \sigma = \begin{pmatrix} 1 & 2 & 3 \\\\ 1 & 3 & 2 \end{pmatrix}
\]

Como \(\sigma \circ \tau \neq \tau \circ \sigma\), o grupo \(S_3\) é de fato não abeliano.

## Quando os axiomas falham

Uma boa maneira de apreciar os axiomas de grupo é olhar para pares formados por um conjunto e uma operação que quase formam um grupo, mas falham em um ponto específico. Cada falha isola um axioma diferente e mostra por que a definição é recortada exatamente como é.

Considere os números naturais incluindo o zero, \(\mathbb{N}_0 = \{0, 1, 2, \ldots\}\), equipados com a adição usual. A operação é fechada e associativa, e 0 atua como elemento neutro. O axioma que falha é a existência de inversos. De fato, dado qualquer inteiro positivo \(n\), não existe elemento em \(\mathbb{N}_0\) que somado a \(n\) retorne 0, porque o candidato \(-n\) está fora do conjunto. A estrutura \((\mathbb{N}_0, +)\) portanto não é um grupo, mas apenas um monóide.


Os inteiros com multiplicação, \((\mathbb{Z}, \cdot)\), são outro exemplo. Fechamento, associatividade e o elemento neutro 1 estão todos presentes, mas a grande maioria dos inteiros não possui inverso multiplicativo dentro de \(\mathbb{Z}\). Os únicos elementos que admitem inverso são 1 e \(-1\), pois para qualquer outro inteiro \(n\) o recíproco \(1/n\) não é um inteiro. Descartar todos os elementos não invertíveis deixaria apenas o conjunto de dois elementos \(\{1, -1\}\), que é um grupo sob multiplicação, mas um objeto muito menor do que os inteiros.

Os números reais com multiplicação, \((\mathbb{R}, \cdot)\), chegam ainda mais perto de ser um grupo. Todo número real diferente de zero tem um inverso multiplicativo, a saber, seu recíproco. O obstáculo é um único elemento: o zero não tem inverso multiplicativo, e sua presença no conjunto é suficiente para desqualificar toda a estrutura. A correção é removê-lo. O conjunto dos reais não nulos \(\mathbb{R}\setminus\{0\}\) equipado com a multiplicação usual de fato forma um grupo abeliano, com elemento neutro 1 e inverso \(a^{-1} = 1/a\) para todo \(a \neq 0\).

> Esses três casos falham cada um em um axioma diferente. Inversos para \((\mathbb{N}\_0, +)\), inversos para todos, exceto dois elementos, em \((\mathbb{Z}, \cdot)\), e a existência de inverso para o único elemento 0 em \((\mathbb{R}, \cdot)\). O último caso ilustra um padrão recorrente em álgebra, em que remover um elemento problemático produz um grupo legítimo.

## Grupos cíclicos

Um grupo \(G\) é chamado cíclico se existe um elemento \(g \in G\) tal que todo elemento de \(G\) pode ser escrito como uma potência de \(g\), isto é:

\[G = \{g^n : n \in \mathbb{Z}\}\]

Tal elemento \(g\) é chamado de gerador de \(G\). Todo grupo cíclico é isomorfo ou a \(\mathbb{Z}\), se for infinito, ou a \(\mathbb{Z}/n\mathbb{Z}\) para algum inteiro positivo \(n\), se for finito.

O grupo \((\mathbb{Z}/6\mathbb{Z}, +)\) é cíclico com gerador 1, pois todo elemento \(0, 1, 2, 3, 4, 5\) pode ser obtido como um múltiplo de 1. O elemento 5 também é um gerador, pois a adição repetida de 5 módulo 6 produz todos os seis resíduos. O elemento 2, no entanto, não é um gerador, pois os múltiplos de 2 módulo 6 são apenas \(\{0, 2, 4\}\), que formam um subgrupo próprio de \(\mathbb{Z}/6\mathbb{Z}\).

## Subgrupos

Um subconjunto \(H\) de um grupo \(G\) é chamado de subgrupo se \(H\) é ele mesmo um grupo sob a operação herdada de \(G\). Em vez de verificar todos os quatro axiomas de grupo separadamente, pode-se usar o seguinte critério: um subconjunto não vazio \(H \subseteq G\) é um subgrupo de \(G\) se e somente se para todos \(a, b \in H\) o elemento \(a \cdot b^{-1}\) pertence a \(H\). Essa condição codifica o fechamento sob a operação e sob a tomada de inversos, e a presença do elemento neutro decorre de tomar \(a = b\). Escreve-se \(H \leq G\) para indicar que \(H\) é um subgrupo de \(G\).

Todo grupo \(G\) tem pelo menos dois subgrupos: o subgrupo trivial \(\{e\}\) e o próprio \(G\). Qualquer subgrupo diferente de \(G\) é chamado de subgrupo próprio.

Como exemplo, considere o conjunto dos inteiros pares \(2\mathbb{Z} = \{\ldots, -4, -2, 0, 2, 4, \ldots\}\) como subconjunto de \((\mathbb{Z}, +)\). Tomando quaisquer dois inteiros pares \(a = 2m\) e \(b = 2k\), o inverso de \(b\) em \(\mathbb{Z}\) é \(-b = -2k\), logo \(a+(-b) = 2(m-k)\), que é novamente par. O critério de subgrupo é, portanto, satisfeito, e \(2\mathbb{Z}\) é um subgrupo de \(\mathbb{Z}\).

## Homomorfismos e isomorfismos de grupos

Um homomorfismo de grupos é uma função entre dois grupos que preserva a estrutura de grupo. Dados dois grupos \((G, \cdot)\) e \((H, \star)\), uma função \(\varphi : G \to H\) é um homomorfismo se para todos \(a, b \in G\) vale:

\[
\varphi(a \cdot b) = \varphi(a) \star \varphi(b)
\]

Essa condição exige que aplicar \(\varphi\) após realizar a operação em \(G\) produza o mesmo resultado que aplicar \(\varphi\) primeiro a cada elemento e depois realizar a operação em \(H\). Várias propriedades básicas decorrem dessa definição. Um homomorfismo \(\varphi : G \to H\) necessariamente leva o elemento neutro de \(G\) ao elemento neutro de \(H\), e satisfaz \(\varphi(a^{-1}) = \varphi(a)^{-1}\) para todo \(a \in G.\) Dois subconjuntos particularmente importantes associados a um homomorfismo \(\varphi : G \to H\) são o núcleo e a imagem. O núcleo é definido como:

\[
\ker(\varphi) = \{a \in G : \varphi(a) = e_H\}
\]

Neste caso \(e_H\) denota o elemento neutro de \(H\), e a imagem é definida como:

\[
\mathrm{im}(\varphi) = \{\varphi(a) : a \in G\}
\]

O núcleo é sempre um subgrupo de \(G\), e a imagem é sempre um subgrupo de \(H\). Além disso, um homomorfismo é injetor se e somente se seu núcleo contém apenas o elemento neutro de \(G.\)


Um homomorfismo \(\varphi : G \to H\) que é injetor e sobrejetor é chamado de isomorfismo. Quando existe um isomorfismo entre \(G\) e \(H\), diz-se que os dois grupos são isomorfos, escrito \(G \cong H\). Grupos isomorfos são estruturalmente idênticos. Eles diferem apenas nos nomes de seus elementos e de sua operação, não em qualquer propriedade intrínseca à sua estrutura de grupo. Como exemplo, considere o grupo \((\mathbb{Z}/2\mathbb{Z}, +)\) e o grupo \((\{1,-1\}, \times)\) sob multiplicação usual. Defina \(\varphi : \mathbb{Z}/2\mathbb{Z} \to \{1,-1\}\) pondo \(\varphi(0) = 1\) e \(\varphi(1) = -1\). Como:

\[
\begin{align}
\varphi(1+1) &= \varphi(0) \\\\[6pt]
&= 1 \\\\[6pt]
&= (-1)(-1) \\\\[6pt]
&= \varphi(1)\cdot\varphi(1)
\end{align}
\]

a função \(\varphi\) preserva a operação de grupo. Como também é bijetora, é um isomorfismo, e portanto \(\mathbb{Z}/2\mathbb{Z} \cong \\{1,-1\\}\).
