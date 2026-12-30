> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) de Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 5.4 Fórmulas de integração e o teorema da variação líquida

### Objetivos de aprendizagem

- 5.4.1 Aplicar as fórmulas básicas de integração.
- 5.4.2 Explicar o significado do teorema da variação líquida.
- 5.4.3 Usar o teorema da variação líquida para resolver problemas aplicados.
- 5.4.4 Aplicar as integrais de funções ímpares e pares.

Nesta seção, usamos algumas fórmulas básicas de integração estudadas anteriormente para resolver alguns problemas aplicados importantes. É importante observar que essas fórmulas são apresentadas em termos de integrais *indefinidas*. Embora as integrais definidas e indefinidas estejam intimamente relacionadas, há algumas diferenças fundamentais a ter em mente. Uma integral definida é um número (quando os limites de integração são constantes) ou uma única função (quando um ou ambos os limites de integração são variáveis). Uma integral indefinida representa uma família de funções, todas diferindo por uma constante. À medida que você se familiarizar mais com a integração, você vai desenvolver uma intuição sobre quando usar integrais definidas e quando usar integrais indefinidas. Você naturalmente escolherá a abordagem correta para um dado problema sem pensar muito nisso. No entanto, até que esses conceitos estejam solidificados em sua mente, pense com cuidado sobre se você precisa de uma integral definida ou de uma integral indefinida e certifique-se de estar usando a notação adequada com base na sua escolha.

### Fórmulas básicas de integração

Lembre-se das fórmulas de integração apresentadas na tabela em Primitivas e da regra sobre propriedades das integrais definidas. Vejamos alguns exemplos de como aplicar essas regras.

### Exemplo 5.23

#### Integrando uma função usando a regra da potência

Use a regra da potência para integrar a função ${\int_{1}^{4}{\sqrt{t}\left( {1 + t} \right)dt}}.$

#### Solução

O primeiro passo é reescrever a função e simplificá-la para que possamos aplicar a regra da potência:

$$
\begin{array}{cl}
{\int_{1}^{4}{\sqrt{t}(1 + t)dt}} & {= {\int_{1}^{4}{t^{1\text{/}2}(1 + t)dt}}} \\
 & \\
 & {= {\int_{1}^{4}{\left( {t^{1\text{/}2} + t^{3\text{/}2}} \right)dt}}.}
\end{array}
$$

Agora aplique a regra da potência:

$$
\begin{array}{cl}
{\int_{1}^{4}{\left( {t^{1\text{/}2} + t^{3\text{/}2}} \right)dt}} & {= \left. \left( {\frac{2}{3}t^{3\text{/}2} + \frac{2}{5}t^{5\text{/}2}} \right) \right|_{1}^{4}} \\
 & {= \left\lbrack {\frac{2}{3}{(4)}^{3\text{/}2} + \frac{2}{5}{(4)}^{5\text{/}2}} \right\rbrack - \left\lbrack {\frac{2}{3}{(1)}^{3\text{/}2} + \frac{2}{5}{(1)}^{5\text{/}2}} \right\rbrack} \\
 & {= \frac{256}{15}.}
\end{array}
$$

### Ponto de verificação 5.21

Encontre a integral definida de $f(x) = x^{2} - 3x$ no intervalo $\left\lbrack {1,3} \right\rbrack.$

### O teorema da variação líquida

O teorema da variação líquida considera a integral de uma *taxa de variação*. Ele afirma que, quando uma quantidade varia, o novo valor é igual ao valor inicial mais a integral da taxa de variação dessa quantidade. A fórmula pode ser expressa de duas maneiras. A segunda é mais familiar; é simplesmente a integral definida.

### Teorema 5.6

#### Teorema da variação líquida

O novo valor de uma quantidade que varia é igual ao valor inicial mais a integral da taxa de variação:

$$
\begin{matrix}
 \\
 \\
{F(b) = F(a) + {\int_{a}^{b}{F'(x)dx}}} \\
\text{ou} \\
{{\int_{a}^{b}{F'(x)dx = F(b) - F(a)}}.}
\end{matrix}
$$

(5.18)

Subtraindo $F(a)$ de ambos os lados da primeira equação, obtemos a segunda equação. Como são fórmulas equivalentes, qual delas usamos depende da aplicação.

O significado do teorema da variação líquida está nos resultados. A variação líquida pode ser aplicada a área, distância e volume, para citar apenas algumas aplicações. A variação líquida considera automaticamente as quantidades negativas, sem precisar escrever mais de uma integral. Para ilustrar, vamos aplicar o teorema da variação líquida a uma função velocidade em que o resultado é o deslocamento.

Vimos um exemplo simples disso em A integral definida. Suponha que um carro se mova para o norte (a direção positiva) a 40 mph entre 14h e 16h, e então o carro se mova para o sul a 30 mph entre 16h e 17h. Podemos representar graficamente esse movimento como mostra a Figura 5.32.

![O gráfico mostra a velocidade em função do tempo para o movimento dado de um carro.](/diagrams/calculus/speed-time-areas.svg)

*Figura 5.32 O gráfico mostra a velocidade em função do tempo para o movimento dado de um carro.*

Assim como fizemos antes, podemos usar integrais definidas para calcular o deslocamento líquido, bem como a distância total percorrida. O deslocamento líquido é dado por

$$
\begin{array}{cl}
{{\int_{2}^{5}v}(t)dt} & {= {\int_{2}^{4}4}0dt + \int_{4}^{5}-30dt} \\
 & {= 80 - 30} \\
 & {= 50.}
\end{array}
$$

Assim, às 17h o carro está 50 mi ao norte de sua posição inicial. A distância total percorrida é dada por

$$
\begin{array}{cl}
 & \\
 & \\
{\int_{2}^{5}\left| {v(t)} \right|dt} & {= {\int_{2}^{4}4}0dt + \int_{4}^{5}30dt} \\
 & {= 80 + 30} \\
 & {= 110.}
\end{array}
$$

Portanto, entre 14h e 17h, o carro percorreu um total de 110 mi.

Em resumo, o deslocamento líquido pode incluir valores positivos e negativos. Em outras palavras, a função velocidade considera tanto a distância para frente quanto a distância para trás. Para encontrar o deslocamento líquido, integre a função velocidade no intervalo. A distância total percorrida, por outro lado, é sempre positiva. Para encontrar a distância total percorrida por um objeto, independentemente da direção, precisamos integrar o valor absoluto da função velocidade.

### Exemplo 5.24

#### Encontrando o deslocamento líquido

Dada uma função velocidade $v(t) = 3t - 5$ (em metros por segundo) para uma partícula em movimento do tempo $t = 0$ ao tempo $t = 3,$ encontre o deslocamento líquido da partícula.

#### Solução

Aplicando o teorema da variação líquida, temos

$$
\begin{array}{ll}
{\int_{0}^{3}{\left( {3t - 5} \right)dt}} & {= \frac{3t^{2}}{2} - 5t|_{0}^{3}} \\
 & \\
 & {= \left\lbrack {\frac{3(3)^{2}}{2} - 5(3)} \right\rbrack - 0} \\
 & {= \frac{27}{2} - 15} \\
 & {= \frac{27}{2} - \frac{30}{2}} \\
 & {= - \frac{3}{2}.}
\end{array}
$$

O deslocamento líquido é $- \frac{3}{2}$ m (Figura 5.33).

![O gráfico mostra a velocidade em função do tempo para uma partícula que se move com uma função velocidade linear.](/diagrams/calculus/linear-velocity-areas.svg)

*Figura 5.33 O gráfico mostra a velocidade em função do tempo para uma partícula que se move com uma função velocidade linear.*

### Exemplo 5.25

#### Encontrando a distância total percorrida

Use o Exemplo 5.24 para encontrar a distância total percorrida por uma partícula de acordo com a função velocidade $v(t) = 3t - 5$ m/s no intervalo de tempo $\left\lbrack {0,3} \right\rbrack.$

#### Solução

A distância total percorrida inclui tanto os valores positivos quanto os negativos. Portanto, devemos integrar o valor absoluto da função velocidade para encontrar a distância total percorrida.

Para continuar com o exemplo, use duas integrais para encontrar a distância total. Primeiro, encontre a interseção com o eixo *t* da função, pois é aí que ocorre a divisão do intervalo. Iguale a equação a zero e resolva para *t*. Assim,

$$
\begin{array}{cll}
{3t - 5} & = & 0 \\
{3t} & = & 5 \\
t & = & {\frac{5}{3}.}
\end{array}
$$

Os dois subintervalos são $\left\lbrack {0,\frac{5}{3}} \right\rbrack$ e $\left\lbrack {\frac{5}{3},3} \right\rbrack.$ Para encontrar a distância total percorrida, integre o valor absoluto da função. Como a função é negativa no intervalo $\left\lbrack {0,\frac{5}{3}} \right\rbrack,$ temos $\left| {v(t)} \right| = \text{-}v(t)$ nesse intervalo. Em $\left\lbrack {\frac{5}{3},3} \right\rbrack,$ a função é positiva, então $\left| {v(t)} \right| = v(t).$ Assim, temos

$$
\begin{array}{cl}
 & \\
 & \\
{\int_{0}^{3}{\left| {v(t)} \right|dt}} & {= {\int_{0}^{5\text{/}3}{\text{−}v(t)dt + {\int_{5\text{/}3}^{3}v}(t)dt}}} \\
 & \\
 & {= {\int_{0}^{5\text{/}3}5} - 3tdt + {\int_{5\text{/}3}^{3}3}t - 5dt} \\
 & {= \left. \left( {5t - \frac{3t^{2}}{2}} \right) \right|_{0}^{5\text{/}3} + \left. \left( {\frac{3t^{2}}{2} - 5t} \right) \right|_{5\text{/}3}^{3}} \\
 & {= \left\lbrack {5\left( \frac{5}{3} \right) - \frac{3\left( {5\text{/}3} \right)^{2}}{2}} \right\rbrack - 0 + \left\lbrack {\frac{27}{2} - 15} \right\rbrack - \left\lbrack {\frac{3\left( {5\text{/}3} \right)^{2}}{2} - \frac{25}{3}} \right\rbrack} \\
 & {= \frac{25}{3} - \frac{25}{6} + \frac{27}{2} - 15 - \frac{25}{6} + \frac{25}{3}} \\
 & {= \frac{41}{6}.}
\end{array}
$$

Assim, a distância total percorrida é $\frac{41}{6}$ m.

### Ponto de verificação 5.22

Encontre o deslocamento líquido e a distância total percorrida em metros, dada a função velocidade $f(t) = \frac{1}{2}e^{t} - 2$ no intervalo $\left\lbrack {0,2} \right\rbrack.$

### Aplicando o teorema da variação líquida

O teorema da variação líquida pode ser aplicado ao fluxo e ao consumo de fluidos, como mostra o Exemplo 5.26.

### Exemplo 5.26

#### Quantos galões de gasolina são consumidos?

Se o motor de um barco a motor é ligado em $t = 0$ e o barco consome gasolina à taxa de $5 - 0,1t^{3}$ gal/h, quanta gasolina é usada nas primeiras 2 horas?

#### Solução

Expresse o problema como uma integral definida, integre e calcule usando o Teorema Fundamental do Cálculo. Os limites de integração são os extremos do intervalo $\left\lbrack {0,2} \right\rbrack.$ Temos

$$
\int_{0}^{2}\left( 5 - 0,1t^{3} \right)dt = \left( 5t–0,1\frac{t^{4}}{4} \right)\left. \middle| {}_{2} \right._{0} = \left\lbrack 5(2)–0,1\frac{(2)^{4}}{4} \right\rbrack –0 = 10–0,4 = 9,6
$$

Assim, o barco a motor usa 9,6 gal de gasolina em 2 horas.

### Exemplo 5.27

#### Abertura do capítulo: barcos a vela de gelo

![Uma imagem de um barco a vela de gelo em ação.](/diagrams/calculus/5.34.png)

*Figura 5.34 (crédito: modificação do trabalho de Carter Brown, Flickr)*

Como vimos no início do capítulo, os melhores velejadores de barcos a vela de gelo (Figura 5.1) podem atingir velocidades de até cinco vezes a velocidade do vento. Andrew é um velejador intermediário, porém, então ele atinge velocidades iguais a apenas o dobro da velocidade do vento. Suponha que Andrew leve seu barco a vela de gelo para fora uma manhã, quando uma brisa leve de 5 mph vem soprando a manhã toda. Enquanto Andrew prepara seu barco a vela de gelo, porém, o vento começa a aumentar. Durante sua primeira meia hora de velejo, a velocidade do vento aumenta de acordo com a função $v(t) = 20t + 5.$ Na segunda meia hora do passeio de Andrew, o vento permanece constante a 15 mph. Em outras palavras, a velocidade do vento é dada por

$$
v(t) = \left\{ \begin{array}{lll}
{20t + 5} & \text{para} & {0 \leq t \leq \frac{1}{2}} \\
15 & \text{para} & {\frac{1}{2} \leq t \leq 1.}
\end{array} \right.
$$

Lembrando que o barco a vela de gelo de Andrew viaja ao dobro da velocidade do vento, e supondo que ele se mova em linha reta afastando-se de seu ponto de partida, a que distância Andrew está de seu ponto de partida após 1 hora?

#### Solução

Para descobrir o quão longe Andrew viajou, precisamos integrar sua velocidade, que é o dobro da velocidade do vento. Então

Distância $= {\int_{0}^{1}{2v(t)dt}}.$

Substituindo as expressões que nos foram dadas para $v(t),$ obtemos

$$
\begin{array}{cl}
{\int_{0}^{1}{2v(t)dt}} & {= {\int_{0}^{1\text{/}2}{2v(t)dt + {\int_{1\text{/}2}^{1}{2v(t)dt}}}}} \\
 & {= {\int_{0}^{1\text{/}2}{2\left( {20t + 5} \right)dt + {\int_{1\text{/}2}^{1}{2(15)dt}}}}} \\
 & {= {\int_{0}^{1\text{/}2}{\left( {40t + 10} \right)dt + {\int_{1\text{/}2}^{1}{30dt}}}}} \\
 & {= \left\lbrack {20t^{2} + 10t} \right\rbrack{|_{0}^{1\text{/}2} + \left\lbrack {30t} \right\rbrack|_{1\text{/}2}^{1}}} \\
 & {= \left( {\frac{20}{4} + 5} \right) - 0 + \left( {30 - 15} \right)} \\
 & {= 25.}
\end{array}
$$

Andrew está 25 mi de seu ponto de partida após 1 hora.

### Ponto de verificação 5.23

Suponha que, em vez de permanecer constante durante a segunda meia hora do passeio de Andrew, o vento comece a diminuir de acordo com a função $v(t) = -10t + 20.$ Em outras palavras, a velocidade do vento é dada por

$$
v(t) = \left\{ \begin{array}{lll}
{20t + 5} & \text{para} & {0 \leq t \leq \frac{1}{2}} \\
{- 10t + 15} & \text{para} & {\frac{1}{2} \leq t \leq 1.}
\end{array} \right.
$$

Nessas condições, a que distância de seu ponto de partida está Andrew após 1 hora?

### Integrando funções pares e ímpares

Vimos em Funções e gráficos que uma função par é uma função na qual $f\left( {\text{-}x} \right) = f(x)$ para todo *x* no domínio, ou seja, o gráfico da curva não se altera quando *x* é substituído por −*x*. Os gráficos de funções pares são simétricos em relação ao eixo *y*. Uma função ímpar é aquela na qual $f\left( {\text{-}x} \right) = \text{-}f(x)$ para todo *x* no domínio, e o gráfico da função é simétrico em relação à origem.

As integrais de funções pares, quando os limites de integração vão de −*a* a *a*, envolvem duas áreas iguais, porque são simétricas em relação ao eixo *y*. As integrais de funções ímpares, quando os limites de integração são igualmente $\left\lbrack {\text{-}a,a} \right\rbrack,$ resultam em zero porque as áreas acima e abaixo do eixo *x* são iguais.

### Regra: integrais de funções pares e ímpares

Para funções pares contínuas tais que $f\left( {\text{-}x} \right) = f(x),$

$$
{\int_{\text{−}a}^{a}{f(x)dx = 2{\int_{0}^{a}{f(x)dx}}}}.
$$

Para funções ímpares contínuas tais que $f\left( {\text{-}x} \right) = \text{-}f(x),$

$$
{\int_{\text{−}a}^{a}{f(x)dx = 0}}.
$$

### Exemplo 5.28

#### Integrando uma função par

Integre a função par $\int_{-2}^{2}{\left( {3x^{8} - 2} \right)dx}$ e verifique que a fórmula de integração para funções pares é válida.

#### Solução

A simetria aparece nos gráficos da Figura 5.35. O gráfico (a) mostra a região abaixo da curva e acima do eixo *x*. Temos que ampliar muito esse gráfico para ver a região. O gráfico (b) mostra a região acima da curva e abaixo do eixo *x*. A área com sinal dessa região é negativa. Ambas as visualizações ilustram a simetria em relação ao eixo *y* de uma função par. Temos

$$
\begin{array}{ll}
{\int_{-2}^{2}{\left( {3x^{8} - 2} \right)dx}} & {= \left( {\frac{x^{9}}{3} - 2x} \right)|_{-2}^{2}} \\
 & \\
 & \\
 & {= \left\lbrack {\frac{(2)^{9}}{3} - 2(2)} \right\rbrack - \left\lbrack {\frac{(-2)^{9}}{3} - 2(-2)} \right\rbrack} \\
 & {= \left( {\frac{512}{3} - 4} \right) - \left( {- \frac{512}{3} + 4} \right)} \\
 & {= \frac{1000}{3}.}
\end{array}
$$

Para verificar a fórmula de integração para funções pares, podemos calcular a integral de 0 a 2 e dobrá-la, depois conferir se obtemos a mesma resposta.

$$
\begin{array}{ll}
{\int_{0}^{2}{\left( {3x^{8} - 2} \right)dx}} & {= \left( {\frac{x^{9}}{3} - 2x} \right)|_{0}^{2}} \\
 & \\
 & {= \frac{512}{3} - 4} \\
 & {= \frac{500}{3}}
\end{array}
$$

Como $2 \cdot \frac{500}{3} = \frac{1000}{3},$ verificamos a fórmula para funções pares nesse exemplo específico.

![O gráfico (a) mostra a área positiva entre a curva e o eixo *x*, enquanto o gráfico (b) mostra a área negativa entre a curva e o eixo *x*. Ambas as visualizações mostram a simetria em relação ao eixo *y*.](/diagrams/calculus/power-positive-negative.svg)

*Figura 5.35 O gráfico (a) mostra a área positiva entre a curva e o eixo *x*, enquanto o gráfico (b) mostra a área negativa entre a curva e o eixo *x*. Ambas as visualizações mostram a simetria em relação ao eixo *y*.*

### Exemplo 5.29

#### Integrando uma função ímpar

Calcule a integral definida da função ímpar $-5\text{sin} x$ no intervalo $\left\lbrack {\text{-}\pi,\pi} \right\rbrack.$

#### Solução

O gráfico é mostrado na Figura 5.36. Podemos ver a simetria em relação à origem pela área positiva acima do eixo *x* em $\left\lbrack {\text{-}\pi,0} \right\rbrack,$ e pela área negativa abaixo do eixo *x* em $\left\lbrack {0,\pi} \right\rbrack.$ Temos

$$
\begin{array}{ll}
{\int_{\text{−}\pi}^{\pi}{-5\text{sin} xdx}} & {= -5\left( {\text{−}\text{cos} x} \right)|_{\text{−}\pi}^{\pi}} \\
 & \\
 & \\
 & {= 5\text{cos} x|_{\text{−}\pi}^{\pi}} \\
 & {= \left\lbrack {5\text{cos}\pi} \right\rbrack - \left\lbrack {5\text{cos}\left( {\text{−}\pi} \right)} \right\rbrack} \\
 & {= -5 - (-5)} \\
 & {= 0.}
\end{array}
$$

![O gráfico mostra áreas entre uma curva e o eixo *x* para uma função ímpar.](/diagrams/calculus/odd-function-areas.svg)

*Figura 5.36 O gráfico mostra áreas entre uma curva e o eixo *x* para uma função ímpar.*

### Ponto de verificação 5.24

Integre a função ${\int_{-2}^{2}{x^{4}dx}}.$
