> Conteúdo adaptado de [Algebrica](https://algebrica.org/difference-quotient/), CC BY-NC 4.0

## O que é o quociente de diferenças

Considere uma função \(y = f(x)\) definida no intervalo \([a, b]\), e dois números reais \(c\) e \(c + h\) com \(h \neq 0\), ambos pertencentes ao intervalo \([a, b]\). O quociente de diferenças de \(f\) no ponto \(c\) é definido como a razão:

\[\frac{\Delta y}{\Delta x} = \frac{f(c+h)-f \left(c \right)}{h} \]

A condição \( h \neq 0 \) é necessária: para \( h = 0 \) os pontos \( A \) e \( B \) coincidem, a reta secante não está definida e a razão se reduz a \( \frac{0}{0} \). Considere os pontos \(A\) e \(B\) com:

  * \(A(c, f \left(c \right))\)
  * \(B(c+h, f(c+h))\)


o **quociente de diferenças** de \(f\) no ponto \(c\) é o coeficiente angular da reta que passa por \(A\) e \(B\).

![](/diagrams/algebrica/difference-quotient-2.png)

O quociente de diferenças é fundamental para a definição da [derivada](<../derivatives>). A derivada de uma função em um ponto é o [limite](<../limits/>) do quociente de diferenças quando \(h\) tende a zero.

\[f' \left(c \right) = \lim_{h \to 0} \frac{f(c+h)-f \left(c \right)}{h} \]

Esse processo, conhecido como limite do quociente de diferenças, fornece a taxa de variação instantânea da função naquele ponto, ou, de forma equivalente, o coeficiente angular da reta tangente ao gráfico da função.


Em geral, o quociente de diferenças mede como uma função varia ao longo de um deslocamento finito. À medida que o intervalo diminui, ele passa de uma medida global de variação para uma medida local.

  * O quociente de diferenças fornece uma aproximação da taxa de variação. Ele é calculado em um intervalo finito \( [x, x + \Delta x] \) e representa a taxa de variação média.

  * A derivada fornece a taxa de variação exata. Ela é calculada tomando o limite quando \( \Delta x \to 0 \) e representa a taxa de variação instantânea.


Vale observar que o quociente de diferenças e a [derivada](<../derivatives>) medem a mesma grandeza geométrica em escalas diferentes.

  * O quociente de diferenças mede o coeficiente angular de uma reta [secante](<../secant-and-cosecant/>) em um intervalo finito.
  * A derivada mede o coeficiente angular da reta [tangente](<../tangent-and-cotangent/>) em um ponto.


## Formas alternativas

  * \[\text{1.} \quad \frac{f(c+h) - f(c)}{h} \]

  * \[\text{2.} \quad \frac{f(x_1) - f(x_0)}{x_1 - x_0} \]

  * \[\text{3.} \quad \frac{f(x + \Delta x) - f(x)}{\Delta x} \]

  * \[\text{4.} \quad \frac{f(x + dx) - f(x)}{dx} \]


###### As expressões acima representam a mesma grandeza e diferem apenas na forma como os dois pontos são rotulados, dependendo da notação utilizada.

## Exemplo 1

Vamos calcular o quociente de diferenças da função \(y = f(x) = 3x^2-x\) no ponto \(c = 1\) para um \(h\) genérico.

Determine \(f(c+h) = f(1+h)\):

\[\begin{align*} f(1+h) &= 3(1+h)^2-(1+h) \\\\[0.4em] &= 3(1 + h^2 + 2h)-1-h \\\\[0.4em] &= 3 + 3h^2 + 6h-1-h \\\\[0.4em] &= 3h^2 + 5h + 2 \end{align*} \]


Determine \(f \left(c \right) = f(1)\):  
\[f(1) = 3(1)^2 - 1 = 3 - 1 = 2 \]


Calcule o quociente de diferenças: \[\begin{align*} \frac{f(1+h)-f(1)}{h} &= \frac{(3h^2 + 5h + 2)-2}{h}\\\\[0.4em] &= \frac{3h^2 + 5h + 2-2}{h} \\\\[0.4em] &= \frac{3h^2 + 5h}{h}\\\\[0.4em] &= 3h + 5 \end{align*} \]

A expressão \(3h + 5\) representa, à medida que \(h\) varia, o coeficiente angular de uma reta secante que passa pelo ponto \(A\) do gráfico com abscissa igual a 1.

## Exemplo 2

Consideremos agora uma função que não é polinomial: \( f(x) = \sqrt{x} \), calculada no ponto \( c = 4 \). O procedimento é o mesmo de antes, mas a simplificação do quociente de diferenças exige um passo adicional. Determine \( f(4+h) \):

\[f(4+h) = \sqrt{4+h} \]

Determine \( f(4) \):

\[f(4) = \sqrt{4} = 2 \]

O quociente de diferenças assume a forma:

\[\frac{f(4+h) - f(4)}{h} = \frac{\sqrt{4+h} - 2}{h} \]

Tal como está, essa expressão não pode ser simplificada diretamente, pois numerador e denominador não compartilham nenhum fator comum evidente. A abordagem padrão é racionalizar o numerador multiplicando tanto o numerador quanto o denominador pela expressão conjugada \( \sqrt{4+h} + 2 \):

\[\begin{align*} \frac{\sqrt{4+h} - 2}{h} \cdot \frac{\sqrt{4+h} + 2}{\sqrt{4+h} + 2} &= \frac{(4+h) - 4}{h\left(\sqrt{4+h} + 2\right)} \\\\[0.4em] &= \frac{h}{h\left(\sqrt{4+h} + 2\right)} \\\\[0.4em] &= \frac{1}{\sqrt{4+h} + 2} \end{align*} \]

O fator \( h \) se cancela e o resultado está bem definido para todo \( h \neq 0 \).

A expressão \( \dfrac{1}{\sqrt{4+h}+2} \) representa o coeficiente angular da secante que passa por \( A = (4,\ 2) \) e \( B = (4+h,\ \sqrt{4+h}) \) à medida que \( h \) varia.

Quando \( h \to 0 \), esse coeficiente angular tende a \( \dfrac{1}{4} \), que é precisamente a derivada de \( \sqrt{x} \) em \( x = 4 \).

## Referências selecionadas

  * **Purdue University, N. Egbert**. [The Difference Quotient](https://www.math.purdue.edu/~egbertn/fa2016/notes/lesson8.pdf)

  * **Dartmouth College**. [The Difference Quotient and the Derivative](https://math.dartmouth.edu/opencalc2/cole/lecture21.pdf)

  * **Princeton University**. [Differential and Integral Calculus](https://imai.fas.harvard.edu/teaching/files/calculus.pdf)

  * **Harvard University, O. Knill**. [Introduction to Calculus](https://people.math.harvard.edu/~knill/teaching/math1a_2012/handouts/math1a_2012.pdf)

  * **California State University San Marcos**. [Difference Quotient](https://www.csusm.edu/mathlab/documents/differencequotient-r6.pdf)
