> Conteúdo adaptado de [Algebrica](https://algebrica.org/squeeze-theorem/), CC BY-NC 4.0

## O que é o Teorema do Confronto

O **Teorema do Confronto**, também conhecido como Teorema do Sanduíche, fornece um método para determinar o [limite](<../limits/>) de uma [função](<../functions/>) quando a avaliação direta é difícil ou quando a função apresenta comportamento oscilatório complexo próximo a um ponto específico. Esse teorema é frequentemente aplicado a funções envolvendo [seno e cosseno](<../sine-and-cosine/>), particularmente quando esses termos trigonométricos exibem comportamento oscilatório que impede a avaliação direta do limite, como em:

\[\sin\left(\frac{1}{x}\right) \quad \text{ou} \quad \cos\left(\frac{1}{x}\right) \]

Nessas situações, a função é limitada entre duas outras funções com limites conhecidos e iguais, o que facilita a avaliação do limite desejado.

## Enunciado

Seja \( x_0 \in \mathbb{R} \cup { \pm\infty } \) um ponto de acumulação, ou seja, toda vizinhança de \(x_0\) contém pelo menos um ponto do [domínio](<../determining-the-domain-of-a-function/>) diferente de \(x_0\). Sejam \( f \), \( g \) e \( h \) funções reais definidas em uma vizinhança \(I\) de \(x_0\). Suponha que, para todo \( x \in I \), valha a seguinte [inequação](<../linear-inequalities/>):

\[g(x) \leq f(x) \leq h(x) \]

Suponha também que os limites de \( g(x) \) e \( h(x) \) quando \( x \to x_0 \) existam e sejam iguais a algum número real \( \ell \): \[\lim_{x \to x_0} g(x) = \lim_{x \to x_0} h(x) = \ell \]

Então, sob essas hipóteses, a função \( f(x) \) também admite limite quando \( x \to x_0 \), e esse limite é: \[\lim_{x \to x_0} f(x) = \ell \]


No gráfico, a curva preta que representa \( f(x) \) está inteiramente entre o limite inferior \( g(x) \) e o limite superior \( h(x) \). Como ambas as funções limitantes tendem a \( \ell \), a função \( f(x) \) é forçada a se aproximar do mesmo limite.

![](/diagrams/algebrica/squeeze-theorem.png)

Isso demonstra a intuição geométrica subjacente ao teorema: se uma função é limitada superior e inferiormente por duas funções que convergem para o mesmo valor, então ela deve convergir para esse valor.

## Demonstração do Teorema do Confronto

Seja \( \varepsilon > 0 \) arbitrário. Nosso objetivo é provar que a função \( f(x) \), que está limitada entre \( g(x) \) e \( h(x) \), tende ao mesmo limite \( \ell \) quando \( x \to x_0 \). Por hipótese, sabemos que \( \lim_{x \to x_0} g(x) = \ell \). Isso significa que existe um número positivo \( \delta_1 \) tal que, para todo \( x \) suficientemente próximo de \( x_0 \) (especificamente, para todo \( x \) com \( 0 < |x - x_0| < \delta_1 \)), temos:

\[|g(x) - \ell| < \varepsilon \quad \to \quad \ell - \varepsilon < g(x) < \ell + \varepsilon \]

De modo análogo, como \( \lim_{x \to x_0} h(x) = \ell \), existe outro número positivo \( \delta_2 \) tal que:

\[|h(x) - \ell| < \varepsilon \quad \to \quad \ell - \varepsilon < h(x) < \ell + \varepsilon \]

Agora seja \( \delta = \min(\delta_1, \delta_2) \). Então, para todo \( x \) tal que \( 0 < |x - x_0| < \delta \), ambas as inequações acima são satisfeitas. Mas \( f(x) \) está comprimida entre \( g(x) \) e \( h(x) \), logo:

\[g(x) \leq f(x) \leq h(x) \]

Combinando isso com as cotas de \( g(x) \) e \( h(x) \), obtemos:

\[\ell - \varepsilon < f(x) < \ell + \varepsilon \quad \to \quad |f(x) - \ell| < \varepsilon \]

Como essa inequação vale para todo \( \varepsilon > 0 \), concluímos que:

\[\lim_{x \to x_0} f(x) = \ell \]

## Exemplo

O exemplo a seguir demonstra como o teorema é aplicado para calcular o seguinte limite:

\[\lim_{x \to 0} x \cdot \sin\left( \frac{1}{x} \right) \]


O termo \( \sin\left( \frac{1}{x} \right) \) não admite limite quando \( x \to 0 \), pois oscila indefinidamente entre \(-1\) e 1. No entanto, para todo [número real](<../types-of-numbers>) \( x \neq 0 \), vale a seguinte inequação:

\[-1 \leq \sin\left( \frac{1}{x} \right) \leq 1 \]

Multiplicando toda a inequação por \( x \), obtemos:

\[-|x| \leq x \cdot \sin\left( \frac{1}{x} \right) \leq |x| \]


De fato, quando \( x > 0 \), a inequação é preservada, enquanto para \( x < 0 \), a inequação é invertida, mas o [valor absoluto](<../absolute-value>) garante que a comparação permaneça simétrica em relação a zero. Agora observe que ambas as funções limitantes \( -|x| \) e \( |x| \) tendem a zero quando \( x \to 0 \):

\[\lim_{x \to 0} -|x| = 0 \qquad \lim_{x \to 0} |x| = 0 \]

Como \( f(x) \) está comprimida entre duas funções que ambas se aproximam de zero, podemos aplicar o teorema do confronto e concluir que:

\[\lim_{x \to 0} x \cdot \sin\left( \frac{1}{x} \right) = 0 \]

Em muitos casos, quando uma função oscilante é multiplicada por uma potência de \( x \) que tende a zero, o limite global é zero. Esse resultado surge porque a oscilação permanece limitada, como demonstram as funções seno e cosseno, que estão sempre confinadas entre \(-1\) e 1. Por outro lado, o fator \( x^n \) tende a zero rápido o suficiente para dominar a oscilação, fazendo com que todo o produto convirja para zero.

## Exercícios: calcule os seguintes limites usando o Teorema do Confronto

  * \[\text{1. } \quad \lim_{x \to +\infty} \frac{\ln(3 + \sin x)}{x^3}\] [solução](<#e1>)

  * \[\text{2. } \quad \lim_{x \to 0} x^4 \cdot \cos\left(\frac{2}{x}\right) + 2 \] [solução](<#e2>)


## Exercício 1

Calcule o seguinte limite:

\[\lim_{x \to +\infty} \frac{\ln(3 + \sin x)}{x^3} \]


Para começar, observe que a função seno está sempre limitada entre \(-1\) e 1 para todo \( x \) real, então podemos escrever:

\[-1 \leq \sin x \leq 1 \]

A partir da inequação anterior, podemos escrever:

\[2 \leq 3 + \sin x \leq 4 \quad \text{para todo } x \in \mathbb{R} \]


Agora, como a [função logarítmica](<../logarithmic-function/>) é estritamente [crescente](<../increasing-and-decreasing-functions/>), temos:

\[\ln 2 \leq \ln(3 + \sin x) \leq \ln 4 \]

Dividimos agora todas as partes da inequação por \( x^3 \), obtendo:

\[\frac{\ln 2}{x^3} \leq \frac{\ln(3 + \sin x)}{x^3} \leq \frac{\ln 4}{x^3} \quad \forall \, x > 0 \]

Como ambas as funções limitantes tendem a zero quando \( x \to +\infty \), aplicamos o Teorema do Confronto e obtemos:

\[\lim_{x \to +\infty} \frac{\ln(3 + \sin x)}{x^3} = 0 \]

## Exercício 2

Calcule o seguinte limite:

\[\lim_{x \to 0} x^4 \cdot \cos\left( \frac{2}{x} \right) + 2 \]

Para isso, começamos analisando o comportamento da função \( x^4 \cdot \cos\left( \frac{2}{x} \right) \). Sabemos que a função cosseno é limitada entre \(-1\) e 1 para todos os valores reais:

\[-1 \leq \cos\left( \frac{2}{x} \right) \leq 1 \]

Multiplicando todas as partes dessa inequação por \( x^4 \), que é sempre não negativo, obtemos:

\[-x^4 \leq x^4 \cdot \cos\left( \frac{2}{x} \right) \leq x^4 \]


Agora tomamos o limite das cotas esquerda e direita quando \( x \to 0 \):

\[\lim_{x \to 0} (-x^4) = 0 \qquad \lim_{x \to 0} x^4 = 0 \]

Portanto, pelo Teorema do Confronto, concluímos:

\[\lim_{x \to 0} x^4 \cdot \cos\left( \frac{2}{x} \right) = 0 \]

Agora retornamos à expressão original:

\[\lim_{x \to 0} \left( x^4 \cdot \cos\left( \frac{2}{x} \right) + 2 \right) \]

Como:

\[\lim_{x \to 0} x^4 \cdot \cos\left( \frac{2}{x} \right) = 0 \]

obtemos

\[\lim_{x \to 0} x^4 \cdot \cos\left( \frac{2}{x} \right) + 2 = 0 + 2 = 2 \]

## Referências selecionadas

  * **MIT OpenCourseWare, C. Rodriguez**. [The Squeeze Theorem](https://ocw.mit.edu/courses/18-100a-real-analysis-fall-2020/mit18_100af20_lec8.pdf)
  * **University of California, Berkeley, A. Vizeff**. [Limit Laws and the Squeeze Theorem](https://math.berkeley.edu/~avizeff/calculus-I-F22/lecture-4.pdf)
  * **OpenStax, Calculus Volume 1, §2.3**. [The Squeeze Theorem](https://openstax.org/books/calculus-volume-1/pages/2-3-the-limit-laws)
