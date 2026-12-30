# Corpos


## Definição

Um corpo é uma estrutura algébrica na qual as operações de adição e multiplicação são ambas totalmente invertíveis, com a única exceção de que a divisão por zero é excluída. O conceito surge quando se observa que certos sistemas numéricos, como os números racionais, os números reais e os números complexos, permitem não apenas adição e subtração, mas também multiplicação e divisão por qualquer elemento não nulo, com todas as regras algébricas esperadas em vigor.

Formalmente, um corpo é um conjunto \(F\) juntamente com duas operações binárias \(+\) e \(\cdot\) que satisfazem os seguintes axiomas:

- \((F, +)\) é um grupo abeliano. O elemento neutro aditivo é denotado por 0, e o inverso aditivo de um elemento \(a \in F\) é denotado por \(-a.\)

- \((F \setminus \{0\}, \cdot)\) é um grupo abeliano. O elemento neutro multiplicativo é denotado por 1, e o inverso multiplicativo de um elemento não nulo \(a\) é denotado por \(a^{-1}.\)

- A multiplicação distribui-se sobre a adição: para todos \(a, b, c \in F\), tem-se \(a \cdot (b + c) = a \cdot b + a \cdot c\).

> A exigência de que \(0 \neq 1\) está incluída implicitamente ao se excluir o 0 do grupo multiplicativo, e garante que o conjunto trivial \(\{0\}\) não se qualifique como corpo. Um corpo é, portanto, um anel comutativo com unidade no qual todo elemento não nulo é invertível. Todo corpo é um anel, mas um anel geralmente não é um corpo.

## Propriedades

Várias propriedades decorrem diretamente dos axiomas anteriores. Para qualquer \(a \in F\), a multiplicação por zero satisfaz \(a \cdot 0 = 0\). Isso não é assumido, mas deduzido: escreve-se \(a \cdot 0 = a \cdot (0 + 0) = a \cdot 0 + a \cdot 0\) e então cancela-se \(a \cdot 0\) de ambos os lados usando a estrutura do grupo aditivo.

Um corpo não contém divisores de zero. Se \(a \cdot b = 0\) e \(a \neq 0\), então \(a\) é invertível e obtém-se \(b = a^{-1} \cdot (a \cdot b) = a^{-1} \cdot 0 = 0\). Isso significa que em um corpo o produto de dois elementos não nulos é sempre não nulo, o que é a propriedade que torna possível o cancelamento em toda a álgebra. As estruturas aditiva e multiplicativa interagem por meio da identidade:

\[
(-a) \cdot b = a \cdot (-b) = -(a \cdot b)
\]

A expressão vale para todos \(a, b \in F\). Em particular, o produto de dois elementos negativos é positivo no sentido de que:

 \[(-a) \cdot (-b) = a \cdot b\]

uma consequência dos axiomas e não uma convenção.

## Hierarquia algébrica

Um grupo é a mais elementar das estruturas algébricas. Consiste em um conjunto equipado com uma única operação binária que satisfaz fechamento, associatividade, existência de um elemento neutro e existência de inversos.

Quando uma segunda operação é introduzida e exige-se que ela se distribua sobre a primeira, mas sem exigir que essa segunda operação admita inversos, o resultado é um anel. Os inteiros \(\mathbb{Z}\) são o exemplo canônico. Todo inteiro tem um inverso aditivo, mas a maioria dos inteiros não tem inverso multiplicativo dentro do próprio \(\mathbb{Z}\), pois \(2^{-1}\) não pertence a \(\mathbb{Z}\).

Um corpo é obtido impondo-se uma exigência adicional a um anel comutativo com unidade, a saber, que todo elemento não nulo seja invertível em relação à multiplicação. As três estruturas formam, assim, uma cadeia de rigidez crescente:

- Um grupo carrega uma operação com inversos.
- Um anel carrega duas operações, com inversos garantidos apenas para a adição.
- Um corpo carrega duas operações, com inversos garantidos tanto para a adição quanto para todos os elementos não nulos sob multiplicação.

> Os números racionais \(\mathbb{Q}\), os números reais \(\mathbb{R}\) e os números complexos \(\mathbb{C}\) são todos corpos. Os inteiros \(\mathbb{Z}\), por outro lado, formam um anel, mas não um corpo, pois a divisão não é fechada dentro deles.

## Exemplos

O conjunto \(\mathbb{Q}\) dos números racionais, equipado com a adição e a multiplicação usuais, é o menor corpo que contém os inteiros. Todo número racional não nulo \(p/q\) tem um inverso multiplicativo \(q/p\), e todos os axiomas de corpo são satisfeitos.

O conjunto \(\mathbb{R}\) dos números reais é um corpo que estende \(\mathbb{Q}\). Ele admite uma ordenação compatível com sua estrutura algébrica, uma propriedade que o distingue dentro da família dos corpos e que é responsável por muitos dos conceitos analíticos construídos sobre ele.

O conjunto \(\mathbb{C}\) dos números complexos é um corpo que estende \(\mathbb{R}\). Diferentemente de \(\mathbb{R}\), ele é algebricamente fechado: todo polinômio não constante com coeficientes em \(\mathbb{C}\) tem pelo menos uma raiz em \(\mathbb{C}\), resultado conhecido como teorema fundamental da álgebra.


Para qualquer primo \(p\), o conjunto \(\mathbb{Z}/p\mathbb{Z} = \{0, 1, \ldots, p-1\}\) equipado com a adição e a multiplicação módulo \(p\) é um corpo, comumente denotado por \(\mathbb{F}_p\). Este é um corpo finito: contém exatamente \(p\) elementos. A primalidade de \(p\) é essencial. Em \(\mathbb{Z}/6\mathbb{Z}\), por exemplo, os elementos 2 e 3 satisfazem \(2 \cdot 3 = 0\), de modo que nenhum deles é invertível, e a estrutura deixa de ser um corpo.

> Corpos finitos existem apenas quando o número de elementos é uma potência de primo \(p^n\), para algum primo \(p\) e inteiro positivo \(n\). Para cada potência de primo desse tipo existe, a menos de isomorfismo, exatamente um corpo finito, denotado por \(\mathbb{F}_{p^n}\) ou \(\text{GF}(p^n)\).

## Subcorpos e extensões de corpos

Um subconjunto \(K \subseteq F\) é chamado de subcorpo de \(F\) se \(K\) é ele próprio um corpo sob as operações herdadas de \(F\). Equivalentemente, \(K\) é um subcorpo de \(F\) se contém 0 e 1, e é fechado sob adição, negação, multiplicação e tomada de inversos multiplicativos de elementos não nulos. Os números racionais \(\mathbb{Q}\) formam um subcorpo de \(\mathbb{R}\), que por sua vez é um subcorpo de \(\mathbb{C}\). Essas inclusões definem uma cadeia de corpos:

\[
\mathbb{Q} \subseteq \mathbb{R} \subseteq \mathbb{C}
\]

Quando \(K\) é um subcorpo de \(F\), diz-se que \(F\) é uma extensão de corpos de \(K\), escrita \(F/K\). Dessa perspectiva, \(\mathbb{C}/\mathbb{R}\) é uma extensão de corpos, e \(\mathbb{C}\) pode ser estudado como um espaço vetorial bidimensional sobre \(\mathbb{R}\) com base \(\{1, i\}\). A dimensão de \(F\) considerada como espaço vetorial sobre \(K\) é chamada de grau da extensão e é denotada por \([F : K]\). Neste exemplo, \([\mathbb{C} : \mathbb{R}] = 2\).

## Característica de um corpo

Todo corpo \(F\) tem um inteiro não negativo associado, chamado de sua característica, que mede quantas vezes o elemento neutro multiplicativo deve ser somado a si mesmo antes de se atingir o zero. Formalmente, a característica de \(F\) é o menor inteiro positivo \(n\) tal que:

\[
\underbrace{1 + 1 + \cdots + 1}_{n} = 0
\]

Se tal \(n\) não existe, a característica é definida como 0. A característica de um corpo é sempre zero ou um número primo. Se a característica fosse um número composto \(n = ab\) com \(1 < a, b < n\), poder-se-ia escrever:

\[
0 = \underbrace{1 + \cdots + 1}_{n} = \left(\underbrace{1 + \cdots + 1}_{a}\right) \cdot \left(\underbrace{1 + \cdots + 1}_{b}\right)
\]

Como um corpo não tem divisores de zero, um dos dois fatores teria de ser zero, contradizendo a minimalidade de \(n\). Os corpos \(\mathbb{Q}\), \(\mathbb{R}\) e \(\mathbb{C}\) têm todos característica zero. O corpo finito \(\mathbb{F}_p\) tem característica \(p\).

## Homomorfismos de corpos

Um homomorfismo de corpos é uma função \(\varphi : F \to K\) entre dois corpos que preserva ambas as operações: para todos \(a, b \in F\) vale:

\[\varphi(a + b) = \varphi(a) + \varphi(b)\]
\[\varphi(a \cdot b) = \varphi(a) \cdot \varphi(b)\]

Temos que \(\varphi(1_F) = 1_K\). Todo homomorfismo de corpos é necessariamente injetor. Para ver isso, note que seu núcleo é um ideal de \(F\):

\[\ker(\varphi) = \{a \in F : \varphi(a) = 0\}\]

Como \(F\) é um corpo, seus únicos ideais são \(\{0\}\) e o próprio \(F\), e a condição \(\varphi(1) = 1 \neq 0\) descarta a segunda possibilidade. Um homomorfismo de corpos bijetor é chamado de isomorfismo de corpos. Dois corpos são isomorfos, escrito \(F \cong K\), se existe um isomorfismo entre eles. Corpos isomorfos são algebricamente indistinguíveis: compartilham todas as propriedades que dependem apenas dos axiomas de corpo.

> Uma função é injetora, ou um a um, se elementos distintos do domínio são levados a elementos distintos do contradomínio: \(\varphi(a) = \varphi(b)\) implica \(a = b\). Uma função é bijetora se é ao mesmo tempo injetora e sobrejetora, ou seja, é um a um e todo elemento do contradomínio é imagem de pelo menos um elemento do domínio.
