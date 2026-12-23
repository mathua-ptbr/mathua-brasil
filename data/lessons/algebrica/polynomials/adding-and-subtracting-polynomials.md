# Adição e Subtração de Polinômios


## Definição e propriedades básicas

Seja \( R \) um anel comutativo e \( R[x] \) o anel de polinômios em uma indeterminada sobre \( R \). Considere dois polinômios \( P(x) \) e \( Q(x) \), em que quaisquer coeficientes ausentes são considerados iguais a zero:

\[
P(x) = \sum_{k=0}^{n} a_k x^k
\]

\[
Q(x) = \sum_{k=0}^{m} b_k x^k
\]

A adição é realizada somando os coeficientes dos termos de mesmo grau:

\[
P(x) + Q(x) = \sum_{k=0}^{\max(n,m)} (a_k + b_k)\, x^k
\]

Essa operação é a soma de Cauchy das sequências de coeficientes de \( P \) e \( Q \), o que garante que a adição de polinômios esteja bem definida e seja independente da representação escolhida para cada polinômio. O resultado é novamente um polinômio, e \( R[x] \) forma um grupo abeliano em relação à adição.

> Um grupo abeliano é um conjunto munido de uma operação binária que é comutativa, associativa, admite elemento neutro e associa um inverso a cada elemento. O par \( (R[x], +) \) satisfaz todas as quatro condições, com o polinômio nulo como elemento neutro e \( -P(x) \) como inverso de \( P(x) \).

A subtração é definida de forma análoga, com cada coeficiente \( b_k \) substituído por \( -b_k \):

\[
P(x) - Q(x) = \sum_{k=0}^{\max(n,m)} (a_k - b_k)\, x^k
\]

O grau do resultado depende de os termos dominantes se cancelarem ou não. Denotando \( \deg P = n \) e \( \deg Q = m \), a cota geral é:

\[
\deg\bigl(P(x) \pm Q(x)\bigr) \leq \max\{n,\, m\}
\]

Se \( n \neq m \), o termo dominante do polinômio de maior grau não tem termo correspondente para cancelar, e o grau do resultado é exatamente \( \max\{n,\, m\} \). Quando \( n = m \), o grau pode diminuir: na adição, o termo dominante se cancela sempre que \( a_n + b_n = 0 \); na subtração, sempre que \( a_n = b_n \). Se todos os termos se cancelarem, o resultado é o polinômio nulo, ao qual o grau


## Adição e subtração termo a termo

A forma de somatório apresentada acima admite uma contrapartida computacional concreta, na qual os dois polinômios são escritos na forma padrão e os coeficientes dos termos de mesmo grau são combinados diretamente. Esse é o procedimento usado na prática sempre que uma soma ou diferença precisa ser calculada à mão.

Dados dois polinômios \( P(x) \) e \( Q(x) \), a soma é obtida em três etapas: organizar ambos os polinômios em ordem decrescente de grau, alinhar os termos de mesmo grau e somar os coeficientes correspondentes. Os termos ausentes são tratados como tendo coeficiente zero, de modo que todo grau de 0 até \( \max\{\deg P,\, \deg Q\} \) esteja representado. Considere os seguintes polinômios:

\[ P(x) = 4x^3 + 2x - 7 \]

\[ Q(x) = x^3 - 5x^2 + 3 \]

O polinômio \( P(x) \) não contém termo de grau 2 e \( Q(x) \) não contém termo de grau 1. A forma alinhada torna explícitos os coeficientes ausentes:

\[
\begin{align}
P(x) &= 4x^3 + 0\,x^2 + 2x - 7 \\[6pt]
Q(x) &= x^3 - 5x^2 + 0\,x + 3
\end{align}
\]

A soma é então calculada somando os coeficientes coluna por coluna:

\[
\begin{align}
P(x) + Q(x)
  &= (4+1)\,x^3 + (0-5)\,x^2 + (2+0)\,x + (-7+3) \\[6pt]
  &= 5x^3 - 5x^2 + 2x - 4
\end{align}
\]

A subtração segue o mesmo procedimento, com os coeficientes de \( Q(x) \) substituídos por seus opostos antes da combinação coluna por coluna. De forma equivalente, pode-se escrever \( P(x) - Q(x) = P(x) + (-Q(x)) \) e aplicar a regra de adição. A diferença dos dois polinômios acima é:

\[
\begin{align}
P(x) - Q(x)
  &= (4-1)\,x^3 + (0+5)\,x^2 + (2-0)\,x + (-7-3) \\[6pt]
  &= 3x^3 + 5x^2 + 2x - 10
\end{align}
\]

> O layout em colunas não é uma definição separada, mas uma conveniência de notação. Ele corresponde exatamente à forma de somatório \( \sum (a_k \pm b_k)\, x^k \), com a convenção de que qualquer coeficiente ausente na forma padrão de um polinômio é considerado igual a zero.


## Propriedades da adição e subtração de polinômios

A adição de polinômios herda suas propriedades estruturais diretamente da adição do anel subjacente \( R \). Como a soma é definida coeficiente a coeficiente, toda propriedade que vale para \( + \) em \( R \) se transfere para \( + \) em \( R[x] \). As quatro propriedades abaixo caracterizam \( (R[x], +) \) como um grupo abeliano. A primeira propriedade é a comutatividade. Para todo par de polinômios \( P(x) \) e \( Q(x):\)

\[
P(x) + Q(x) = Q(x) + P(x)
\]

A segunda propriedade é a associatividade. Para toda terna \( P(x) \), \( Q(x) \), \( R(x) \):

\[
\bigl(P(x) + Q(x)\bigr) + R(x) = P(x) + \bigl(Q(x) + R(x)\bigr)
\]

A terceira propriedade é a existência de um elemento neutro. O polinômio nulo, denotado 0, satisfaz:

\[
P(x) + 0 = P(x)
\]

A quarta propriedade é a existência de um inverso aditivo. Para todo polinômio \( P(x) = \sum_{k=0}^{n} a_k x^k \), o polinômio obtido ao negar cada coeficiente,

\[
-P(x) = \sum_{k=0}^{n} (-a_k)\, x^k
\]

satisfaz \( P(x) + \bigl(-P(x)\bigr) = 0 \). A subtração é então definida como a adição do inverso aditivo:

\[
P(x) - Q(x) = P(x) + \bigl(-Q(x)\bigr)
\]

Essa definição faz da subtração uma operação derivada, e não primitiva. Como consequência, a subtração não é comutativa nem associativa: em geral \( P(x) - Q(x) \neq Q(x) - P(x) \), e \( \bigl(P(x) - Q(x)\bigr) - R(x) \neq P(x) - \bigl(Q(x) - R(x)\bigr) \).

Uma propriedade adicional diz respeito à interação com a multiplicação. A multiplicação de polinômios distribui-se sobre a adição, tanto à esquerda quanto à direita:

\[
\begin{align}
P(x) \cdot \bigl(Q(x) + R(x)\bigr) &= P(x)\,Q(x) + P(x)\,R(x) \\[6pt]
\bigl(P(x) + Q(x)\bigr) \cdot R(x) &= P(x)\,R(x) + Q(x)\,R(x)
\end{align}
\]

Juntamente com a estrutura de grupo abeliano de \( (R[x], +) \), a distributividade é o que faz de \( R[x] \) um anel. Quando \( R \) é comutativo, \( R[x] \) também é comutativo, e as duas leis distributivas coincidem.


## Polinômios em várias indeterminadas

A construção se estende naturalmente a polinômios em mais de uma indeterminada. Seja \( R \) um anel comutativo e \( R[x_1, \dots, x_n] \) o anel de polinômios em \( n \) indeterminadas sobre \( R \). Um polinômio nesse anel é uma soma finita de monômios da forma:

\[
a_{\alpha}\, x_1^{\alpha_1} x_2^{\alpha_2} \cdots x_n^{\alpha_n}
\]

O vetor de expoentes \( \alpha = (\alpha_1, \dots, \alpha_n) \) é um multi-índice de inteiros não negativos, e \( a_{\alpha} \in R \) é o coeficiente associado a esse multi-índice. Usando a notação de multi-índices, um polinômio \( P(x_1, \dots, x_n) \) é escrito de forma compacta como:

\[
P(x_1, \dots, x_n) = \sum_{\alpha} a_{\alpha}\, x^{\alpha}
\]

A soma percorre um conjunto finito de multi-índices, e \( x^{\alpha} \) denota o monômio \( x_1^{\alpha_1} \cdots x_n^{\alpha_n} \).

A adição é definida combinando os coeficientes dos monômios com o mesmo multi-índice. Dados dois polinômios,

\[
P(x_1, \dots, x_n) = \sum_{\alpha} a_{\alpha}\, x^{\alpha}
\]

\[
Q(x_1, \dots, x_n) = \sum_{\alpha} b_{\alpha}\, x^{\alpha},
\]

sua soma é:

\[
P + Q = \sum_{\alpha} (a_{\alpha} + b_{\alpha})\, x^{\alpha}
\]

A subtração é definida de forma análoga, com cada coeficiente \( b_{\alpha} \) substituído por \( -b_{\alpha} \). O procedimento é idêntico ao caso univariado: apenas a indexação muda, com multi-índices substituindo expoentes inteiros únicos.

> Dois monômios são combinados apenas quando têm expoentes idênticos em todas as indeterminadas. Os monômios \( x_1^2 x_2 \) e \( x_1 x_2^2 \) correspondem a multi-índices distintos, \( (2,1) \) e \( (1,2) \), e portanto não são combinados.

Considere os seguintes polinômios em duas indeterminadas:

\[ P(x, y) = 3x^2 y + 2xy - y^2 + 4 \]

\[ Q(x, y) = x^2 y - xy + 5y^2 - 1 \]

Sua soma é calculada combinando os coeficientes dos monômios de mesmo multi-índice:

\[
\begin{align}
P(x, y) + Q(x, y)
  &= (3+1)\, x^2 y + (2-1)\, xy + (-1+5)\, y^2 + (4-1) \\[6pt]
  &= 4x^2 y + xy + 4y^2 + 3
\end{align}
\]

As propriedades estruturais se transferem sem modificação: \( (R[x_1, \dots, x_n], +) \) é um grupo abeliano, com o polinômio nulo como elemento neutro e \( -P \) como inverso aditivo de \( P \). O contexto multivariado não introduz novos fenômenos algébricos para adição e subtração; a única mudança conceitual é a indexação dos coeficientes por multi-índices em vez de por um único inteiro.


## Exemplo 1

Considere os seguintes polinômios de grau 2:

\[ P(x) = x^2 + 3x - 1 \]

\[ Q(x) = 2x^2 - x + 5 \]

Sua soma é calculada somando os coeficientes dos termos de mesmo grau:

\[
\begin{align}
P(x) + Q(x)
  &= (x^2 + 3x - 1) + (2x^2 - x + 5) \\[6pt]
  &= (1+2)\,x^2 + (3-1)\,x + (-1+5) \\[6pt]
  &= 3x^2 + 2x + 4
\end{align}
\]

Os coeficientes dominantes satisfazem \( 1 + 2 = 3 \neq 0 \), então o termo de grau 2 é preservado. A soma é o polinômio \( 3x^2 + 2x + 4 \), de grau 2.


## Exemplo 2

Considere os seguintes polinômios de grau 2:

\[ P(x) = 2x^2 + 3x - 1 \]

\[ Q(x) = 2x^2 - x + 5 \]

Sua diferença é calculada subtraindo os coeficientes dos termos de mesmo grau:

\[
\begin{align}
P(x) - Q(x)
  &= (2x^2 + 3x - 1) - (2x^2 - x + 5) \\[6pt]
  &= (2-2)\,x^2 + (3+1)\,x + (-1-5) \\[6pt]
  &= 4x - 6
\end{align}
\]

Os dois polinômios têm o mesmo coeficiente dominante, então o termo de grau 2 se cancela e o resultado tem grau 1. Isso ilustra o caso estrito da cota:

\[ \deg(P - Q) < \max\{\deg P,\, \deg Q\} \]

A diferença é o polinômio \( 4x - 6 \), de grau 1.


## Exemplo 3

Considere os seguintes polinômios de graus diferentes:

\[ P(x) = x^2 + 3x - 1 \]

\[ Q(x) = 2x^4 - x + 5 \]

Sua soma é calculada alinhando os coeficientes dos termos de mesmo grau:

\[
\begin{align}
P(x) + Q(x)
  &= (x^2 + 3x - 1) + (2x^4 - x + 5) \\[6pt]
  &= 2x^4 + x^2 + (3-1)\,x + (-1+5) \\[6pt]
  &= 2x^4 + x^2 + 2x + 4
\end{align}
\]

Como os dois polinômios têm graus diferentes, o termo dominante de \( Q(x) \) não tem correspondente em \( P(x) \) e é preservado no resultado. O grau da soma é, portanto, \( \max\{2,\, 4\} = 4 \), e o resultado é o polinômio \( 2x^4 + x^2 + 2x + 4 \).


## Exemplo 4

Considere os seguintes polinômios de grau 3:

\[ P(x) = 2x^3 - 4x^2 + x - 7 \]

\[ Q(x) = 2x^3 - 4x^2 + x - 7 \]

Os dois polinômios são idênticos, então sua diferença é calculada subtraindo cada coeficiente de si mesmo:

\[
\begin{align}
P(x) - Q(x)
  &= (2x^3 - 4x^2 + x - 7) - (2x^3 - 4x^2 + x - 7) \\[6pt]
  &= (2-2)\, x^3 + (-4+4)\, x^2 + (1-1)\, x + (-7+7) \\[6pt]
  &= 0
\end{align}
\]

Todos os coeficientes se cancelam e o resultado é o polinômio nulo. Pela convenção introduzida anteriormente, o grau do polinômio nulo é \( -\infty \), logo:

\[ \deg\bigl(P(x) - Q(x)\bigr) = -\infty \]

Esse é o caso extremo da cota \( \deg(P - Q) \leq \max\{\deg P,\, \deg Q\} \), no qual a diferença perde todos os termos e a desigualdade se torna vazia no lado direito. A convenção \( \deg 0 = -\infty \) garante que a identidade multiplicativa \( \deg(PQ) = \deg P + \deg Q \) continue valendo sem exceção, já que somar \( -\infty \) a qualquer grau finito resulta em \( -\infty \).
