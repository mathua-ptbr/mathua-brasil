> Conteúdo adaptado de [Algebrica](https://algebrica.org/gamma-distribution/), CC BY-NC 4.0

## Introdução à distribuição gama

A distribuição gama é uma distribuição de probabilidade contínua definida sobre a semirreta positiva. Ela é usada para modelar tempos de espera, durações de eventos e fenômenos em que contribuições independentes se acumulam ao longo do tempo. Ela tem origem na função gama, definida como

\[\Gamma(\alpha) = \int_{0}^{\infty} x^{\,\alpha - 1} e^{-x}\, dx \]

que estende o [fatorial](<../factorial/>) ao [domínio](<../determining-the-domain-of-a-function/>) real por meio da identidade \( \Gamma(n) = (n - 1)! \) para todo [inteiro](<../integers/>) positivo \( n \). Em geral, dizemos que uma [variável aleatória contínua](<../continuous-random-variables/>) \( X \) segue uma distribuição gama com parâmetros \( \alpha \) e \( \beta \) quando sua função densidade de probabilidade é dada por

\[G(x;\alpha,\beta)= \begin{cases} \dfrac{1}{\beta^{\alpha}\,\Gamma(\alpha)}\, x^{\alpha - 1}\, e^{-x/\beta} & x>0\\\\[10pt] 0 & x\leq 0 \end{cases} \]

  * \( \alpha \) é o parâmetro de forma: ele controla a rapidez com que a densidade cresce próximo à origem e determina o grau de assimetria. Valores maiores tornam a distribuição mais simétrica e deslocam o pico para a direita.
  * \( \beta \) é o parâmetro de escala: ele estica a distribuição horizontalmente. Aumentar \( \beta \) produz tempos médios de espera mais longos e uma dispersão maior.


O suporte da distribuição é a semirreta positiva, o que reflete o fato de ela modelar durações, tempos de espera ou outras grandezas que não podem assumir valores negativos. A interação entre \( \alpha \) e \( \beta \) molda o comportamento geral: \( \alpha \) governa a estrutura interna, enquanto \( \beta \) define a escala.

![Gráfico da distribuição gama para diferentes valores de parâmetros.](/diagrams/algebrica/gamma-distribution.png)

Quando \(\alpha\) cresce além de 1, a densidade gama deixa de ter pico em zero e passa a formar um máximo em um valor positivo de \( x \). À medida que \(\alpha\) aumenta, esse pico se desloca para a direita e a forma geral torna-se mais suave e menos assimétrica.


Como em qualquer distribuição contínua, a área total sob a curva de densidade deve ser igual a 1. Esse é o mesmo princípio que vale para a [distribuição normal](<../normal-distribution/>), cuja densidade [integra](<../definite-integrals/>) 1 em toda a reta real. A distribuição gama segue a mesma exigência: sua densidade é definida de modo que a integral sobre a semirreta positiva seja exatamente igual a 1. Formalmente, temos

\[\int_{0}^{+\infty} \frac{1}{\beta^{\alpha}\,\Gamma(\alpha)}\, x^{\alpha - 1}\, e^{-x/\beta}\, dx = 1 \]

Resolvendo a integral aplicando a [substituição](<../integration-by-substitution/>) \( x = \beta t \), que dá \( dx = \beta\, dt \), podemos reescrever a expressão como:

\[\int_{0}^{+\infty} \frac{1}{\beta^{\alpha}\,\Gamma(\alpha)}\, (\beta t)^{\alpha - 1} e^{-t}\, \beta\, dt \]

Depois de agrupar as potências de \( \beta \), isso se torna:

\[\frac{1}{\Gamma(\alpha)} \int_{0}^{+\infty} t^{\alpha - 1} e^{-t}\, dt \]

A integral do lado direito é exatamente a definição da função gama, então obtemos

\[\frac{1}{\Gamma(\alpha)} \cdot \Gamma(\alpha) = 1 \]

## Características principais

  * \[\text{1. } \quad f(x) = \frac{1}{\Gamma(\alpha)\,\beta^{\alpha}} \, x^{\alpha - 1} e^{-x/\beta} \quad x > 0 \]

  * \[\text{2. } \quad \mu = E(X) = \alpha\,\beta \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \alpha\,\beta ^{2} \]

  * \[\text{4. } \quad \sigma = \beta\,\sqrt{\alpha} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição gama, cuja densidade é definida por meio da função gama \(\Gamma(\alpha)\). Sua média e sua variabilidade dependem conjuntamente do parâmetro de forma \(\alpha\) e do parâmetro de escala \(\beta\), determinando como a distribuição modela tempos de espera e processos com assimetria positiva.

## Valor esperado da distribuição gama

Como apresentado na seção sobre variáveis aleatórias contínuas, o [valor esperado de uma variável aleatória contínua](<../mean-or-expected-value-of-a-random-variable/>) descreve a tendência central de sua distribuição e é definido como

\[\mu = E(X) = \int_{-\infty}^{+\infty} x\, f(x)\, dx \]

Essa fórmula geral se aplica a qualquer distribuição contínua, em que \( f(x) \) denota a função densidade de probabilidade da variável aleatória \( X \). Para a distribuição gama com parâmetro de forma \( \alpha \) e parâmetro de escala \( \beta \), a densidade é:

\[f(x;\alpha,\beta)=\frac{1}{\beta^{\alpha}\Gamma(\alpha)}\, x^{\alpha - 1} e^{-x/\beta} \quad x>0 \]

de modo que o valor esperado é calculado como:

\[\mu = E(X) = \int_{0}^{+\infty} x\, \frac{1}{\beta^{\alpha}\Gamma(\alpha)}\, x^{\alpha - 1} e^{-x/\beta}\, dx \]

Combinando as potências de \( x \), obtemos:

\[E(X) = \frac{1}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} x^{\alpha} e^{-x/\beta}\, dx \]

Para simplificar a integral, aplicamos a mudança de variável \( x = \beta t \), que dá \( dx = \beta\, dt \). Substituindo, temos:

\[E(X) = \frac{1}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} (\beta t)^{\alpha} e^{-t}\, \beta\, dt \]

Agrupando as potências de \( \beta \):

\[\begin{align} E(X) &= \frac{1}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} (\beta t)^{\alpha} e^{-t}, \beta, dt \\\\[0.6em] &= \frac{\beta^{\alpha}\,\beta}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} t^{\alpha} e^{-t}\, dt \\\\[0.6em] &= \frac{\beta}{\Gamma(\alpha)} \int_{0}^{+\infty} t^{\alpha} e^{-t}\, dt \end{align} \]

A integral restante é reconhecida como a função gama calculada em \( \alpha + 1 \):

\[\int_{0}^{+\infty} t^{\alpha} e^{-t}\, dt = \Gamma(\alpha + 1) \]

Usando a identidade \( \Gamma(\alpha + 1) = \alpha \Gamma(\alpha) \), encontramos

\[\mu = \alpha \beta \]

Isso mostra que a média da distribuição gama depende de ambos os parâmetros: \( \alpha \) molda como a massa se distribui ao longo do eixo positivo, enquanto \( \beta \) estica a distribuição horizontalmente, e o produto deles dá o valor médio da variável.


A distribuição gama às vezes é escrita em uma forma alternativa que usa um parâmetro de taxa em vez de um parâmetro de escala. Nesse caso, a densidade é expressa como:

\[f(x;\alpha,\beta)=\frac{\beta^{\alpha}}{\Gamma(\alpha)}, x^{\alpha - 1} e^{-\beta x} \quad x>0 \]

em que \( \beta \) agora desempenha o papel da taxa, que é o inverso da escala. Sob essa parametrização, o valor esperado se torna:

\[E(X) = \frac{\alpha}{\beta} \]

##### As duas expressões para a média são completamente consistentes: com um parâmetro de escala a média é \( \alpha\beta \), enquanto com um parâmetro de taxa ela é \( \alpha/\beta \). A diferença vem apenas da escolha da parametrização, não da distribuição em si.

## Variância da distribuição gama

A variância da distribuição gama pode ser obtida a partir da definição geral de [variância para variáveis aleatórias contínuas](<../variance-and-covariance-of-a-random-variable/>):

\[\sigma^{2} = E(X^{2}) - [E(X)]^{2} \]

Usando a expressão integral correspondente e substituindo a densidade gama, temos:

\[E(X^{2}) = \int_{0}^{+\infty} x^{2}\, \frac{1}{\beta^{\alpha}\Gamma(\alpha)}\, x^{\alpha - 1} e^{-x/\beta}\, dx \]

Combinando as potências de \( x \), isso se torna:

\[E(X^{2}) = \frac{1}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} x^{\alpha + 1} e^{-x/\beta}\, dx \]

Aplicando a mudança de variável \( x = \beta t \), podemos reescrever a integral como:

\[\begin{align} E(X^{2}) &= \frac{1}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} (\beta t)^{\alpha + 1} e^{-t}\, \beta\, dt \\\\[0.6em] &= \frac{\beta^{\alpha + 2}}{\beta^{\alpha}\Gamma(\alpha)} \int_{0}^{+\infty} t^{\alpha + 1} e^{-t}\, dt \\\\[0.6em] &= \frac{\beta^{2}}{\Gamma(\alpha)} \Gamma(\alpha + 2) \end{align} \]

Usando a identidade:

\[\Gamma(\alpha + 2) = (\alpha + 1)\alpha\, \Gamma(\alpha) \]

obtemos:

\[E(X^{2}) = \beta^{2} \alpha(\alpha + 1) \]

Como a média da distribuição gama é

\[E(X) = \alpha \beta \]

a variância se torna:

\[\sigma^{2} = \beta^{2}\alpha(\alpha + 1) - (\alpha\beta)^{2} = \alpha\beta^{2} \]


Assim como no valor esperado, quando a distribuição gama é escrita usando um parâmetro de taxa em vez de um parâmetro de escala, a expressão da variância também muda. Nessa forma, a variância da distribuição gama se torna:

\[\mathrm{Var}(X)=\frac{\alpha}{\beta^{2}} \]

##### Esse resultado é totalmente consistente com a versão com parâmetro de escala. É apenas uma maneira diferente de escrever a mesma distribuição.

## Casos especiais da distribuição gama

A distribuição gama inclui vários casos especiais importantes, cada um obtido escolhendo valores específicos para seus parâmetros. Um dos mais notáveis é a [distribuição exponencial](<../exponential-distribution/>), que surge quando \( \alpha = 1 \). Nessa situação, a densidade assume a forma mais simples

\[f(x;\lambda)= \begin{cases} \lambda e^{-\lambda x} & x>0\\\\[0.4em] 0 & x \le 0 \end{cases} \]

em que \( \lambda \) é o parâmetro de taxa que determina a rapidez com que a distribuição decai. A distribuição exponencial é frequentemente usada para modelar tempos de espera entre eventos sucessivos que ocorrem de forma independente e a uma taxa média constante, como o tempo entre chegadas em um [processo de Poisson](<../poisson-distribution/>).
