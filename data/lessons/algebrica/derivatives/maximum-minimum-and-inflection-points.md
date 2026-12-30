> Conteúdo adaptado de [Algebrica](https://algebrica.org/maximum-minimum-and-inflection-points/), CC BY-NC 4.0

## Pontos de máximo e mínimo globais

O máximo e o mínimo de uma função \( f(x) \) representam, respectivamente, o maior e o menor valor que a função pode atingir dentro de seu [domínio](<../determining-the-domain-of-a-function/>). Em outras palavras, eles indicam os pontos extremos da função, mostrando onde \( f(x) \) atinge seu maior valor possível ou seu menor valor possível para todos os valores admissíveis de \( x \) no domínio dado.

Dada uma função \( y = f(x) \) com domínio \( D \), um ponto \( x_0 \in D \) é um **máximo global** se \( f(x_0) \geq f(x) \) para todo \( x \in D \). O valor \( f(x_0) = M \) é o máximo global da função.

![Gráfico de uma função f\(x\) mostrando um ponto de máximo, onde a curva atinge seu maior valor em um pico suave.](/diagrams/algebrica/max-min-1.png)


Dada uma função \( y = f(x) \) com domínio \( D \), um ponto \( x_0 \in D \) é um **mínimo global** se \( f(x_0) \leq f(x) \) para todo \( x \in D \). O valor \( f(x_0) = m \) é o mínimo global da função.

![Gráfico de uma função f\(x\) mostrando um ponto de mínimo, onde a curva atinge seu menor valor em um vale suave.](/diagrams/algebrica/max-min-2.png)

Se o máximo global e o mínimo global de uma função existem, eles são únicos. Pelo [Teorema de Weierstrass](<../weierstrass-theorem/>), se uma função é [contínua](<../continuous-functions/>) em um intervalo fechado e limitado \([a, b]\), então ela atinge tanto um máximo global quanto um mínimo global nesse intervalo.

## Pontos de máximo e mínimo locais

Em alguns casos, uma função pode apresentar mais de um pico ou vale dentro de um determinado intervalo. Tais pontos são conhecidos como máximos locais e mínimos locais. Eles correspondem a posições onde a função atinge um valor relativamente maior ou menor em comparação com sua vizinhança imediata, sem necessariamente serem os extremos absolutos em todo o domínio.

Dada uma função \( y = f(x) \) definida em um intervalo \([a, b]\), o ponto \( x_0 \in [a, b] \) é um **máximo local** se existe uma vizinhança \( I \) do ponto \( x_0 \) tal que \( f(x_0) \geq f(x) \) para todo \( x \) no intervalo \( I \).

![Gráfico de uma função f\(x\) mostrando um ponto de máximo local, onde a curva atinge um valor máximo temporário em comparação com pontos próximos.](/diagrams/algebrica/max-min-3-1.png)

Em termos mais formais, dada uma função \( y = f(x) \) definida e contínua em uma vizinhança do ponto \( x_0 \), e diferenciável na mesma vizinhança para todo \( x \neq x_0 \), se para todo \( x \) na vizinhança valem as seguintes condições:

\[\begin{align} f'(x) &> 0 \quad \text{para} \quad x < x_0 \\\ f'(x) &< 0 \quad \text{para} \quad x > x_0 \end{align} \]

então, \( x_0 \) é um ponto de **máximo local** para a função \( f(x) \). Temos:

| | \[x_0 \]  
---|---|---  
\( f'(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)  
\( f(x) \)| \( \boldsymbol{\nearrow} \)| \( \boldsymbol{\searrow} \)  
  

Dada uma função \( y = f(x) \) definida em um intervalo \([a, b]\), o ponto \( x_0 \in [a, b] \) é um **mínimo local** se existe uma vizinhança \( I \) do ponto \( x_0 \) tal que \( f(x_0) \leq f(x) \) para todo \( x \) no intervalo \( I \).

![Gráfico de uma função f\(x\) mostrando um ponto de mínimo local, onde a curva atinge um valor mínimo temporário em comparação com pontos próximos.](/diagrams/algebrica/max-min-4.png)

Se valem as seguintes condições:

\[\begin{align} f'(x) &< 0 \quad \text{para} \quad x < x_0 \\\ f'(x) &> 0 \quad \text{para} \quad x > x_0 \end{align} \]

então, \( x_0 \) é um ponto de **mínimo local** para a função \( f(x) \). Temos:

| | \[x_0 \]  
---|---|---  
\( f'(x) \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\( f(x) \)| \( \boldsymbol{\searrow} \)| \( \boldsymbol{\nearrow} \)  
  

Uma função pode ter no máximo um máximo global e no máximo um mínimo global, mas pode ter vários máximos locais e mínimos locais dentro de seu domínio. Pelo [Teorema de Fermat](<../fermat-theorem/>), os pontos de máximo e mínimo relativos de uma função diferenciável, localizados dentro do domínio da função, são **pontos estacionários**. Isso implica que a reta tangente em um ponto de máximo ou mínimo relativo é paralela ao eixo x. Nesse caso, a [derivada](<../derivatives/>) da função em \(x_0\) é zero, e temos \(f{\prime}(x_0) = 0\).

## Concavidade para cima e para baixo

Dizemos que a função \( f(x) \) é **côncava para cima** em \( x_0 \) se existe uma vizinhança \( I \) de \( x_0 \) tal que, para todo \( x \in I \) com \( x \neq x_0 \), a função \( f(x) \) assume valores maiores que os da reta \( y = t(x) \), que é a reta tangente ao gráfico de \( f(x) \) em \( x_0 \).

\[f(x) > t(x) \quad \forall x \in I - \lbrace x_0 \rbrace \]

![](/diagrams/algebrica/max-min-5.png)


De modo análogo, dizemos que a função \( f(x) \) é **côncava para baixo** em \( x_0 \) se existe uma vizinhança \( I \) de \( x_0 \) tal que, para todo \( x \in I \) com \( x \neq x_0 \), a função \( f(x) \) assume valores menores que os da reta \( y = t(x) \).

\[f(x) < t(x) \quad \forall x \in I - \lbrace x_0 \rbrace \]

![](/diagrams/algebrica/maximum-minimum-6-1.png)

Os conceitos de concavidade e convexidade são discutidos em detalhe e em sua formulação analítica no verbete [Convexidade e Concavidade de Funções](<../convexity-and-concavity-of-functions/>)

## Pontos de inflexão e mudança de concavidade

Um **ponto de inflexão** é um ponto onde a concavidade de uma função muda.

Consideremos o caso em que uma função \( y = f(x) \) está definida em um intervalo \( (a, b) \), e seja \( x_0 \in (a, b) \) um ponto onde \( f(x) \) é diferenciável, ou um ponto onde:

\[\lim_{x \to x_0} f'(x) = +\infty \quad \text{ou} \quad \lim_{x \to x_0} f'(x) = -\infty \]

O ponto \( x_0 \) é definido como ponto de inflexão se a função muda de concavidade em \( x_0 \).

![Um _ponto de inflexão_ é um ponto onde a concavidade de uma função muda.](/diagrams/algebrica/maximum-minimum-7.png)

Um ponto de inflexão é chamado horizontal se a tangente no ponto de inflexão é paralela ao eixo x. Quando a tangente é paralela ao eixo y, o ponto de inflexão é chamado vertical. Em todos os outros casos, como no caso mostrado na figura, ele é chamado oblíquo.

![](/diagrams/algebrica/maximum-minimum-8.png)

\( x_0 \) é um **ponto de inflexão horizontal** para uma função \( f(x) \) se \( f'(x) = 0 \) e o sinal de \( f'(x) \) é o mesmo\(^1\) para todo \( x \neq x_0 \) na vizinhança \( I \).

| | \[x_0 \]  
---|---|---  
\( f'(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\( f(x) \)| \( \boldsymbol{\nearrow} \)| \( \boldsymbol{\nearrow} \)  
  
###### Os sinais na vizinhança de \(x_0\) podem ser ambos positivos (como no esquema acima) ou ambos negativos.

## Como calcular os pontos de máximo e mínimo locais

Dada uma função contínua, para encontrar os pontos de máximo e mínimo locais, analisamos o sinal da primeira derivada. O procedimento envolve os seguintes passos:

  * Calcular a derivada \( f'(x) \) e determinar seu domínio para identificar pontos onde a função não é diferenciável (por exemplo, cúspides, bicos).

  * Estudar o sinal da derivada analisando onde \( f'(x) \) é positiva, negativa ou nula.

  * Identificar máximos e mínimos locais: um ponto \( x_0 \) é um máximo local se \( f'(x) \) muda de positiva para negativa em torno de \( x_0 \). Um ponto \( x_0 \) é um mínimo local se \( f'(x) \) muda de negativa para positiva em torno de \( x_0 \).


## Exemplo 1

Vamos calcular os pontos de máximo e mínimo locais da seguinte função:

\[y = f(x) = x^3 - \frac{1}{2}x^2 \]


Sendo uma [função polinomial](<../polynomial-function/>), ela é contínua e diferenciável para todo \( x \in \mathbb{R} \). Portanto, ela não possui pontos de descontinuidade dentro de seu domínio. Vamos agora calcular a primeira derivada da função. Obtemos:

\[f'(x) = 3x^2 - x\]


Agora, estudamos o sinal da derivada impondo: \[3x^2 - x > 0 \]

Passando à equação associada, obtemos:

\[3x^2 - x = 0 \implies x(3x -1) = 0\]

A equação é satisfeita para \( x = 0 \) e \( x = \dfrac{1}{3} \).


Voltando à inequação, obtemos que \( f'(x) > 0 \) para \( x < 0 \) e \( x > \dfrac{1}{3} \).


Vamos agora representar o quadro de sinais e observar que a função é crescente para \( x < 0 \), decrescente para \( 0 < x < \dfrac{1}{3} \), e crescente novamente para \( x > \dfrac{1}{3} \).

| | \[0 \]| \[+\dfrac{1}{3} \]  
---|---|---|---  
\( f'(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\( f(x) \)| \( \boldsymbol{\nearrow} \)| \( \boldsymbol{\searrow} \)| \( \boldsymbol{\nearrow} \)  
  

Para ( x = 0 ) a função assume o valor \( f(0) = 0^3 - \dfrac{1}{2}0^2 = 0 \). O ponto \( (0,0) \) é, portanto, um máximo local.


Para \( x = \dfrac{1}{3} \), a função assume o valor: \[\begin{align} f\left( \dfrac{1}{3} \right) &= \left( \dfrac{1}{3} \right)^3 - \dfrac{1}{2} \left( \dfrac{1}{3} \right)^2 \\\\[0.5em] &= \dfrac{1}{27} - \dfrac{1}{2} \times \dfrac{1}{9} \\\\[0.5em] &= -\dfrac{1}{54}\\\ \end{align} \]

O ponto \( \left( \dfrac{1}{3}, -\dfrac{1}{54} \right) \) é, portanto, um mínimo local. Dessa forma, encontramos os pontos de máximo e mínimo locais da função \(f(x)\).

## Como determinar a concavidade de uma função

Seja \( y = f(x) \) uma função contínua definida em uma vizinhança do ponto \( x_0 \), juntamente com sua primeira e segunda derivadas.

Se em \( x_0 \) temos \( f''(x_0) \neq 0 \), então:

  * A função é côncava para cima se \( f''(x_0) > 0 \).
  * A função é côncava para baixo se \( f''(x_0) < 0 \).


## Exemplo 2

Vamos considerar a função do Exemplo 1 e determinar sua [convexidade e concavidade](<../convexity-and-concavity-of-functions/>):

\[y = f(x) = x^3 - \frac{1}{2}x^2 \]


A segunda derivada da função é:

\[f''(x) = 6x - 1 \]

Vamos agora estudar o sinal impondo:

\[6x - 1 > 0 \implies x > \frac{1}{6} \]


Vamos representar o quadro de sinais, obtendo os intervalos em que a função é côncava para cima ou côncava para baixo.

| | \[0 \]  
---|---|---  
\( f''(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)  
\( f(x) \)| \( \boldsymbol{\bigcup} \)| \( \boldsymbol{\bigcap} \)  
Concavidade| Para cima| Para baixo  
  
Dessa forma, obtivemos os intervalos de concavidade da função.

## Identificando pontos de inflexão

Um ponto de inflexão ocorre quando a concavidade de uma função muda de sinal. Essa mudança indica uma transição de uma forma côncava para cima para uma forma côncava para baixo, ou vice-versa. Para determinar se um ponto é realmente um ponto de inflexão, precisamos verificar se a segunda derivada \(f{\prime}{\prime}(x)\) muda de sinal ao passar por esse ponto.

  * Um ponto \( x_0 \) é um ponto de inflexão horizontal se: \[f'(x_0) = 0, \quad f''(x_0) = 0 \] mas a concavidade muda de sinal na vizinhança de \( x_0 \). Nesse caso, a reta tangente em \( x_0 \) é horizontal.

  * Um ponto \( x_0 \) é um ponto de inflexão vertical se a função não é diferenciável em \( x_0 \) e a concavidade muda de sinal em torno de \( x_0 \). Esse tipo de ponto de inflexão frequentemente ocorre em pontos com bicos ou cúspides, onde a função é contínua mas não suave.

  * Um ponto \( x_0 \) é um ponto de inflexão oblíquo se: \[f'(x_0) \neq 0, \quad f''(x_0) = 0 \] e a concavidade muda de sinal em torno de \( x_0 \). Nesse caso, a reta tangente não é horizontal nem vertical, mas tem coeficiente angular não nulo.


## Exercícios para encontrar máximos, mínimos e pontos de inflexão de funções

  * \[\text{1. } \quad f(x) = x^3 - 6x^2 + 9x \] [solução](<#>)

  * \[\text{2. } \quad f(x) = \dfrac{x^2}{x^2 + 1} \] [solução](<#>)

  * \[\text{3. } \quad f(x) = \ln(x^2 + 1) \] [solução](<#>)

  * \[\text{4. } \quad f(x) = x e^{-x} \] [solução](<#>)

  * \[\text{5. } \quad f(x) = \sin(x) + \cos(x) \] [solução](<#>)

  * \[\text{5. } \quad f(x) = x^2 \ln(x) \] [solução](<#>)


##### As funções propostas foram cuidadosamente elaboradas para ajudá-lo a consolidar sua compreensão de máximos, mínimos e pontos de inflexão locais. Cada função exige que você calcule a primeira e a segunda derivadas, identifique pontos críticos e analise mudanças de concavidade. Algumas são mais diretas, enquanto outras envolvem manipulação algébrica ou expressões mistas ([polinomial](<../polynomials>), [exponencial](<../exponential-function/>), [logarítmica](<../logarithms/>) ou [trigonométrica](<../unit-circle/>)). Tente determinar e classificar todos os pontos relevantes de forma independente antes de verificar as soluções.
