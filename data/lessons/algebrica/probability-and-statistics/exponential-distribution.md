> Conteúdo adaptado de [Algebrica](https://algebrica.org/exponential-distribution/), CC BY-NC 4.0

## O que é a distribuição exponencial de probabilidade

A **distribuição exponencial** caracteriza o tempo decorrido entre eventos aleatórios e independentes que ocorrem a uma taxa média constante. Ela é frequentemente aplicada para modelar tempos de espera, como o [intervalo](<../intervals/>) antes da chegada do próximo cliente ou da ocorrência de uma falha em uma máquina, oferecendo uma maneira simples e intuitiva de descrever processos governados pela aleatoriedade e pela continuidade ao longo do tempo. Em termos formais, dada uma variável aleatória \( X \) e um parâmetro real positivo \( \lambda \), a distribuição exponencial é definida pela seguinte função densidade de probabilidade:

\[f(x; \lambda) = \begin{cases} \lambda e^{-\lambda x} & \text{para } x > 0 \\\\[0.6em] 0 & \text{para } x \le 0 \end{cases} \]

  * \( \lambda \) é o parâmetro de taxa, que determina com que frequência os eventos ocorrem.
  * Um valor maior de \( \lambda \) corresponde a eventos que acontecem com mais frequência.
  * Um valor menor indica tempos de espera esperados mais longos entre os eventos.


Essa função representa um modelo de probabilidade contínuo que quantifica a probabilidade de esperar um certo tempo antes que um evento ocorra em um processo com taxa de ocorrência constante.

![](/diagrams/algebrica/exponential-distribution-1.png)

A partir da definição da distribuição exponencial, e como ilustrado na figura acima, podemos observar que a área total sob a curva de \( f(x; \lambda) \) é igual a um. Em outras palavras, a função densidade de probabilidade é normalizada, satisfazendo a propriedade fundamental

\[\int_{-\infty}^{+\infty} f(x; \lambda)\,dx = 1 \]

Como \( f(x; \lambda) = 0 \) para \( x \le 0 \), a [integral definida](<../definite-integrals/>) efetivamente se reduz a

\[\int_{0}^{+\infty} \lambda e^{-\lambda x}\,dx = \Bigl[-e^{-\lambda x}\Bigr]_{0}^{+\infty} = 1 \]

Portanto, a função densidade de probabilidade da distribuição exponencial satisfaz a condição de normalização

\[\int_{-\infty}^{+\infty} f(x; \lambda)\,dx = 1 \]

o que garante que a probabilidade total em todo o [domínio](<../determining-the-domain-of-a-function/>) seja igual a um, como exigido para qualquer distribuição de probabilidade contínua válida.

##### A soma de muitas variáveis aleatórias exponenciais independentes se aproxima da [distribuição normal](<../normal-distribution>), conforme afirmado pelo Teorema Central do Limite.

A distribuição exponencial recebe esse nome da [função exponencial](<../exponential-function/>) que molda sua densidade de probabilidade. O padrão decrescente da curva \( \lambda e^{-\lambda x} \) mostra como a probabilidade de observar tempos de espera mais longos diminui exponencialmente, destacando a ligação intrínseca entre o conceito de probabilidade e as propriedades matemáticas da função exponencial.

## Características principais

  * \[\text{1. } \quad f(x) = \lambda\, e^{-\lambda x} \quad x \ge 0 \]

  * \[\text{2. } \quad \mu = E(X) = \frac{1}{\lambda} \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \frac{1}{\lambda^{2}} \]

  * \[\text{4. } \quad \sigma = \frac{1}{\lambda} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição exponencial, mostrando como ela modela tempos de espera entre eventos, como sua média e sua variabilidade dependem do parâmetro de taxa \(\lambda\), e como sua natureza sem memória a distingue de outras distribuições contínuas.

## Valor esperado e variância da distribuição exponencial

Como apresentado na seção sobre variáveis aleatórias contínuas, o [valor esperado de uma variável aleatória contínua](<../mean-or-expected-value-of-a-random-variable/>) fornece uma medida de tendência central da distribuição e é definido como:

\[\mu = E(X) = \int_{-\infty}^{+\infty} x\,f(x)\,dx \]

Essa expressão é geral e se aplica a qualquer distribuição contínua, em que \( f(x) \) denota a função densidade de probabilidade da variável aleatória \( X \). No caso específico da distribuição exponencial, o valor esperado é obtido como

\[\mu = E(X) = \int_{0}^{+\infty} x\,\lambda e^{-\lambda x}\,dx = \frac{1}{\lambda} \]

Esse resultado representa o tempo médio de espera entre dois eventos consecutivos em um processo que ocorre a uma taxa constante \( \lambda \).


A variância da distribuição exponencial pode ser obtida a partir da definição geral de [variância para variáveis aleatórias contínuas](<../variance-and-covariance-of-a-random-variable/>):

\[\sigma^2 = E(X^2) - [E(X)]^2 \]

Usando a expressão integral correspondente e substituindo a função densidade exponencial, temos:

\[E(X^2) = \int_{0}^{+\infty} x^2 \lambda e^{-\lambda x}\,dx = \frac{2}{\lambda^2} \]

Portanto, a variância é

\[\sigma^2 = \frac{2}{\lambda^2} - \left(\frac{1}{\lambda}\right)^2 = \frac{1}{\lambda^2} \]

Isso mostra que a variabilidade da distribuição exponencial diminui à medida que o parâmetro de taxa \( \lambda \) aumenta, o que significa que frequências de eventos mais altas correspondem a tempos de espera mais curtos e mais consistentes.

## A função de sobrevivência da distribuição exponencial

A função de sobrevivência da distribuição exponencial expressa a probabilidade de que a variável aleatória \( X \) assuma um valor maior que um determinado limiar \( x \). Ela é definida como o complemento da função de distribuição acumulada:

\[S(x) = P(X > x) = 1 - F(x) \]

Para a distribuição exponencial com parâmetro de taxa \( \lambda > 0 \), a função de sobrevivência assume a forma

\[S(x) = e^{-\lambda x} \quad x \ge 0 \]

Essa função mostra que a probabilidade de “sobreviver” além de um certo tempo diminui exponencialmente à medida que \( x \) aumenta. Em outras palavras, quanto mais esperamos, menor a chance de que o evento ainda não tenha ocorrido.

## A propriedade sem memória

Uma propriedade importante de uma variável aleatória \( X \) que segue uma distribuição exponencial é a chamada propriedade sem memória. Essa característica pode ser expressa pela igualdade

\[P(X > s + t \mid X > s) = P(X > t) \]

o que significa que a probabilidade de esperar um tempo adicional \( t \) não depende de quanto tempo \( s \) já transcorreu. Em outras palavras, a distribuição exponencial “esquece” os eventos passados, o que a torna única entre as distribuições de probabilidade contínuas.

Partindo da definição de probabilidade condicional, podemos escrever:

\[P(X > s + t \mid X > s) = \frac{P(X > s + t)}{P(X > s)} \]

Substituindo a função de sobrevivência da distribuição exponencial, obtemos:

\[\begin{align} P(X > s + t \mid X > s) &= \frac{\int_{s+t}^{+\infty} \lambda e^{-\lambda x}\,dx} {\int_{s}^{+\infty} \lambda e^{-\lambda x}\,dx} \\\\[0.6em] &= \frac{e^{-\lambda (s + t)}}{e^{-\lambda s}} \\\\[0.6em] &= e^{-\lambda t} \end{align} \]

Por fim, observando que \( e^{-\lambda t} = P(X > t) \), podemos concluir que

\[P(X > s + t \mid X > s) = P(X > t) \]

Isso confirma que a distribuição exponencial não tem memória dos eventos passados. A probabilidade de esperar um tempo adicional \( t \) permanece a mesma, independentemente de quanto tempo \( s \) já transcorreu.

## Exemplo 1

Um certo tipo de lâmpada tem tempo de vida que segue uma distribuição exponencial com parâmetro de taxa \( \lambda = 0{,}002 \) falhas por hora.

  * Encontre a probabilidade de que uma lâmpada dure mais de 400 horas.
  * Determine a probabilidade de que uma lâmpada dure entre 200 e 600 horas.
  * Calcule o tempo de vida esperado e a variância da duração da lâmpada.


Para encontrar a probabilidade de que a lâmpada funcione por mais de 400 horas, usamos a função de sobrevivência da distribuição exponencial:

\[P(X > x) = e^{-\lambda x} \]

Substituindo o valor dado de \( \lambda = 0{,}002 \) e \( x = 400 \), obtemos

\[P(X > 400) = e^{-0{,}002 \times 400} = e^{-0{,}8} \approx 0{,}4493 \]

Isso significa que há aproximadamente 44,9% de probabilidade de que a lâmpada dure além de 400 horas.


Para determinar a probabilidade de que o tempo de vida da lâmpada esteja entre 200 e 600 horas, calculamos a diferença entre as probabilidades de durar mais de 200 horas e mais de 600 horas:

\[\begin{align} P(200 < X < 600) &= P(X > 200) - P(X > 600) \\\\[0.6em] &= e^{-0{,}002 \times 200} - e^{-0{,}002 \times 600} \\\\[0.6em] &= e^{-0{,}4} - e^{-1{,}2} \approx 0{,}6703 - 0{,}3010 = 0{,}3693 \end{align} \]

Assim, há aproximadamente 36,9% de probabilidade de que a lâmpada funcione entre 200 e 600 horas.


O tempo de vida esperado de uma lâmpada que segue uma distribuição exponencial é dado pelo inverso do parâmetro de taxa:

\[E(X) = \frac{1}{\lambda} = \frac{1}{0{,}002} = 500 \quad \text{horas} \]

Isso significa que, em média, espera-se que uma lâmpada dure 500 horas antes de falhar.

A variância, que mede a dispersão da distribuição, é obtida como o quadrado do tempo de vida médio:

\[\sigma^2 = \frac{1}{\lambda^2} = \frac{1}{(0{,}002)^2} = 250000 \]

Consequentemente, o desvio padrão é:

\[\sigma = \sqrt{\sigma^2} = 500 \ \text{horas} \]

Recapitulando os resultados do exercício, temos:

\[\begin{aligned} &P(X > 400) = 0{,}4493 \\\\[6px] &P(200 < X < 600) = 0{,}3693 \\\\[6px] &E(X) = 500 \ \text{horas} \\\\[6px] &\sigma^2 = \mathrm{Var}(X) = 250000 \\\\[6px] &\sigma = 500 \ \text{horas} \end{aligned} \]

## Conexão com a distribuição gama

A distribuição exponencial pode ser vista como um dos casos especiais mais simples da [distribuição gama](<../gamma-distribution>). Em particular, ao definir o parâmetro de forma da distribuição gama como \( \alpha = 1 \), a densidade gama:

\[G(x;\alpha,\beta) = \frac{1}{\beta^{\alpha}\Gamma(\alpha)}\, x^{\alpha - 1} e^{-x/\beta} \quad x>0 \]

simplifica-se consideravelmente. Quando \( \alpha = 1 \), temos \( \Gamma(1) = 1 \) e o termo \( x^{\alpha - 1} \) torna-se \( x^{0} = 1 \). A densidade, portanto, reduz-se a

\[G(x;1,\beta)=\frac{1}{\beta} e^{-x/\beta} \quad x>0 \]

que é exatamente a distribuição exponencial com parâmetro de escala \( \beta \). Se passarmos para a parametrização por taxa, definindo \( \lambda = 1/\beta \), a mesma expressão torna-se \[G(x;\lambda)=\lambda\, e^{-\lambda x} \quad x>0 \]

Isso mostra que a distribuição exponencial é simplesmente a distribuição gama com forma igual a um.
