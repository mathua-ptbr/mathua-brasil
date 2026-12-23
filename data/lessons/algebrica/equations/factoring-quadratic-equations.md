# Fatoração de Equações do 2º Grau


## Introdução

Uma equação do 2º grau na forma geral é escrita como:

\[
ax^{2}+bx+c = 0, \qquad a \neq 0
\]

Fatorar a equação significa reescrever o lado esquerdo como um produto de fatores lineares com as mesmas raízes. Quando o discriminante \(\Delta = b^2 - 4ac\) é não negativo, a equação admite duas raízes reais \(x_1\) e \(x_2\), e vale a seguinte identidade:

\[
ax^{2}+bx+c = a(x-x_1)(x-x_2) \tag{1}
\]

As raízes podem coincidir quando \(\Delta = 0\), caso em que a fatoração se reduz a \(a(x-x_0)^2\). Quando \(\Delta < 0\), o polinômio é irredutível sobre \(\mathbb{R}\) e admite fatoração apenas sobre \(\mathbb{C}\), onde as duas raízes são complexas conjugadas.

## Dedução

Considere o polinômio do 2º grau associado à equação:

\[
P(x) = ax^2 + bx + c
\]

Como \(a \neq 0\), o coeficiente líder pode ser colocado em evidência:

\[
P(x) = a\left(x^2 + \frac{b}{a}x + \frac{c}{a}\right)
\]

Os coeficientes do polinômio mônico dentro dos parênteses estão ligados às raízes pelas relações de Girard:

\[
x_1 + x_2 = -\frac{b}{a}, \qquad x_1 \cdot x_2 = \frac{c}{a}
\]

Substituindo essas expressões no polinômio, obtemos:

\[\begin{align}
P(x) &= a\left[x^2 - (x_1+x_2)\\,x + x_1 x_2\right] \\\\[6pt]
&= a\left(x^2 - x_1 x - x_2 x + x_1 x_2\right) \\\\[6pt]
&= a\left[x(x-x_1) - x_2(x-x_1)\right] \\\\[6pt]
&= a(x-x_1)(x-x_2)
\end{align}\]

Isso estabelece a identidade \((1)\). As raízes da equação são recuperadas igualando cada fator linear a zero:

\[x - x_1 = 0 \\;\Rightarrow\\; x = x_1\]
\[x - x_2 = 0 \\;\Rightarrow\\; x = x_2\]

> A fatoração acima é exata e decorre diretamente dos valores das raízes. Quando as raízes não são conhecidas de antemão, elas são obtidas pela fórmula de Bhaskara e substituídas em \((1)\). Uma abordagem alternativa, útil quando os coeficientes são inteiros e as raízes são racionais, é o método AC, que fatora o polinômio sem calcular explicitamente o discriminante.

## Exemplo 1

Considere um polinômio com raízes inteiras:

\[
x^{2} - 4x + 3
\]

Aqui \(a=1\), então a identidade \((1)\) se reduz a \((x-x_1)(x-x_2)\). As raízes podem ser encontradas por inspeção, procurando dois números cuja soma é 4 e cujo produto é 3. O par \((1,\\,3)\) satisfaz ambas as condições, e a fatoração é:

\[
x^{2} - 4x + 3 = (x-1)(x-3)
\]

A equação associada tem soluções \(x_1 = 1\) e \(x_2 = 3\).

## Exemplo 2

Considere um polinômio cujo coeficiente líder é diferente de um:

\[
2x^{2} - 7x + 3
\]

O discriminante é \(\Delta = 49 - 24 = 25\), então as raízes são reais e distintas. Aplicando a fórmula de Bhaskara:

\[
x = \frac{7 \pm 5}{4}
\]

o que dá \(x_1 = 3\) e \(x_2 = \frac{1}{2}\).

Substituindo esses valores em \((1)\) com \(a = 2\):

\[
2x^{2} - 7x + 3 = 2(x-3)\left(x-\tfrac{1}{2}\right) = (x-3)(2x-1)
\]

> O fator 2 foi absorvido no segundo termo linear para produzir uma fatoração com coeficientes inteiros.

## Exemplo 3

Considere um polinômio cujo discriminante se anula, de modo que as duas raízes coincidem:

\[
x^{2} - 6x + 9
\]

O discriminante é \(\Delta = 36 - 36 = 0\), e a raiz única é \(x_0 = 3\). A fatoração é:

\[
x^{2} - 6x + 9 = (x-3)^{2}
\]

Isso é consistente com a identidade \((1)\), em que \(x_1 = x_2 = x_0\).

## Exemplo 4

Considere um polinômio cujo discriminante é negativo, de modo que o polinômio é irredutível sobre \(\mathbb{R}\):

\[
x^{2} + 2x + 5
\]

O discriminante é \(\Delta = 4 - 20 = -16\), e as raízes são o par de complexos conjugados \(x_{1,2} = -1 \pm 2i\).

A fatoração vale apenas sobre \(\mathbb{C}\):

\[
x^{2} + 2x + 5 = (x + 1 - 2i)(x + 1 + 2i)
\]
