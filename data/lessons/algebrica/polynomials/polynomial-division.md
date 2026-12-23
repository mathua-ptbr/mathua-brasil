# Divisão de Polinômios


## O algoritmo da divisão

Sejam \(P(x)\) e \(D(x)\) polinômios em \(\mathbb{R}[x]\) com \(D(x) \neq 0\). O algoritmo da divisão afirma a existência de polinômios únicos \(Q(x)\) e \(R(x)\) em \(\mathbb{R}[x]\) tais que:

\[
P(x) = Q(x) \cdot D(x) + R(x)
\]

\[
\deg R(x) < \deg D(x) \quad \text{ou} \quad R(x) = 0
\]

- O polinômio \(P(x)\) é chamado de dividendo.
- \(D(x)\) é o divisor.
- \(Q(x)\) é o quociente.
- \(R(x)\) é o resto.

Se \(R(x) = 0\), a divisão é exata e \(D(x)\) divide \(P(x)\) em \(\mathbb{R}[x]\). Esse resultado é diretamente análogo à divisão euclidiana de números inteiros e vale em qualquer anel de polinômios \(F[x]\), em que \(F\) é um corpo. A existência de tal representação pode ser estabelecida por indução sobre \(\deg P\), enquanto a unicidade decorre de um argumento de grau. Suponha que existam duas representações:

\[
\begin{align}
P(x) &= Q_1(x) \cdot D(x) + R_1(x) \\\\[6pt]
     &= Q_2(x) \cdot D(x) + R_2(x)
\end{align}
\]

Subtraindo, obtém-se \((Q_1(x) - Q_2(x)) \cdot D(x) = R_2(x) - R_1(x)\). Se \(Q_1 \neq Q_2\), o lado esquerdo tem grau pelo menos \(\deg D\), enquanto o lado direito satisfaz \(\deg(R_2 - R_1) < \deg D\), uma contradição. Portanto \(Q_1 = Q_2\) e, consequentemente, \(R_1 = R_2\).

> Um anel é uma estrutura algébrica com duas operações, adição e multiplicação, que satisfazem associatividade, distributividade e a existência de inversos aditivos. Um corpo é um anel em que todo elemento não nulo possui inverso multiplicativo. Exemplos comuns de corpos são \(\mathbb{Q}\), \(\mathbb{R}\) e \(\mathbb{C}.\)


Sejam \(P(x)\) e \(D(x)\) polinômios não nulos tais que \(\deg P \geq \deg D\). Os graus do quociente e do resto são os seguintes:

\[
\deg Q(x) = \deg P(x) - \deg D(x)
\]

\[
\deg R(x) < \deg D(x)
\]

Se \(\deg P < \deg D\), então o quociente é o polinômio nulo e o resto é \(P(x)\).

## Propriedades da divisão de polinômios

O algoritmo da divisão dá origem a várias propriedades que decorrem diretamente da unicidade do quociente e do resto, ou do comportamento do grau sob operações com polinômios.

O quociente e o resto são determinados de forma única pelo dividendo e pelo divisor. Dados \(P(x)\) e \(D(x)\) com \(D(x) \neq 0\), existe um único par \((Q(x), R(x))\) que satisfaz a identidade da divisão \(P(x) = Q(x) D(x) + R(x)\) com \(\deg R < \deg D\) ou \(R = 0\). O grau do quociente é determinado pelos graus do dividendo e do divisor:

\[\deg Q(x) = \deg P(x) - \deg D(x)\]
\[\deg P \geq \deg D\]

Quando \(\deg P < \deg D\), o algoritmo produz \(Q(x) = 0\) e \(R(x) = P(x)\). O grau do resto é sempre estritamente menor que o grau do divisor, independentemente do dividendo.

A divisão de polinômios é linear no dividendo. Dados dois polinômios \(P_1(x)\) e \(P_2(x)\), e constantes \(\alpha, \beta \in \mathbb{R}\), a divisão de \(\alpha P_1(x) + \beta P_2(x)\) por \(D(x)\) resulta em:

\[
\alpha P_1(x) + \beta P_2(x) = \big(\alpha Q_1(x) + \beta Q_2(x)\big) D(x) + \big(\alpha R_1(x) + \beta R_2(x)\big)
\]

em que \(Q_i\) e \(R_i\) são o quociente e o resto da divisão de \(P_i\) por \(D\). A linearidade reduz a divisão de uma soma de polinômios à divisão de cada termo separadamente.

A divisão é invariante sob multiplicação do divisor por uma constante não nula. Dado \(\lambda \in \mathbb{R}\) com \(\lambda \neq 0\), dividir \(P(x)\) por \(\lambda D(x)\) produz o quociente \(Q(x)/\lambda\) e o mesmo resto \(R(x)\). A relação \(P(x) = Q(x) D(x) + R(x)\) não é, portanto, afetada por reescalar o divisor, a menos de um reescalonamento correspondente do quociente.

> O anel de polinômios \(\mathbb{R}[x]\), munido do algoritmo da divisão, é um exemplo de anel euclidiano. A função grau desempenha o papel da valoração euclidiana, e a existência de uma divisão com resto satisfazendo \(\deg R < \deg D\) é precisamente o que caracteriza a estrutura euclidiana no contexto dos polinômios.

## Divisão longa de polinômios

O algoritmo da divisão longa consiste em dividir repetidamente o termo líder do resto atual pelo termo líder de \(D(x)\), subtrair o produto resultante e continuar esse processo até que o grau do resto seja menor que o de \(D(x)\). O procedimento pode ser resumido nas seguintes etapas:

- Divida o termo líder do dividendo atual pelo termo líder de \(D(x)\) para determinar o próximo termo de \(Q(x)\).
- Multiplique esse termo por \(D(x)\) e subtraia o resultado do dividendo atual.
- Repita essas etapas até que o grau da expressão restante seja estritamente menor que \(\deg D(x)\).

> Quando o divisor é um polinômio linear da forma \(x - c\), o procedimento pode ser realizado de forma mais eficiente usando o método de Briot-Ruffini, que reduz o cálculo a operações apenas sobre os coeficientes.

## Exemplo 1

Considere os polinômios \(P(x) = x^3 + 2x^2 - x - 2\) e \(D(x) = x - 1\). O método descrito acima é aplicado para calcular o quociente e o resto da divisão de \(P(x)\) por \(D(x)\):

\[
P(x) = x^3 + 2x^2 - x - 2
\]

\[
D(x) = x - 1
\]

A tabela da divisão é construída com os termos organizados em ordem decrescente de grau:

\[
\begin{array}{rrrr|rr}
+x^3 & +2x^2 & -x & -2 & +x & -1 \\\\
\\\\
\end{array}
\]

Dividindo o termo líder \(x^3\) por \(x\), obtém-se \(x^2\). Multiplicando \(x^2\) por \(D(x) = x - 1\) e subtraindo o resultado, tem-se:

\[
\begin{array}{rrrr|rr}
+x^3 & +2x^2 & -x & -2 & +x & -1 \\\\
-x^3 & +x^2 &     &    & x^2 &    \\\\
\text{//} & +3x^2 & -x & -2 & &
\end{array}
\]

Dividindo \(3x^2\) por \(x\), obtém-se \(3x\). Multiplicando e subtraindo como antes, produz-se:

\[
\begin{array}{rrrr|rr}
+x^3 & +2x^2 & -x & -2 & +x & -1 \\\\
-x^3 & +x^2 &     &    & x^2 & +3x \\\\
\text{//} & +3x^2 & -x & -2 & & \\\\
     & -3x^2 & +3x &    & & \\\\
\text{//} & \text{//} & +2x & -2 & &
\end{array}
\]

Dividindo \(2x\) por \(x\), obtém-se 2. Multiplicando e subtraindo, completa-se o processo:

\[
\begin{array}{rrrr|rr}
+x^3 & +2x^2 & -x & -2 & +x & -1 \\\\
-x^3 & +x^2 &     &    & x^2 & +3x+2 \\\\
\text{//} & +3x^2 & -x & -2 & & \\\\
     & -3x^2 & +3x &    & & \\\\
\text{//} & \text{//} & +2x & -2 & & \\\\
     &      & -2x & +2 & & \\\\
     &      & \text{//} & 0 & &
\end{array}
\]

O resto é zero, então a divisão é exata. O quociente e o resto são:

\[
Q(x) = x^2 + 3x + 2 \qquad R(x) = 0
\]

A fatoração de \(P(x)\) é, portanto:

\[
x^3 + 2x^2 - x - 2 = (x^2 + 3x + 2)(x - 1)
\]


## Exemplo 2

O exemplo a seguir ilustra um caso em que a divisão não é exata: o resto \(R(x)\) é um polinômio não nulo cujo grau é estritamente menor que \(\deg D(x)\). Considere os polinômios:

\[
P(x) = x^3 + x^2 + x + 2
\]

\[
D(x) = x^2 + 1
\]

A tabela da divisão é construída com os termos organizados em ordem decrescente de grau:

\[
\begin{array}{rrrr|rr}
+x^3 & +x^2 & +x & +2 & +x^2 & +1 \\\\
\\\\
\end{array}
\]

Dividindo \(x^3\) por \(x^2\), obtém-se \(x\). Multiplicando \(x\) por \(D(x)\) e subtraindo o resultado, produz-se:

\[
\begin{array}{rrrr|rr}
+x^3 & +x^2 & +x & +2 & +x^2 & +1 \\\\
\-x^3 &      & -x &    & +x   &    \\\\
\text{//} & +x^2 & \text{//} & +2 & &
\end{array}
\]

Dividindo \(x^2\) por \(x^2\), obtém-se 1. Multiplicando e subtraindo, tem-se:

\[
\begin{array}{rrrr|rr}
+x^3 & +x^2 & +x & +2 & +x^2 & +1 \\\\
\-x^3 &      & -x &    & +x   & +1 \\\\
\text{//} & +x^2 & \text{//} & +2 & & \\\\
     & -x^2 &           & -1 & & \\\\
     & \text{//} &      & +1 & &
\end{array}
\]

O grau do resto 1 é 0, que é estritamente menor que \(\deg D(x) = 2\), então o algoritmo termina. O quociente e o resto são:

\[
Q(x) = x + 1 \qquad R(x) = 1
\]

A divisão pode, portanto, ser escrita como:

\[
x^3 + x^2 + x + 2 = (x + 1)(x^2 + 1) + 1
\]


## O teorema do resto e o teorema do fator

O algoritmo da divisão leva a um resultado que conecta a divisão de polinômios com a avaliação de um polinômio em um ponto específico. O teorema do resto expressa \(P\(c\)\) como o resto da divisão de \(P(x)\) pelo polinômio linear \(x - c\). Seja \(P(x) \in \mathbb{R}[x]\) e \(c \in \mathbb{R}\). Quando \(P(x)\) é dividido por \(x - c\), o resto é igual a \(P\(c\)\).

Aplicando o algoritmo da divisão com divisor \(D(x) = x - c\), e observando que \(\deg D = 1\), o resto \(R(x)\) deve satisfazer \(\deg R < 1\), de modo que \(R(x)\) é uma constante, denotada por \(r\). O algoritmo da divisão fornece:

\[
P(x) = Q(x)(x - c) + r
\]

Substituindo \(x = c\) em ambos os lados, obtém-se:

\[
P\(c\) = Q\(c\)(c - c) + r = 0 + r = r
\]

A identidade \(r = P\(c\)\) estabelece o resultado.

> O teorema do resto oferece um método direto para calcular o valor de um polinômio em um ponto específico sem realizar a divisão completa. O valor \(P\(c\)\) é dado pelo resto da divisão por \(x - c\).


O teorema do fator é uma consequência direta do teorema do resto. Seja \(P(x) \in \mathbb{R}[x]\) e \(c \in \mathbb{R}\). O polinômio \(x - c\) divide \(P(x)\) em \(\mathbb{R}[x]\) se e somente se \(P\(c\) = 0\).

A demonstração decorre diretamente do teorema do resto. Dividindo \(P(x)\) por \(x - c\), obtém-se \(P(x) = Q(x)(x - c) + r\), em que \(r = P\(c\)\). O polinômio \(x - c\) divide \(P(x)\) se e somente se \(r = 0\), o que é equivalente a \(P\(c\) = 0.\)

O teorema do fator estabelece uma correspondência entre as raízes de um polinômio e seus fatores lineares: \(c\) é raiz de \(P(x)\) se e somente se \(x - c\) é um fator de \(P(x)\) em \(\mathbb{R}[x]\).

> Esse princípio fundamenta a fatoração de polinômios sobre um corpo e será explorado mais adiante na seção sobre fatoração de polinômios.


## Exemplo 3

Como aplicação do teorema do resto, considere o polinômio:

\[
P(x) = 2x^3 - 3x^2 + x - 5
\]

e o valor \(c = 2\). De acordo com o teorema, dividir \(P(x)\) por \(x - 2\) resulta em um resto igual a \(P(2)\). Calculando \(P(2)\) diretamente por substituição, obtém-se:

\[
P(2) = 2(2)^3 - 3(2)^2 + (2) - 5 = 16 - 12 + 2 - 5 = 1
\]

O teorema do resto prevê que o resto da divisão de \(P(x)\) por \(x - 2\) é 1. O resultado pode ser verificado usando o método da divisão longa:

\[
\begin{array}{rrrr|rr}
+2x^3 & -3x^2 & +x & -5 & +x & -2 \\\\
\\\\
\end{array}
\]

Dividindo o termo líder \(2x^3\) por \(x\), obtém-se \(2x^2\), que serve como termo inicial do quociente. Multiplicando \(2x^2\) por \(D(x) = x - 2\) e subtraindo o resultado do dividendo, produz-se:

\[
\begin{array}{rrrr|rr}
+2x^3 & -3x^2 & +x & -5 & +x & -2 \\\\
\-2x^3 & +4x^2 &    &    & 2x^2 &    \\\\
\text{//} & +x^2 & +x & -5 & &
\end{array}
\]

Dividindo \(x^2\) por \(x\), obtém-se \(x\). Multiplicando e subtraindo, tem-se:

\[
\begin{array}{rrrr|rr}
+2x^3 & -3x^2 & +x & -5 & +x & -2 \\\\
\-2x^3 & +4x^2 &    &    & 2x^2 & +x \\\\
\text{//} & +x^2 & +x & -5 & & \\\\
      & -x^2 & +2x &    & & \\\\
\text{//} & \text{//} & +3x & -5 & &
\end{array}
\]

Dividindo \(3x\) por \(x\), obtém-se 3. Multiplicando e subtraindo:

\[
\begin{array}{rrrr|rr}
+2x^3 & -3x^2 & +x & -5 & +x & -2 \\\\
-2x^3 & +4x^2 &    &    & 2x^2 & +x+3 \\\\
\text{//} & +x^2 & +x & -5 & & \\\\
      & -x^2 & +2x &    & & \\\\
\text{//} & \text{//} & +3x & -5 & & \\\\
      &      & -3x & +6 & & \\\\
      &      & \text{//} & +1 & &
\end{array}
\]

O resto é 1, confirmando que \(R = P(2) = 1\), de acordo com o teorema do resto. O quociente e o resto são:

\[
Q(x) = 2x^2 + x + 3 \qquad R = 1
\]

A divisão pode, portanto, ser escrita como:

\[
2x^3 - 3x^2 + x - 5 = (2x^2 + x + 3)(x - 2) + 1
\]


## Funções racionais e divisão de polinômios

Quando a divisão de dois polinômios é realizada sem separar o resto, o resultado é representado como uma função racional em que \(D(x) \neq 0\):

\[
F(x) = \frac{P(x)}{D(x)}
\]

Nesse contexto, a divisão de polinômios fornece um método sistemático para decompor \(F(x)\) em uma componente polinomial e uma componente racional própria. Uma função racional própria é aquela em que o numerador tem grau estritamente menor que o denominador:

\[
\frac{P(x)}{D(x)} = Q(x) + \frac{R(x)}{D(x)}
\]

A decomposição é única: a parte polinomial \(Q(x)\) e a parte racional própria \(R(x)/D(x)\) são determinadas de forma única por \(P(x)\) e \(D(x)\), como consequência direta da unicidade do algoritmo da divisão.

A decomposição serve como base para a decomposição em frações parciais, uma técnica que expressa a componente racional própria como uma soma de frações mais simples. O método é amplamente utilizado em integração.

## Divisão de polinômios e o MDC

A divisão de polinômios é a operação básica que fundamenta o cálculo do máximo divisor comum de dois polinômios. Dados \(P(x)\) e \(D(x)\) em \(\mathbb{R}[x]\) com \(D(x) \neq 0\), o máximo divisor comum \(\gcd(P, D)\) é definido como o polinômio de maior grau que divide tanto \(P(x)\) quanto \(D(x)\). O algoritmo de Euclides para polinômios calcula \(\gcd(P, D)\) por meio de divisões sucessivas, em analogia direta com o algoritmo de Euclides para números inteiros. O procedimento baseia-se na seguinte observação. Dividindo \(P(x)\) por \(D(x)\), obtém-se:

\[
P(x) = Q(x) D(x) + R(x)
\]

Os divisores comuns de \(P(x)\) e \(D(x)\) coincidem com os divisores comuns de \(D(x)\) e \(R(x)\). A identidade \(\gcd(P, D) = \gcd(D, R)\) reduz o problema original ao cálculo do MDC de dois polinômios de grau estritamente menor. Iterando a construção, produz-se uma sequência de restos de grau decrescente:

\[
\begin{align}
P(x)     &= Q_1(x) D(x) + R_1(x) \\\\[6pt]
D(x)     &= Q_2(x) R_1(x) + R_2(x) \\\\[6pt]
R_1(x)   &= Q_3(x) R_2(x) + R_3(x) \\\\[6pt]
         &\\;\\;\vdots
\end{align}
\]

A sequência termina quando se atinge um resto \(R_n(x) = 0\). O último resto não nulo \(R_{n-1}(x)\) é o máximo divisor comum de \(P(x)\) e \(D(x)\), determinado a menos de multiplicação por uma constante não nula.

O algoritmo de Euclides para polinômios fornece um método construtivo para testar se dois polinômios compartilham um fator comum, para simplificar expressões racionais e para verificar a coprimalidade. Dois polinômios \(P(x)\) e \(D(x)\) são coprimos em \(\mathbb{R}[x]\) quando \(\gcd(P, D)\) é uma constante não nula.

> O algoritmo de Euclides se estende a um resultado mais forte conhecido como identidade de Bézout: dados \(P(x)\) e \(D(x)\) em \(\mathbb{R}[x]\), existem polinômios \(A(x)\) e \(B(x)\) tais que \(A(x) P(x) + B(x) D(x) = \gcd(P, D)\). Os polinômios \(A(x)\) e \(B(x)\) podem ser reconstruídos acompanhando os coeficientes ao longo das divisões sucessivas do algoritmo.
