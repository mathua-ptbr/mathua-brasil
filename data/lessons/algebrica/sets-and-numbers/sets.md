# Conjuntos

## Introdução

Um conjunto é uma coleção de objetos chamados elementos que são considerados como um todo. Eles são representados por letras maiúsculas \(A\), \(B\), \(C\), e seus elementos por letras minúsculas. A notação \(x \in A\) indica que um objeto \(x\) pertence ao conjunto \(A\), enquanto \(x \notin A\) indica que \(x\) não é um elemento de \(A\). Para qualquer objeto dado, é sempre possível determinar de forma inequívoca se o objeto pertence à coleção ou não.
Um conjunto pode ser descrito por enumeração ou pela notação de construção de conjuntos.
A enumeração consiste em listar explicitamente cada elemento do conjunto e é prática quando a cardinalidade do conjunto é finita ou pequena:
\[
A = \\{a_1, a_2, a_3, a_4\\}
\]
Quando os elementos são numerosos ou infinitos, a notação de construção de conjuntos torna-se preferível. Nesse caso, o conjunto é descrito pela propriedade que cada elemento deve satisfazer para pertencer a ele:
\[
A = \\{ x \in \mathbb{Z} \mid x > 4, \\, x \leq 8 \\}
\]
A notação anterior define \(A\) como o conjunto de todos os inteiros \(x\) tais que \(x > 4\) e \(x \leq 8\), ou seja, o conjunto dos seguintes inteiros:
\[
A = \\{5, 6, 7, 8\\}
\]
O conjunto vazio é o conjunto que não contém elementos, é denotado por \(\emptyset\) ou \(\\{\\}\) e desempenha na teoria dos conjuntos um papel análogo ao do zero na aritmética.


## O conjunto universo

Frequentemente, especificamos uma coleção principal contendo todos os objetos que estamos considerando, chamada de conjunto universo, e ela é escrita como \(U\). Todos os conjuntos nesse contexto são subconjuntos de \(U\). A escolha de \(U\) depende da situação. Na teoria elementar dos números, costuma-se trabalhar com \(U = \mathbb{Z}\), enquanto na análise real a escolha usual é \(U = \mathbb{R}\).

> O conjunto universo é uma forma de definir o conceito de complemento de conjunto de maneira inequívoca, como ilustrado na seção sobre operações com conjuntos.


## Cardinalidade de conjuntos finitos

A cardinalidade de um conjunto \(A\), denotada \(|A|\), é o número de elementos que o conjunto contém. A cardinalidade pode ser medida em diferentes casos, como segue.

O conjunto vazio tem cardinalidade \(|\emptyset| = 0\).

Dois conjuntos finitos têm a mesma cardinalidade se e somente se contêm o mesmo número de elementos.

A cardinalidade do conjunto das partes de um conjunto finito \(A\) com \(n\) elementos é dada por:

\[
|\mathcal{P}(A)| = 2^n
\]

A cardinalidade do produto cartesiano de dois conjuntos finitos \(A\) e \(B\) é dada por:

\[
|A \times B| = |A| \cdot |B|
\]

Nesse caso, cada elemento de \(A\) pode ser pareado com cada elemento de \(B\), produzindo \(|A| \cdot |B|\) pares ordenados.

A cardinalidade da união de dois conjuntos \(A\) e \(B\) é dada por:

\[
|A \cup B| = |A| + |B| - |A \cap B|
\]

A expressão anterior é conhecida como princípio da inclusão-exclusão, que garante que os elementos comuns a ambos os conjuntos sejam contados uma única vez. Todo elemento de \(A \cup B\) aparece na soma \(|A| + |B|\). Os elementos que estão em \(A \cap B\) são contados duas vezes, então o termo é subtraído para assegurar a contagem correta.

O princípio também pode ser estendido para três conjuntos, como expresso por:

\[
|A \cup B \cup C| = |A| + |B| + |C| - |A \cap B| - |A \cap C| - |B \cap C| + |A \cap B \cap C|
\]

Nesse caso:

+ Os elementos que pertencem a um único conjunto são contados uma única vez.
+ Os elementos compartilhados por dois conjuntos são adicionados duas vezes e subtraídos uma vez, resultando em uma contribuição líquida de um.
+ Os elementos que estão nos três conjuntos são adicionados três vezes, subtraídos três vezes e adicionados de volta uma vez por meio da interseção tripla, produzindo novamente uma contribuição líquida de um.


## Subconjuntos e conjuntos das partes

Nesta seção, examinamos as definições de subconjunto e de conjunto das partes. Intuitivamente, os primeiros são conjuntos cujos elementos todos pertencem a outro conjunto, enquanto os últimos são conjuntos cujos elementos são eles próprios subconjuntos de um conjunto dado. Um conjunto \(A\) é um subconjunto de \(B\) se todo elemento de \(A\) também é um elemento de \(B\):

\[
A \subseteq B \iff \forall \\, x, \\, x \in A \rightarrow x \in B
\]

Dois conjuntos são iguais se e somente se cada um está contido no outro, que é a maneira padrão de estabelecer a igualdade de conjuntos em matemática:

\[
A = B \iff A \subseteq B \text{ e } B \subseteq A
\]

Se \(A \subseteq B\) e \(A \neq B\), então \(A\) é um subconjunto próprio de \(B\), denotado \(A \subsetneq B\), e nesse caso existe pelo menos um elemento em \(B\) que não pertence a \(A\). O conjunto vazio é subconjunto de todo conjunto. A inclusão \(\emptyset \subseteq A\) vale para qualquer conjunto \(A\), porque a implicação \(x \in \emptyset \Rightarrow x \in A\) é vacuamente verdadeira.

O conjunto das partes de um conjunto \(A\) é o conjunto de todos os subconjuntos de \(A\) e é denotado \(\mathcal{P}(A)\). Ele inclui o conjunto vazio \(\emptyset\) e o próprio conjunto \(A\). Se \(A\) tem \(n\) elementos, então \(\mathcal{P}(A)\) tem \(2^n\) elementos. Por exemplo, se \(A = \\{a, b, c\\}\), então o conjunto das partes contém \(2^3 = 8\) elementos:

\[
\mathcal{P}(A) = \\{\emptyset, \\, \\{a\\}, \\, \\{b\\}, \\, \\{c\\}, \\, \\{a,b\\}, \\, \\{a,c\\}, \\, \\{b,c\\}, \\, \\{a,b,c\\}\\}
\]


## Partições

Uma partição de um conjunto \(A\) é uma família de subconjuntos não vazios \(\\{A_i\\}_{i \in I}\) que não se sobrepõem e cobrem todo o \(A\), o que significa que as seguintes condições devem valer:

\[
\begin{align}
&A_i \neq \emptyset \quad \forall \\, i \in I \\\\[6pt]
&A_i \cap A_j = \emptyset \quad \forall \\, i \neq j \\\\[6pt]
& \bigcup_{i \in I} A_i = A
\end{align}
\]

Os subconjuntos \(A_i\) são chamados de blocos da partição e cada elemento de \(A\) pertence a exatamente um deles. Um exemplo simples é o conjunto dos inteiros \(\mathbb{Z}\), que pode ser particionado no conjunto dos inteiros pares e no conjunto dos inteiros ímpares, já que esses dois blocos são não vazios, disjuntos e juntos cobrem todo o \(\mathbb{Z}\).

As partições estão relacionadas às relações de equivalência. Dada uma relação de equivalência em \(A\), temos:

* As classes de equivalência que ela induz formam uma partição de \(A\).
* Qualquer partição de \(A\) define uma relação de equivalência ao declarar dois elementos equivalentes sempre que eles pertencem ao mesmo bloco.


## Operações com conjuntos

As operações com conjuntos geram novos conjuntos combinando os elementos de diferentes conjuntos de maneiras distintas. As principais operações são união, interseção, complemento e diferença, que são ilustradas a seguir.

A união de \(A\) e \(B\) é o conjunto de todos os elementos que pertencem a pelo menos um dos dois conjuntos. Os elementos comuns a \(A\) e \(B\) são listados apenas uma vez, já que os conjuntos não admitem repetições.

\[
A \cup B = \\{x \mid x \in A \text{ ou } x \in B\\}
\]

![Diagrama de Venn da união $A \cup B$ dos conjuntos $A$ e $B$ dentro de um conjunto universo $U$.](/diagrams/algebrica/sets-1.svg)

A interseção de \(A\) e \(B\) é o conjunto dos elementos que pertencem a ambos os conjuntos:

\[
A \cap B = \\{x \mid x \in A \text{ e } x \in B\\}
\]

![Diagrama de Venn da interseção $A \cap B$ dos conjuntos $A$ e $B$.](/diagrams/algebrica/sets-2.svg)

Se \(A \cap B = \emptyset\), os dois conjuntos são disjuntos e não compartilham elementos.

O complemento de \(A\) em relação a um conjunto universo \(U\) é o conjunto de todos os elementos de \(U\) que não pertencem a \(A\). Escreve-se:

\[
A^c = \\{x \in U \mid x \notin A\\}
\]

![Diagrama de Venn do complemento $A^c$ de $A$ dentro do conjunto universo $U$.](/diagrams/algebrica/sets-3.svg)

Outra forma de representar o complemento de \(A\) é \(\overline{A}\) ou \(U \setminus A\). Um mesmo conjunto pode gerar complementos diferentes quando \(U\) muda, já que os elementos do complemento variam conforme o conjunto universo que escolhemos.

A diferença de \(A\) e \(B\), \(A \setminus B\), é o conjunto dos elementos que pertencem a \(A\) mas não a \(B\):

\[
A \setminus B = \\{x \mid x \in A \text{ e } x \notin B\\}
\]

![Diagrama de Venn da diferença $A \setminus B$: a parte de $A$ fora de $B$.](/diagrams/algebrica/sets-4.svg)

Vale a relação \(A \setminus B \neq B \setminus A\), já que a diferença entre conjuntos não é uma operação comutativa. Para qualquer conjunto universo que contenha tanto \(A\) quanto \(B\), vale a identidade \(A \setminus B = A \cap B^c\), que relaciona a diferença ao complemento.

A diferença simétrica de \(A\) e \(B\), \(A \triangle B\), é o conjunto dos elementos que pertencem a um dos dois conjuntos mas não a ambos:

\[
A \triangle B = (A \setminus B) \cup (B \setminus A)
\]

![Diagrama de Venn da diferença simétrica $A \triangle B$: a parte de exatamente um dos conjuntos $A$ e $B$.](/diagrams/algebrica/sets-5.svg)

Uma representação equivalente é dada pela seguinte expressão:

\[
A \triangle B = (A \cup B) \setminus (A \cap B)
\]

A diferença simétrica é comutativa e associativa, e satisfaz \(A \triangle A = \emptyset\) e \(A \triangle \emptyset = A\). Juntamente com a interseção, ela confere à coleção de todos os subconjuntos de um conjunto dado a estrutura de um anel booleano.


## Propriedades das operações com conjuntos

As operações com conjuntos satisfazem uma série de identidades que formam a base da álgebra booleana e valem para quaisquer conjuntos \(A\), \(B\) e \(C\) dentro de um conjunto universo \(U\). A união e a interseção são operações comutativas. A ordem em que dois conjuntos são combinados não afeta o resultado.

\[
\begin{align}
A \cup B &= B \cup A \\\\[6pt]
A \cap B &= B \cap A
\end{align}
\]

Ambas as operações também são associativas, o que significa que, quando três conjuntos são combinados, o agrupamento dos operandos é irrelevante.

\[
\begin{align}
(A \cup B) \cup C &= A \cup (B \cup C) \\\\[6pt]
(A \cap B) \cap C &= A \cap (B \cap C)
\end{align}
\]

A união e a interseção se distribuem uma em relação à outra, de maneira análoga à propriedade distributiva da aritmética.

\[
\begin{align}
A \cap (B \cup C) &= (A \cap B) \cup (A \cap C) \\\\[6pt]
A \cup (B \cap C) &= (A \cup B) \cap (A \cup C)
\end{align}
\]

O conjunto vazio e o conjunto universo atuam como elemento neutro, respectivamente, para a união e para a interseção. Combinar qualquer conjunto com um deles devolve o conjunto original.
![Diagrama de Venn da identidade distributiva $A \cap (B \cup C) = (A \cap B) \cup (A \cap C)$.](/diagrams/algebrica/sets-6.svg)


\[
\begin{align}
A \cup \emptyset &= A \\\\[6pt]
A \cap U &= A
\end{align}
\]

O conjunto vazio anula a interseção e o conjunto universo anula a união. Combinar qualquer conjunto com esses elementos devolve o elemento absorvente em vez do conjunto original:

\[
\begin{align}
A \cap \emptyset &= \emptyset \\\\[6pt]
A \cup U &= U
\end{align}
\]

Cada elemento de \(U\) está em \(A\) ou em seu complemento, nunca em ambos, e aplicar a operação de complemento uma segunda vez, em sequência, traz de volta o conjunto original:

\[
\begin{align}
A \cup A^c &= U \\\\[6pt]
A \cap A^c &= \emptyset \\\\[6pt]
(A^c)^c &= A
\end{align}
\]

## Leis de De Morgan

As leis de De Morgan são identidades algébricas que descrevem como a união e a interseção se comportam sob a operação de complemento. Essas identidades permitem reescrever expressões com conjuntos em formas equivalentes, ajudando a simplificar as operações.

\[
\begin{align}
(A \cup B)^c &= A^c \cap B^c \\\\[6pt]
(A \cap B)^c &= A^c \cup B^c
\end{align}
\]

A primeira lei afirma que o complemento de uma união é igual à interseção dos complementos. Um elemento está ausente de \(A \cup B\) apenas quando está ausente tanto de \(A\) quanto de \(B\), e isso é o mesmo que pertencer a ambos \(A^c\) e \(B^c\).

A segunda lei afirma que um elemento não está na interseção \(A \cap B\) quando está ausente de pelo menos um dos dois conjuntos, e isso o coloca em \(A^c \cup B^c\).

Essas leis se generalizam para coleções finitas arbitrárias de conjuntos. Por exemplo, para os conjuntos \(A_1, A_2, \ldots, A_n\) temos as seguintes relações:

\[
\begin{align}
\left(\bigcup_{i=1}^{n} A_i\right)^c &= \bigcap_{i=1}^{n} A_i^c \\\\[6pt]
\left(\bigcap_{i=1}^{n} A_i\right)^c &= \bigcup_{i=1}^{n} A_i^c
\end{align}
\]

Existe uma relação entre a estrutura algébrica dos conjuntos e a dos conectivos lógicos da lógica proposicional. As leis de De Morgan correspondem, de fato, às seguintes equivalências na lógica proposicional:

\[
\neg(P \lor Q) \equiv \neg P \land \neg Q
\]

\[
\neg(P \land Q) \equiv \neg P \lor \neg Q
\]


## Exemplo

Seja \(U = \\{1, 2, 3, 4, 5, 6, 7, 8, 9, 10\\}\) o conjunto universo, e defina os dois subconjuntos a seguir:

\[
\begin{align}
A &= \\{1, 2, 3, 4, 6\\} \\\\[6pt]
B &= \\{2, 4, 6, 8, 10\\}
\end{align}
\]

A união e a interseção dos dois conjuntos são calculadas a partir das definições:

\[
\begin{align}
A \cup B &= \\{1, 2, 3, 4, 6, 8, 10\\} \\\\[6pt]
A \cap B &= \\{2, 4, 6\\}
\end{align}
\]

Os complementos em relação a \(U\) são os elementos excluídos de cada conjunto:

\[
\begin{align}
A^c &= \\{5, 7, 8, 9, 10\\} \\\\[6pt]
B^c &= \\{1, 3, 5, 7, 9\\}
\end{align}
\]

Verificamos agora a primeira lei de De Morgan. O complemento da união é:

\[
(A \cup B)^c = U \setminus (A \cup B) = \\{5, 7, 9\\}
\]

A interseção dos complementos dá:

\[
\begin{align}
A^c \cap B^c &= \\{5, 7, 8, 9, 10\\} \cap \\{1, 3, 5, 7, 9\\} \\\\[6pt]
&= \\{5, 7, 9\\}
\end{align}
\]

Os dois conjuntos coincidem, confirmando a primeira lei de De Morgan. Verificamos agora o princípio da inclusão-exclusão usando cardinalidades.

\[
|A| = 5 \quad |B| = 5 \quad |A \cap B| = 3
\]

\[
|A \cup B| = 5 + 5 - 3 = 7
\]

Uma contagem direta dos elementos de \(A \cup B = \\{1, 2, 3, 4, 6, 8, 10\\}\) confirma que \(|A \cup B| = 7\).

Por fim, calculamos a diferença simétrica e verificamos como ela se relaciona com as outras operações.

\[
A \triangle B = (A \setminus B) \cup (B \setminus A)
\]

As duas diferenças são \(A \setminus B = \\{1, 3\\}\) e \(B \setminus A = \\{8, 10\\}\), dando:

\[
A \triangle B = \\{1, 3, 8, 10\\}
\]

O mesmo resultado pode ser obtido por meio da caracterização equivalente que usa união e interseção:

\[
\begin{align}
(A \cup B) \setminus (A \cap B) &= \\{1, 2, 3, 4, 6, 8, 10\\} \setminus \\{2, 4, 6\\} \\\\[6pt]
&= \\{1, 3, 8, 10\\}
\end{align}
\]


## Produto cartesiano

Dados dois conjuntos \(A\) e \(B\), o produto cartesiano \(A \times B\) é o conjunto de todos os pares ordenados \((a, b)\) tais que \(a\) pertence a \(A\) e \(b\) pertence a \(B\):

\[
A \times B = \\{(a, b) \mid a \in A, \\, b \in B\\}
\]

Um par ordenado é assimétrico: \((a, b)\) difere de \((b, a)\) se \(a\) e \(b\) não forem iguais. Dois pares ordenados são iguais se e somente se suas componentes correspondentes são iguais, como expresso pela seguinte condição:

\[
(a, b) = (a', b') \iff a = a' \text{ e } b = b'
\]

Em geral \(A \times B\) e \(B \times A\) não são iguais. Se o conjunto \(A\) contém \(m\) elementos e o conjunto \(B\) contém \(n\) elementos, então \(A \times B\) contém \(mn\) elementos. Por exemplo, \(\mathbb{R} \times \mathbb{R}\), que representa o conjunto de todos os pares de números reais correspondentes ao plano cartesiano, contém \(\mathbb{R}^2\) elementos.

Dados os conjuntos \(A_1, A_2, \ldots, A_n\), seu produto cartesiano é o conjunto de todas as \(n\)-uplas ordenadas:

\[
A_1 \times A_2 \times \cdots \times A_n = \\{(a_1, a_2, \ldots, a_n) \mid a_i \in A_i \\, \text{para cada } \\, i = 1, \ldots, n\\}
\]

Uma \(n\)-upla \((a_1, \ldots, a_n)\) é uma sequência ordenada de \(n\) elementos, e duas \(n\)-uplas são iguais se e somente se todas as componentes correspondentes são iguais. Se todos os conjuntos são idênticos, isto é, \(A_i = A\) para todo \(i\), o produto é \(A^n\). O espaço \(\mathbb{R}^n\) é o produto cartesiano de \(\mathbb{R}\) por ele mesmo \(n\) vezes, e seus elementos são \(n\)-uplas de números reais.


## O par ordenado

A discussão até aqui tratou o par ordenado \((a, b)\) como uma noção intuitiva, ou seja, um par de objetos em que a primeira componente é \(a\) e a segunda é \(b\). Em termos formais, o par ordenado pode ser definido na teoria dos conjuntos como um conjunto contendo dois elementos:

\[
(a, b) = \\{\\{a\\}, \\, \\{a, b\\}\\}
\]

O termo \(\\{a\\}\) é o conjunto unitário, e \(\\{a, b\\}\) é o par não ordenado. O elemento \(a\) aparece em ambos, enquanto \(b\) aparece apenas em um. Essa definição se justifica pelo seguinte resultado:

\[
(a, b) = (c, d) \implies a = c \text{ e } b = d
\]

Para verificar essa propriedade, suponha \(\\{\\{a\\}, \\{a, b\\}\\} = \\{\\{c\\}, \\{c, d\\}\\}\). Temos dois casos, dependendo de \(a = b\) ou \(a \neq b\).

No primeiro caso, quando \(a = b\), temos \(\\{a, b\\} = \\{a\\}\), então o lado esquerdo se torna \(\\{\\{a\\}\\}\), um conjunto unitário. Para a igualdade, o lado direito também deve ser um conjunto unitário, o que exige \(\\{c\\} = \\{c, d\\}\), implicando \(c = d\). O único elemento de cada lado deve coincidir, então \(\\{a\\} = \\{c\\}\), e portanto \(a = c\). Logo, como \(b = a = c = d\), segue que \(a = c\) e \(b = d\).

Se \(a \neq b\), então o lado esquerdo contém dois elementos distintos: \(\\{a\\}\) e \(\\{a, b\\}\). O conjunto unitário \(\\{a\\}\) deve corresponder a \(\\{c\\}\) ou a \(\\{c, d\\}\) no lado direito. Se \(\\{a\\} = \\{c, d\\}\), então \(c = d = a\), o que faria \(\\{c\\} = \\{c, d\\}\), resultando em um conjunto unitário no lado direito, contradizendo a presença de dois elementos distintos no lado esquerdo. Portanto, \(\\{a\\} = \\{c\\}\), então \(a = c\). Segue que \(\\{a, b\\} = \\{c, d\\} = \\{a, d\\}\), e como \(a \neq b\), deve ser que \(b = d\).

Em ambos os casos, \(a = c\) e \(b = d\), como requerido. A recíproca é direta, pois se \(a = c\) e \(b = d\), então os dois conjuntos são idênticos por substituição.
