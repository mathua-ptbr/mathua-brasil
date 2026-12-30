> Conteúdo adaptado de [Algebrica](https://algebrica.org/fourier-series/), CC BY-NC 4.0

## Definição

Uma série de Fourier representa uma função periódica como uma soma infinita de [funções seno](<../sine-function/>) e [cosseno](<../cosine-function>). Mais precisamente, ela mostra que o comportamento periódico pode ser decomposto em oscilações harmônicas elementares. Esse resultado expressa uma propriedade estrutural das [funções](<../functions>) periódicas: as componentes oscilatórias formam um sistema de coordenadas natural para descrever a repetição.


Seja \( f : \mathbb{R} \to \mathbb{R} \) uma função periódica de período \( 2\pi \), ou seja:

\[f(x + 2\pi) = f(x) \, \forall x \in \mathbb{R} \]

Suponha que \( f \) seja [integrável](<../definite-integrals/>) no [intervalo](<../intervals/>) \( [-\pi,\pi] \). A série de Fourier de \( f \) é a expansão trigonométrica formal:

\[f(x) \sim \frac{a_0}{2} + \sum_{n=1}^{\infty} a_n \cos(nx) + b_n \sin(nx) \]

  * O símbolo \( \sim \) enfatiza que ainda não estamos afirmando uma igualdade (estamos definindo uma série trigonométrica associada a \( f \)).
  * A questão de saber se a série converge para \( f \) será abordada mais adiante.
  * Cada termo \( \cos(nx) \) e \( \sin(nx) \) representa uma oscilação de frequência \( n \).
  * A expansão, portanto, decompõe \( f \) em suas componentes harmônicas.


## Coeficientes de Fourier

Os coeficientes \( a_n \) e \( b_n \) são definidos pelas seguintes integrais:

\[\begin{align} a_0 &= \frac{1}{\pi} \int_{-\pi}^{\pi} f(x)\,dx \\\ a_n &= \frac{1}{\pi} \int_{-\pi}^{\pi} f(x)\cos(nx)\,dx \\\ b_n &= \frac{1}{\pi} \int_{-\pi}^{\pi} f(x)\sin(nx)\,dx \quad n \ge 1 \end{align} \]

Essas expressões não são introduzidas por convenção, e não são escolhidas apenas porque funcionam. Elas decorrem de um fato estrutural sobre [senos e cossenos](<../sine-and-cosine/>): ao longo de um período completo, eles são ortogonais entre si. No intervalo \( [-\pi,\pi] \), ondas trigonométricas com frequências diferentes permanecem independentes sob integração, o que é exatamente o que nos permite isolar uma harmônica de cada vez e ler o coeficiente correspondente.

\[\begin{align} \int_{-\pi}^{\pi} \cos(nx)\cos(mx)\,dx &= \begin{cases} \pi & n=m\neq 0 \\\ 0 & n\ne m \end{cases} \\\\[6pt] \int_{-\pi}^{\pi} \sin(nx)\sin(mx)\,dx &= \begin{cases} \pi & n=m \\\ 0 & n\ne m \end{cases} \\\\[6pt] \int_{-\pi}^{\pi} \sin(nx)\cos(mx)\,dx &= 0 \end{align} \]

Essas relações implicam que o sistema trigonométrico se comporta como uma base ortogonal sob o produto interno:

\[\langle f, g \rangle = \int_{-\pi}^{\pi} f(x)g(x)\,dx \]

Cada coeficiente mede quanto de uma direção harmônica específica está presente na função. Nesse sentido, a expansão de Fourier é um processo de projeção em um espaço de dimensão infinita.

## Exemplo 1

Este exemplo ilustra como até mesmo uma função linear simples adquire uma rica estrutura harmônica quando estendida periodicamente. Considere a função \(f(x) = x\), definida em \( (-\pi,\pi) \) e estendida periodicamente com período \( 2\pi \). Essa função é ímpar. Portanto:

\[a_0 = 0 \quad a_n = 0 \]

Calculamos os coeficientes do [seno](<../sine-and-cosine/>):

\[b_n = \frac{1}{\pi} \int_{-\pi}^{\pi} x\sin(nx)\,dx \]

Usando [integração por partes](<../integration-by-parts/>), obtemos:

\[b_n = \frac{2(-1)^{n+1}}{n} \]

Logo, a série de Fourier é:

\[x \sim 2 \sum_{n=1}^{\infty} \frac{(-1)^{n+1}}{n} \sin(nx) \]

###### Os coeficientes decaem como \( \frac{1}{n} \). O decaimento mais lento reflete o fato de que \( f \) é contínua, mas não diferenciável nos extremos do período. A extensão periódica introduz descontinuidades de salto em múltiplos de \( \pi \), o que influencia o comportamento da convergência.

## Convergência das séries de Fourier

A definição da série de Fourier não garante automaticamente a convergência para a função original. Um resultado clássico afirma que, se \( f \) satisfaz as seguintes [condições de Dirichlet](<../dirichlet-function/>):

  * \( f \) é contínua por partes
  * \( f \) tem um número finito de extremos locais em \( [-\pi,\pi] \)
  * \( f \) tem um número finito de descontinuidades de salto


então a série de Fourier converge em todo ponto \( x. \) Mais precisamente, considere a \(N\)-ésima soma parcial:

\[S_N(x) = \frac{a_0}{2} + \sum_{n=1}^{N} a_n\cos(nx)+b_n\sin(nx) \]

\[\lim_{N\to\infty} S_N(x) = \frac{f(x^+)+f(x^-)}{2} \]

Nos pontos em que \( f \) é contínua, a série converge para \( f(x) \). Nas descontinuidades de salto, ela converge para o ponto médio dos [limites](<../limits>) à esquerda e à direita. Esse comportamento revela uma propriedade fundamental da aproximação de Fourier: ela respeita o comportamento local médio, e não os valores pontuais nas descontinuidades.

  * Se \( f \) é continuamente diferenciável, os coeficientes decaem mais rapidamente.
  * Se \( f \) tem descontinuidades, o decaimento é mais lento.
  * Quanto mais suave for a função, mais rapidamente as amplitudes harmônicas diminuem.


## Referências selecionadas

  * **E. M. Stein, R. Shakarchi**. [Fourier Analysis: An Introduction](https://kryakin.site/am2/Stein-Shakarchi-1-Fourier_Analysis.pdf)
  * **L. Grafakos**. [Classical Fourier Analysis](https://www.math.stonybrook.edu/~bishop/classes/math638.F20/Grafakos_Classical_Fourier_Analysis.pdf)
  * **G. P. Tolstov**. [Fourier Series](https://archive.org/embed/tolstov-fourier-series-1962)
  * **G. B. Folland**. [Fourier Analysis and Its Applications](https://www-elec.inaoep.mx/~rogerio/Tres/FourierAnalysisUno.pdf)
  * **A. Zygmund**. [Trigonometric Series](https://archive.org/details/trigonometricseries)
  * **Y. Katznelson**. [An Introduction to Harmonic Analysis](https://archive.org/details/introductiontoha0000katz)
  * **Stanford University**. [The Fourier Transform and Its Applications](https://see.stanford.edu/materials/lsoftaee261/book-fall-07.pdf)
  * **Oxford University Press**. [Fourier Series and Fourier Transforms](https://academic.oup.com/book/54863/chapter/422699978)
  * **R. Herman**. [An Introduction to Fourier and Complex Analysis](https://people.uncw.edu/hermanr/mat367/fcabook/FCA)
