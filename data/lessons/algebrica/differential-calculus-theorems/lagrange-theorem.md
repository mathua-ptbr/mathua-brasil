> Conteúdo adaptado de [Algebrica](https://algebrica.org/lagrange-theorem/), CC BY-NC 4.0

## Enunciado

O teorema de Lagrange, também conhecido como teorema do valor médio, enuncia o seguinte. Considere uma função \( f(x) \), [contínua](<../continuous-functions/>) no intervalo fechado e limitado \([a, b]\) e derivável em todos os pontos internos do intervalo. Então, existe pelo menos um ponto \( c \) no interior do intervalo tal que vale a seguinte relação:

\[f' \left (c \right ) = \frac{f(b)-f(a)}{b-a} \]

##### Isso significa que existe pelo menos um ponto em que a derivada da função é igual ao coeficiente angular da reta secante que liga \(a\) e \(b\). Em outras palavras, em algum ponto do intervalo, a taxa de variação instantânea da função coincide com sua taxa de variação média.

## Uma visão geométrica do teorema de Lagrange

Do ponto de vista geométrico, o teorema afirma que existe pelo menos um ponto \( c \) em que a reta tangente nesse ponto é paralela à reta secante que liga os pontos \( A \) e \( B \) do gráfico.

![Teorema de Lagrange.](/diagrams/algebrica/lagrange-theoreme-4.png)

No triângulo retângulo \( ABH \), temos \(\overline{BH} = \overline{AH} \cdot \tan{\alpha}\), ou seja:

\[\tan{\alpha} = \frac{\overline{BH}}{\overline{AH}} \]

Temos:

\[\overline{BH} = f(b)-f(a), \quad \overline{AH} = b-a \]

O coeficiente angular do segmento \( AB \) é igual a \(\tan\alpha\), isto é:

\[\tan{\alpha} = \frac{f(b)-f(a)}{b-a} \]

Como a tangente em \( c \) à curva é paralela a \( AB \), ambas têm o mesmo coeficiente angular, logo:

\[f' \left(c \right) = \frac{f(b)-f(a)}{b-a} \]

## Demonstração

Para demonstrar o teorema de Lagrange, definimos uma função auxiliar \( \varphi(x) \) da seguinte forma:

\[\varphi(x) = f(x)-f(a)-\frac{f(b)-f(a)}{b-a} \cdot (x-a) \]

Verificamos que \( \varphi(x) \) satisfaz as hipóteses do [Teorema de Rolle](<../rolles-theorem/>):

  * \(f(x)\) é contínua no intervalo fechado \([a, b]\).
  * \(f(x)\) é derivável no intervalo aberto \((a, b)\).
  * \(\varphi(a) = \varphi(b)\).


Calculando \( \varphi(a) \) e \( \varphi(b) \), obtemos:

\[\varphi(a) = f(a)-f(a)-\frac{f(b)-f(a)}{b-a} \cdot (a-a) = 0 \]

\[\begin{align} \varphi(b) &= f(b)-f(a)-\frac{f(b)-f(a)}{b-a} \cdot (b-a)\\\\[0.5em] &= f(b)-(f(b)-f(a)) = 0 \end{align} \]

Portanto, \( \varphi(a) = \varphi(b) = 0 \).


Aplicando o Teorema de Rolle a \( \varphi(x) \), concluímos que existe pelo menos um ponto \( c \) no intervalo \( ]a, b[ \) tal que \( \varphi' \left(c \right) = 0 \). Calculando a derivada de \( \varphi(x) \), temos:

\[\varphi'(x) = f'(x)-\frac{f(b)-f(a)}{b-a}\]


Agora, calculamos a derivada de \( \varphi(x) \) no ponto \( c \) e a igualamos a 0. Disso, obtemos:

\[\varphi' \left(c \right) = f' \left(c \right)-\frac{f(b)-f(a)}{b-a} = 0\]

Ou seja:

\[f' \left(c \right)=\frac{f(b)-f(a)}{b-a}\]

que corresponde exatamente à tese que queríamos demonstrar.

## Um caso especial: quando a derivada é zero em todos os pontos

Do teorema de Lagrange, segue que se uma função \( f(x) \) é contínua no intervalo \([a,b]\), derivável no intervalo \( ]a,b[ \), e \( f'(x) \) é zero em todos os pontos do interior do intervalo, então \( f(x) \) é constante em todo o intervalo \([a,b]\).

![](/diagrams/algebrica/lagrange-theorem-2.png)

Com efeito, se tomarmos um ponto \(\overline{x} \in [a,b]\) e aplicarmos o teorema ao intervalo \([a, \overline{x}]\), então existe um ponto \(c \in ]a, \overline{x}[\) tal que: \[f'\left( c \right) = \frac{f(\overline{x})-f(a)}{\overline{x}-a} \]

Como \( f'(\overline{x}) = 0 \) para todo ponto em \( ]a,b[ \), segue que \( f'\left( c \right) = 0 \) também. Por isso, deve ser:

\[f(\overline{x}) – f(a) = 0 \rightarrow f(\overline{x}) = f(a) \, \forall \, \overline{x} \in [a,b] \]

Por essa razão, \( f \) é constante em todo o intervalo \([a,b]\).

## Um exemplo numérico

Para ver o teorema em ação, examinemos um caso concreto. Queremos identificar um ponto \( c \) no interior de um dado intervalo em que a taxa de variação instantânea de uma função coincide com sua taxa de variação média nesse intervalo. O cálculo também mostra que tal ponto não é algo que se costuma prever por inspeção. Considere o [polinômio](<../polynomials/>):

\[f(x) = x^3 - 4x^2 + x + 6 \]

no intervalo fechado \( [1,4] \). Sendo um polinômio, \( f \) é [contínua](<../continuous-functions/>) em \( [1,4] \) e derivável em \( (1,4) \). As hipóteses do teorema de Lagrange estão, portanto, satisfeitas. Começamos avaliando a função nos extremos:

\[f(1) = 1 - 4 + 1 + 6 = 4 \] \[f(4) = 64 - 64 + 4 + 6 = 10 \]

O coeficiente angular da reta secante que passa pelos pontos \( (1,4) \) e \( (4,10) \) é

\[\frac{f(4) - f(1)}{4 - 1} = \frac{10 - 4}{3} = 2 \]

Esse número representa a taxa de variação média de \( f \) em \( [1,4] \). Em seguida, calculamos a derivada:

\[f'(x) = 3x^2 - 8x + 1 \]

Procuramos valores de \( c \) tais que \(f'(c) = 2.\) Isso leva à equação:

\[3c^2 - 8c + 1 = 2 \] \[3c^2 - 8c - 1 = 0 \]

Aplicando a [fórmula de Bhaskara](<../quadratic-formula/>), obtemos:

\[c = \frac{8 \pm \sqrt{64 + 12}}{6} = \frac{8 \pm \sqrt{76}}{6} = \frac{4 \pm \sqrt{19}}{3} \]

Obtemos dois candidatos:

\[c_1 = \frac{4 - \sqrt{19}}{3} \approx 0.21 \] \[c_2 = \frac{4 + \sqrt{19}}{3} \approx 2.79 \]

O teorema de Lagrange garante uma solução no interior do intervalo aberto \( ]1,4[ \). Entre os dois valores encontrados, apenas:

\[c = \frac{4 + \sqrt{19}}{3} \approx 2.79 \]

está em \( ]1,4[ \). A outra raiz fica fora do intervalo e, portanto, não é relevante nesse contexto. Nesse ponto, a reta tangente ao gráfico de \( f \) é paralela à reta secante que une \( (1,48) \) e \( (4,10) \).

###### Este exemplo mostra que a equação \( f'(c)=2 \) pode admitir mais de uma solução, mas apenas aquelas dentro do intervalo têm significado para o teorema.

A solução é: \[c = \dfrac{4+\sqrt{19}}{3} \]

## Referências selecionadas

  * **Harvard University, O. Knill**. [The Mean Value Theorem](https://people.math.harvard.edu/~knill/teaching/math1a_2014/handouts/26-rolle.pdf)

  * **Stony Brook University**. [Lecture 18: Mean Value Theorem](https://www.math.stonybrook.edu/Videos/MAT131Online/Handouts/Lecture-18-Handout.pdf)

  * **University of California Davis, D. Kouba**. [Mean Value Theorem – Problems and Proofs](https://www.math.ucdavis.edu/~kouba/CalcOneDIRECTORY/meanvaluetheoremdirectory/MeanValueTheorem.html)

  * **University of Cambridge, W. T. Gowers**. [What is the point of the Mean Value Theorem?](https://www.dpmms.cam.ac.uk/~wtg10/meanvalue.html)
