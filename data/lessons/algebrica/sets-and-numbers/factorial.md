# Fatorial

## Definição

O fatorial de um número inteiro não negativo \(n\), escrito \(n!\), é o produto de todos os números inteiros positivos de 1 até \(n\):

\[
\begin{align}
n! &= n \cdot (n-1) \cdot (n-2) \cdot \ldots \cdot 2 \cdot 1 \\\\[6pt]
&= n \cdot (n-1)!
\end{align}
\]

Por exemplo, o fatorial de 4 é calculado da seguinte forma:

\[
4! = 4 \cdot 3 \cdot 2 \cdot 1 = 24
\]

Por convenção, o fatorial de 0 é igual a 1.

O fatorial também pode ser expresso por meio de uma função recursiva definida por casos:

\[
n! =
\begin{cases}
n \cdot (n-1)! & \text{se } n \in \mathbb{N},\ n > 0 \\\\[6pt]
1 & \text{se } n = 0
\end{cases}
\]

A mesma definição pode ser escrita de forma mais compacta usando o símbolo de produtório \(\prod\), em que o índice \(k\) varia de 1 até \(n\):

\[
n! =
\begin{cases}
\displaystyle\prod_{k=1}^{n} k & \text{se } n \in \mathbb{N},\ n > 0 \\\\[6pt]
1 & \text{se } n = 0
\end{cases}
\]

O fatorial é usado para calcular o coeficiente binomial, que representa o número de maneiras de selecionar uma determinada quantidade de elementos de um conjunto maior.

-
## Simplificando razões entre fatoriais

Suponha que sejam dados dois números inteiros não negativos \(n\) e \(k\), com \(n > k\), e que se queira calcular a seguinte razão:

\[
\frac{n!}{(n-k)!}
\]

O denominador cancela os fatores de \((n-k)\) até 1, deixando \(k\) fatores no numerador.

\[
\frac{n!}{(n-k)!} = n \cdot (n-1) \cdot \ldots \cdot (n-k+1)
\]

Considere a razão entre \(7!\) e \(4!\). Os fatores de 4 até 1 aparecem tanto no numerador quanto no denominador e, portanto, se cancelam. O que resta no numerador é o produto dos números inteiros de 7 até 5, que é igual a 210:

\[
\frac{7!}{4!} = \frac{7 \cdot 6 \cdot 5 \cdot 4 \cdot 3 \cdot 2 \cdot 1}{4 \cdot 3 \cdot 2 \cdot 1} = 7 \cdot 6 \cdot 5 = 210
\]


## Fatorial na combinatória

Na combinatória, \(n!\) conta as permutações possíveis de \(n\) objetos. Por exemplo, com \(n = 3\) objetos há \(3! = 6\) permutações possíveis:

\[
\begin{array}{rrrr}
& o_1 & o_2 & o_3 \\\\[6pt]
\hline
& 1 & 2 & 3 \\\\[6pt]
& 1 & 3 & 2 \\\\[6pt]
& 2 & 1 & 3 \\\\[6pt]
& 2 & 3 & 1 \\\\[6pt]
& 3 & 1 & 2 \\\\[6pt]
& 3 & 2 & 1
\end{array}
\]

Se a ordem da seleção não importa, muitas dessas ordenações se tornam equivalentes. Escolher os objetos \(1, 2, 3\) é o mesmo que escolher \(3, 2, 1\) ou qualquer outro arranjo dos mesmos três elementos. Como cada grupo de \(k\) elementos pode ser arranjado de \(k!\) maneiras diferentes, dividir por \(k!\) elimina essas repetições e fornece o coeficiente binomial:

\[
\binom{n}{k} = \frac{n!}{k! \\, (n-k)!}
\]


## Uma identidade útil envolvendo o fatorial

Partindo da definição recursiva \(n! = n \cdot (n-1)!\) e substituindo-a no denominador da fração \(n/n!\), o fator \(n\) se cancela e obtemos a seguinte identidade, frequentemente útil para simplificar expressões que envolvem fatoriais:

\[
\frac{n}{n!} = \frac{n}{n \cdot (n-1)!} = \frac{1}{(n-1)!}
\]

Uma aplicação típica é a dedução da média da distribuição de Poisson ou a reescrita de coeficientes binomiais de uma forma mais simples.


## Relação entre o fatorial e a função gama

A função gama pode ser vista como a extensão natural do fatorial. Enquanto o fatorial é definido apenas nos números naturais, a função gama é definida para todo valor real positivo. Para qualquer \(c \in \mathbb{R}^+\), a função gama é definida pela seguinte integral:

\[
\Gamma\(c\) = \int_{0}^{+\infty} x^{c - 1} e^{-x} \\, dx
\]

Para argumentos inteiros, a função gama coincide com o fatorial, como mostra a identidade abaixo:

\[
\Gamma(n) = (n - 1)!
\]

Assim, o fatorial pode ser visto como a restrição discreta da função gama aos números naturais.

> A função gama também aparece na distribuição Beta, em que fornece a constante de normalização que faz a probabilidade total integrar até um.


## Aproximação de Stirling

A aproximação de Stirling é usada para estimar \(n!\) para valores grandes de \(n\) quando a multiplicação direta de todos os fatores não é prática. Ela fornece a seguinte forma assintótica:

\[
n! \approx \sqrt{2\pi n} \left(\frac{n}{e}\right)^n
\]

Essa aproximação é necessária porque o fatorial cresce mais rápido do que tanto as funções polinomiais quanto as exponenciais. Já para valores relativamente pequenos, ele pode ultrapassar \(10^6\), enquanto \(2^n\) ainda está em torno de \(10^3\).

| \(n\) | Polinomial \(n^2\) | Exponencial \(2^n\) | Fatorial \(n!\) |
|--------|---------------------|----------------------|-------------------|
| 2 | 4 | 4 | 2 |
| 5 | 25 | 32 | 120 |
| 10 | 100 | 1.024 | 3.628.800 |
| 15 | 225 | 32.768 | ~1,308 trilhão |

A razão entre \(n!\) e sua aproximação de Stirling tende a 1 à medida que \(n\) cresce sem limite:

\[
\lim_{n \to \infty} \frac{n!}{\sqrt{2\pi n}\left(\dfrac{n}{e}\right)^n} = 1
\]

Essa aproximação se torna cada vez mais precisa à medida que \(n\) cresce. Em \(n = 10\), o valor exato \(10! = 3.628.800\) se compara com a estimativa de Stirling de aproximadamente \(3.598.696\), um erro abaixo de \(1\\%\), enquanto para \(n > 100\) o erro relativo cai para menos de \(0,1\\%\). Outra forma de expressar a aproximação é introduzindo um termo de correção:

\[
n! \approx \sqrt{2\pi n} \left(\frac{n}{e}\right)^n \left(1 + \frac{1}{12n}\right)
\]

> A aproximação de Stirling é usada na análise assintótica de coeficientes binomiais. Para qualquer base \(a > 1\), o fatorial \(n!\) sempre domina a exponencial \(a^n\), ou seja, \(\lim_{n \to \infty} a^n/n! = 0\).
