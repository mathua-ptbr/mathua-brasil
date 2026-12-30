> Conteúdo adaptado de [Algebrica](https://algebrica.org/cauchy-theorem/), CC BY-NC 4.0

## Introdução

O **Teorema de Cauchy** estabelece uma relação entre as variações de duas funções em um dado intervalo. Especificamente, se \( f(x) \) e \( g(x) \) são [contínuas](<../continuous-functions/>) em um intervalo fechado \([a, b]\) e diferenciáveis em seu interior, com \( g'(x) \neq 0 \), então existe pelo menos um ponto \( c \) em \( (a, b) \) onde a razão de suas [derivadas](<../derivatives>) é igual à razão de suas variações totais ao longo do intervalo:

![Em C, a tangente é paralela à secante que passa por A e B.](/diagrams/algebrica/cauchy-theorem-1.svg)

## Enunciado

O teorema de Cauchy enuncia o seguinte. Sejam \( f(x) \) e \( g(x) \) duas funções tais que:

  * \( f(x) \) e \( g(x) \) são contínuas no intervalo \([a, b]\).
  * \( f(x) \) e \( g(x) \) são diferenciáveis em todo ponto do interior do intervalo.
  * \( g'(x) \neq 0 \) para todo \( x \) no interior de \([a, b]\).


Então, existe pelo menos um ponto \( c \) no interior do intervalo \([a, b]\) tal que:

\[\frac{f' \left(c \right)}{g' \left(c \right)} = \frac{f(b)-f(a)}{g(b)-g(a)} \]

isto é, a razão dos incrementos das funções \( f(x) \) e \( g(x) \) ao longo do intervalo \([a, b]\) é igual à razão de suas respectivas derivadas calculadas em um ponto \( c \) no interior do intervalo.

Fazendo \(g(x) = x\), o teorema de Cauchy se reduz diretamente ao [teorema de Lagrange](<../lagrange-theorem/>). Com \(g'(x) = 1\) e \(g(b) - g(a) = b - a\), a conclusão assume a forma: \[\frac{f'(c)}{1} = \frac{f(b) - f(a)}{b - a} \] O teorema de Lagrange é, portanto, um caso particular do teorema de Cauchy, obtido quando uma das duas funções é a identidade.

##### O teorema de Cauchy fornece a base teórica para a demonstração da [Regra de L'Hôpital](<../hopital-rule/>).

## Demonstração do teorema de Cauchy

Para demonstrar o teorema, defina uma nova função \( \varphi(x) \) onde \( \lambda \) é uma constante a ser determinada:

\[\varphi(x) = f(x)-\lambda g(x) \]

Queremos escolher \( \lambda \) de modo que \( \varphi(a) = \varphi(b) \). A partir dessa condição, obtemos:

\[\lambda = \frac{f(b)-f(a)}{g(b)-g(a)} \]


Agora a função \( \varphi(x) \) é contínua em \([a, b]\) e diferenciável em \((a, b)\), com \( \varphi(a) = \varphi(b) \). Podemos aplicar o [Teorema de Rolle](<../rolles-theorem>), que garante que existe pelo menos um ponto \( c \in (a, b) \) tal que \( \varphi' \left(c \right) = 0 \). Calculando a derivada de \( \varphi(x) \) e fazendo \( \varphi' \left(c \right) = 0 \), obtemos:

\[\varphi'(x) = f'(x) - \lambda g'(x) \] \[f' \left(c \right) = \lambda g' \left(c \right) \]


Substituindo o valor de \( \lambda \), obtemos:

\[f' \left(c \right) = \frac{f(b) - f(a)}{g(b) - g(a)} g' \left(c \right) \]

Dividindo ambos os lados por \( g' \left(c \right ) \), obtemos:

\[\frac{f' \left(c \right)}{g' \left(c \right)} = \frac{f(b) - f(a)}{g(b) - g(a)} \]

Assim, demonstramos a conclusão do teorema.

## Exemplo 1

Vamos verificar, por exemplo, que o teorema é aplicável às funções \(f(x)\) e \(g(x) \) no intervalo [1,3]:

\[f(x) = 2x^2-4x+2\] \[g(x) = x^2\]

As duas funções são [polinômios](<../polynomials>), portanto são contínuas e diferenciáveis para todo \( x \in \mathbb{R} \). Além disso, \( g'(x) = 2x \neq 0 \). Isso satisfaz as hipóteses do teorema.


Vamos agora verificar a existência de um ponto \( c \in (1,3) \) tal que:

\[\frac{f' \left(c \right)}{g' \left(c \right)} = \frac{f(3)-f(1)}{g(3)-g(1)} \]

Obtemos:

\[\frac{f(3)-f(1)}{g(3)-g(1)} = \frac{18-12+2-2+4-2}{9-1} = \frac{8}{8} = 1\]


Agora vamos calcular:

\[\frac{f' \left(c \right)}{g' \left(c \right)} = \frac{4c-4}{2c} \]

A partir de 1, a igualdade se torna:

\[\begin{align} \frac{4c - 4}{2c} &= 1 \\\\[0.5em] \frac{4c - 4}{2c} &= \frac{2c}{2c} \\\\[0.5em] 4c - 4 &= 2c \\\\[0.5em] 2c &= 4 \\\\[0.5em] c &= 2\\\ \end{align} \]

Como \( c = 2 \in [1,3] \), o teorema está verificado.

## Uma observação sobre a hipótese \(g'(x) \neq 0\)

Considere o caso particular em que \(g(b) = g(a)\). Nessa situação, o denominador da seguinte razão é zero, e a expressão é indefinida: \[\frac{f(b)-f(a)}{g(b)-g(a)} \] Por esse motivo, a constante não pode ser introduzida: \[\lambda = \frac{f(b)-f(a)}{g(b)-g(a)} \] Como resultado, a demonstração que utiliza a seguinte função auxiliar deixa de ser válida: \[\varphi(x) = f(x) - \lambda g(x) \] Sob as hipóteses do teorema de Cauchy, essa situação não ocorre. A condição \(g'(x) \neq 0\) no interior do intervalo garante que g é estritamente monótona, o que por sua vez garante que \(g(b) \neq g(a)\). Portanto, o caso \(g(b) = g(a)\) é excluído pelas hipóteses do teorema.

## Referências selecionadas

  * **University of Florida J. Keesling**. [The Cauchy Mean Value Theorem](https://people.clas.ufl.edu/kees/files/CauchyMeanValue.pdf)

  * **University of Maryland**. [The Cauchy Mean Value Theorem and Consequences](https://math.umd.edu/~immortal/MATH410/lecturenotes/ch4-4.pdf)

  * **UC Berkeley A. Vizeff**. [Mean Value Theorem and L’Hôpital’s Rule](https://math.berkeley.edu/~avizeff/calculus-I-F23/lecture-16.pdf)
