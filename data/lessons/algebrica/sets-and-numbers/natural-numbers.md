# Números Naturais


## Introdução

Os números naturais surgem do ato de contar, mas um tratamento moderno exige uma fundamentação axiomática que torne suas propriedades explícitas e independentes de qualquer noção informal. Esta página desenvolve os números naturais a partir de duas perspectivas complementares: uma axiomática, baseada nos axiomas de Peano, e outra algébrica, voltada para as operações definidas sobre eles e para a estrutura que tais operações originam.

Denotamos o conjunto dos números naturais por \(\mathbb{N}\) e, ao longo desta página, adotamos a convenção de que \(0 \in \mathbb{N}\), em consonância com a formulação moderna dos axiomas de Peano e com o tratamento do princípio de indução matemática já desenvolvido neste site.


Uma maneira útil de visualizar os números naturais é dispô-los sobre a reta real, ao lado dos demais sistemas numéricos que os estendem. A reta real fornece uma representação geométrica de cada número, e os números naturais aparecem nela como um subconjunto discreto destacado.

Partindo do 0, os números naturais ocupam posições igualmente espaçadas à direita, correspondendo a \(0, 1, 2, 3, \dots\), e estendendo-se indefinidamente nessa direção. Eles formam uma sequência ilimitada e discreta de pontos, sem que nenhum número natural se situe estritamente entre dois consecutivos. Essa discretude os distingue dos números racionais e irracionais, que se distribuem densamente ao longo da reta e preenchem as lacunas entre as posições inteiras.

À esquerda do 0, a reta prossegue com os inteiros negativos \(-1, -2, -3, \dots\), que não pertencem a \(\mathbb{N}\) e só são introduzidos quando o conjunto é estendido para os inteiros \(\mathbb{Z}\). Entre dois inteiros consecutivos quaisquer encontram-se infinitos números racionais, como \(1/3\), e infinitos números irracionais, como \(-\sqrt{3}\) ou \(\pi\), que exigem as extensões posteriores para \(\mathbb{Q}\) e \(\mathbb{R}\). Nessa imagem, os números naturais constituem a camada mais elementar, a partir da qual todos os demais sistemas numéricos são progressivamente construídos.

## Os axiomas de Peano

A abordagem axiomática caracteriza \(\mathbb{N}\) como um conjunto que satisfaz uma lista mínima de propriedades, a partir das quais todo outro fato sobre os números naturais pode ser deduzido. Os axiomas de Peano descrevem um conjunto \(\mathbb{N}\) juntamente com um elemento destacado 0 e uma função \(S : \mathbb{N} \to \mathbb{N}\), chamada função sucessor, sujeitos às seguintes condições:

\[
\begin{align}
&\text{(P1)} \quad 0 \in \mathbb{N} \\[6pt]
&\text{(P2)} \quad \forall \, n \in \mathbb{N}, \ S(n) \in \mathbb{N} \\[6pt]
&\text{(P3)} \quad \forall \, n \in \mathbb{N}, \ S(n) \neq 0\\[6pt]
&\text{(P4)} \quad \forall \, m, n \in \mathbb{N}, \ S(m) = S(n) \implies m = n\\[6pt]
&\text{(P5)} \quad \text{axioma da indução}
\end{align}
\]

+ O primeiro axioma garante a existência de um elemento inicial, que atua como ponto de partida da construção.
+ O segundo afirma que a operação sucessor nunca deixa o conjunto, de modo que todo número natural tem como sucessor um número natural.
+ O terceiro exclui a possibilidade de que 0 seja ele próprio o sucessor de algum elemento, o que garante que a sequência não se feche em um ciclo.
+ O quarto axioma, frequentemente chamado de injetividade do sucessor, garante que números naturais distintos tenham sucessores distintos, de modo que aplicar \(S\) repetidamente gera elementos genuinamente novos a cada passo.

O quinto axioma, o princípio de indução, afirma que qualquer subconjunto de \(\mathbb{N}\) que contenha 0 e seja fechado sob a função sucessor deve coincidir com o próprio \(\mathbb{N}\). É o axioma que fixa \(\mathbb{N}\) como a menor estrutura que satisfaz os quatro anteriores, e é o motor conceitual por trás de toda demonstração por indução. Um tratamento detalhado é apresentado na página sobre o princípio de indução matemática.

## Construção conjuntista

Os axiomas de Peano caracterizam \(\mathbb{N}\) a menos de isomorfismo, mas não exibem um modelo explícito. Uma realização concreta foi proposta por John von Neumann no âmbito da teoria dos conjuntos, e é hoje a construção de referência padrão. Nessa construção, o número natural 0 é identificado com o conjunto vazio, e o sucessor de um número natural é definido como a união desse número com o conjunto unitário que o contém. As definições são as seguintes:

\[
\begin{align}
&0 = \varnothing \\[6pt]
&S(n) = n \cup \{n\}
\end{align}
\]

Aplicar a função sucessor repetidamente produz uma sequência explícita de conjuntos que realiza os números naturais. Os primeiros elementos são os seguintes:

\[
\begin{align}
&1 = \{0\} = \{\varnothing\} \\[6pt]
&2 = \{0, 1\} = \{\varnothing, \{\varnothing\}\} \\[6pt]
&3 = \{0, 1, 2\}
\end{align}
\]

Uma característica notável dessa construção é que cada número natural coincide com o conjunto de todos os seus antecessores, de modo que o número \(n\) tem exatamente \(n\) elementos. Isso fornece uma ligação direta e elegante entre os aspectos ordinal e cardinal de \(\mathbb{N}\).

## Adição e multiplicação

Uma vez disponível a função sucessor, as duas operações aritméticas fundamentais podem ser introduzidas por recursão. A ideia é definir cada operação especificando seu valor em um caso base e, em seguida, estendê-la a todos os números naturais recorrendo ao sucessor.

A adição é definida, para todo \(m \in \mathbb{N}\), pelas cláusulas recursivas:

\[
\begin{align}
&m + 0 = m \\[6pt]
&m + S(n) = S(m + n)
\end{align}
\]

A primeira cláusula especifica que somar zero deixa o número inalterado, enquanto a segunda reduz a adição de um sucessor ao sucessor de uma adição, propagando assim a definição a todos os números naturais.


A multiplicação é definida de modo semelhante, para todo \(m \in \mathbb{N}\), pelas cláusulas:

\[
\begin{align}
&m \cdot 0 = 0 \\[6pt]
&m \cdot S(n) = m \cdot n + m
\end{align}
\]

A multiplicação é, portanto, construída sobre a adição, segundo a ideia de que multiplicar por um sucessor corresponde a acrescentar uma cópia adicional do multiplicando.

## Propriedades das operações

A partir das definições recursivas, juntamente com o axioma da indução, pode-se provar que a adição e a multiplicação satisfazem as propriedades algébricas esperadas. As demonstrações procedem por indução sobre um dos argumentos e constituem um exercício padrão de aritmética.

+ A adição é associativa e comutativa, e admite 0 como elemento neutro.
+ A multiplicação é associativa e comutativa, admite 1 como elemento neutro e é distributiva em relação à adição.

Essas propriedades são resumidas a seguir:

\[
\begin{align}
&(a + b) + c = a + (b + c) \\[6pt]
&a + b = b + a \\[6pt]
&a + 0 = a, \\[6pt]
&(a \cdot b) \cdot c = a \cdot (b \cdot c) \\[6pt]
&a \cdot b = b \cdot a \\[6pt]
&a \cdot 1 = a \\[6pt]
&a \cdot (b + c) = a \cdot b + a \cdot c
\end{align}
\]

Uma propriedade adicional, que distingue \(\mathbb{N}\) de estruturas algébricas mais gerais, é a ausência de divisores de zero. Se o produto de dois números naturais é igual a zero, então ao menos um dos dois fatores deve ser zero.

## Ordem e boa ordenação

O conjunto \(\mathbb{N}\) é dotado de uma ordem total, que pode ser definida diretamente em termos da adição. Dados dois números naturais \(m\) e \(n\), a relação \(m \leq n\) vale se, e somente se, existe um número natural \(k\) tal que a seguinte igualdade é satisfeita:

\[
n = m + k.
\]

Nessa definição, o elemento \(k\) mede a distância entre \(m\) e \(n\), e sua existência corresponde à ideia intuitiva de que \(n\) pode ser alcançado a partir de \(m\) por um número finito de passos de sucessor. A relação assim definida é reflexiva, antissimétrica, transitiva e total, de modo que dois números naturais quaisquer são comparáveis.

Uma característica distintiva dessa ordem é a propriedade de boa ordenação. Todo subconjunto não vazio de \(\mathbb{N}\) admite um menor elemento em relação a \(\leq\). Ela é logicamente equivalente ao princípio de indução, no sentido de que cada um pode ser deduzido do outro dentro de um arcabouço axiomático adequado, e fornece uma fundamentação alternativa para o mesmo conjunto de resultados.

## Exemplo

Como ilustração de como as definições recursivas interagem com as propriedades algébricas, calculamos a soma \(2 + 3\) diretamente a partir da definição de adição. O cálculo baseia-se exclusivamente nas cláusulas recursivas e no fato de que \(3 = S(S(S(0)))\). Partimos do sucessor mais externo e aplicamos a cláusula recursiva da adição a cada passo:

\[
\begin{align}
2 + 3 &= 2 + S(S(S(0))) \\[6pt]
&= S(2 + S(S(0))) \\[6pt]
&= S(S(2 + S(0))) \\[6pt]
&= S(S(S(2 + 0))) \\[6pt]
&= S(S(S(2)))
\end{align}
\]

Como \(S(S(S(2)))\) é, por definição, o número natural obtido a partir de 2 aplicando a função sucessor três vezes, o valor final coincide com o número natural 5.

O resultado do cálculo é \(2 + 3 = 5\).
