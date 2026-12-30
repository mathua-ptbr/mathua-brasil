> Conteúdo adaptado de [Algebrica](https://algebrica.org/the-derivative-of-a-composite-function/), CC BY-NC 4.0

## A regra da cadeia

Seja \( g \) diferenciável em \( x \), e seja \( f \) diferenciável em \( z = g(x) \). Então a função composta \( y = f(g(x)) \) é diferenciável em \( x \), e sua [derivada](<../derivative/>) é o produto da derivada de \( f \) calculada em \( g(x) \) pela derivada de \( g \) em \( x \):

\[D[f(g(x))] = f'(g(x)) \cdot g'(x) \]

Esse resultado é conhecido como regra da cadeia. Ele afirma que, para derivar uma função composta, multiplica-se a derivada da função externa, calculada na função interna, pela derivada da função interna.

Na notação de Leibniz, se \( y = f(u) \) e \( u = g(x) \), a regra da cadeia assume a forma:

\[\frac{dy}{dx} = \frac{dy}{du} \cdot \frac{du}{dx} \]

## Demonstração

Para provar que \(D[f(g(x))] = f'(g(x)) \cdot g'(x)\), calculamos o seguinte [limite](<../limits/>):

\[D[f(g(x))] = \lim_{h \to 0} \frac{f(g(x + h))-f(g(x))}{h} \]


Seja \( z = g(x) \), então \( g(x+h)-g(x) = \Delta z. \) Isso implica que \( g(x+h) = g(x) + \Delta z. \) O limite se torna:

\[D[f(g(x))] = \lim_{h \to 0} \frac{f(z+\Delta z)-f(z)}{h} \]


Multiplicando tanto o numerador quanto o denominador por \( \Delta z \), obtemos:

\[\begin{aligned} D[f(g(x))] &= \lim_{h \to 0} \frac{f(z + \Delta z)-f(z)}{\Delta z} \cdot \frac{\Delta z}{h} \\\\[0.5em] &= \lim_{h \to 0} \frac{f(z + \Delta z)-f(z)}{\Delta z} \cdot \frac{g(x + h)-g(x)}{h} \\\\[0.8em] &= f'(z) \cdot g'(x)\\\\[1em] &= f'(g(x)) \cdot g'(x) \end{aligned} \]

Esse argumento pressupõe \( \Delta z \neq 0 \) para \( h \) suficientemente pequeno. Uma demonstração completa trata o caso \( \Delta z = 0 \) separadamente por meio de uma função auxiliar; a conclusão é a mesma.


No caso de potências de uma função, a regra se generaliza da seguinte forma:

\[D[f(x)^a] = a[f(x)]^{a-1}f'(x) \]

## Exemplo 1

Vamos calcular a derivada da seguinte função composta:

\[y = f(g(x)) = \sin(3x^2 + 2x) \]

Nesse caso, temos:

  * A função interna \( g(x) = 3x^2 + 2x \)
  * A função externa \( f(t) = \sin(t) \), em que \( t = g(x) = 3x^2 + 2x \)


A função externa é \( f(t) = \sin(t) \). Sua derivada é:

\[f'(t) = \cos(t) \]

Substituindo \( t = g(x) \):

\[f'(g(x)) = \cos(3x^2 + 2x) \]


A função interna é \( g(x) = 3x^2 + 2x \). Sua derivada é:

\[g'(x) = 6x + 2 \]

Aplicando a regra da cadeia, obtemos:

\[D[f(g(x))] = f'(g(x)) \cdot g'(x) \]

O resultado é:

\[(6x + 2)\cos(3x^2 + 2x)\]

###### Explore o caso das [funções potência compostas](<derivative-of-composite-power-functions/>), especificamente o cálculo da derivada de funções do tipo: \[D[f(x)^{g(x)}] \]

## Extensão para múltiplas composições

A regra da cadeia pode ser estendida para composições envolvendo três ou mais funções. Por exemplo, dada \( y = f(g(h(x))) \), a derivada é:

\[D[f(g(h(x)))] = f'(g(h(x))) \cdot g'(h(x)) \cdot h'(x) \]

Cada fator representa a derivada de uma função na composição, calculada na composição de todas as funções subsequentes. Esse padrão se generaliza para qualquer número finito de funções aninhadas. Para \( y = f_1(f_2(\cdots f_n(x)\cdots)) \), a derivada é dada pelo produto:

\[f_1'(f_2(\cdots f_n(x)\cdots)) \cdot f_2'(f_3(\cdots f_n(x)\cdots)) \cdots f_{n-1}'(f_n(x)) \cdot f_n'(x) \]

Em aplicações práticas, a derivação procede da função mais externa para dentro, com cada derivada calculada em sequência e os resultados multiplicados entre si.


Como exemplo, considere \( y = \sin(e^{3x}) \). A composição envolve três funções:

\[\begin{align} h(x) &= 3x \\\\[6pt] g(t) &= e^t \\\\[6pt] f(s) &= \sin(s) \end{align} \]

Aplicando a regra da cadeia de fora para dentro, obtemos:

\[\begin{align} D[\sin(e^{3x})] &= \cos(e^{3x}) \cdot e^{3x} \cdot 3 \\\\[6pt] &= 3e^{3x}\cos(e^{3x}) \end{align} \]

## Exemplo 2

Considere a seguinte função:

\[y = \ln\left(e^{x^2} + 1\right) \]

A composição envolve três funções:

\[\begin{align} h(x) &= x^2 \\\\[6pt] g(t) &= e^t + 1 \\\\[6pt] f(s) &= \ln(s) \end{align} \]


A derivada da função externa \( f(s) = \ln(s) \) é \( f'(s) = \frac{1}{s} \), calculada em \( s = g(h(x)) = e^{x^2} + 1 \):

\[f'(g(h(x))) = \frac{1}{e^{x^2} + 1} \]

A derivada da função intermediária \( g(t) = e^t + 1 \) é \( g'(t) = e^t \), calculada em \( t = h(x) = x^2 \):

\[g'(h(x)) = e^{x^2} \]

A derivada da função interna \( h(x) = x^2 \) é:

\[h'(x) = 2x \]


Aplicando a regra da cadeia de fora para dentro:

\[\begin{align} D\left[\ln\left(e^{x^2} + 1\right)\right] &= \frac{1}{e^{x^2} + 1} \cdot e^{x^2} \cdot 2x \\\\[6pt] &= \frac{2x e^{x^2}}{e^{x^2} + 1} \end{align} \]

O resultado é:

\[\frac{2x e^{x^2}}{e^{x^2} + 1}\]

## Referências selecionadas

  * **Harvard University, O. Knill**. [Chain Rule](https://people.math.harvard.edu/~knill/teaching/math1a2020/handouts/lecture10.pdf)
  * **MIT OpenCourseWare, G. Strang**. [Derivatives by the Chain Rule](https://ocw.mit.edu/courses/res-18-001-calculus-fall-2023/mitres_18_001_f17_ch04.pdf)
  * **University of Toronto, J. Campesato**. [Differentiability and the Chain Rule](https://www.math.toronto.edu/campesat/ens/1920/1114.pdf)
