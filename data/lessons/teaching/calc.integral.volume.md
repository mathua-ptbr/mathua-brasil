> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 6.3 Volumes de Revolução: Cascas Cilíndricas

### Objetivos de Aprendizagem

- 6.3.1 Calcular o volume de um sólido de revolução usando o método das cascas cilíndricas.
- 6.3.2 Comparar os diferentes métodos para calcular um volume de revolução.

Nesta seção, examinamos o método das cascas cilíndricas, o último método para encontrar o volume de um sólido de revolução. Podemos usar esse método nos mesmos tipos de sólidos que o método dos discos ou o método dos anéis; no entanto, com os métodos dos discos e dos anéis, integramos ao longo do eixo coordenado paralelo ao eixo de revolução. Com o método das cascas cilíndricas, integramos ao longo do eixo coordenado *perpendicular* ao eixo de revolução. A capacidade de escolher qual variável de integração queremos usar pode ser uma vantagem significativa com funções mais complicadas. Além disso, a geometria específica do sólido às vezes torna o método das cascas cilíndricas mais atraente do que o método dos anéis. Na última parte desta seção, revisamos todos os métodos para encontrar volume que estudamos e apresentamos algumas diretrizes para ajudar você a determinar qual método usar em uma dada situação.

### O Método das Cascas Cilíndricas

Novamente, estamos trabalhando com um sólido de revolução. Como antes, definimos uma região $R,$ limitada superiormente pelo gráfico de uma função $y = f(x),$ inferiormente pelo $x\text{-eixo,}$ e à esquerda e à direita pelas retas $x = a$ e $x = b,$ respectivamente, como mostra a Figura 6.25(a). Em seguida, giramos essa região em torno do eixo *y*, como mostra a Figura 6.25(b). Observe que isso é diferente do que fizemos antes. Anteriormente, regiões definidas em termos de funções de $x$ eram giradas em torno do $x\text{-eixo}$ ou de uma reta paralela a ele.

![(a) Uma região limitada pelo gráfico de uma função de x. (b) O sólido de revolução formado quando a região é girada em torno do eixo y.](/diagrams/calculus/revolved-cup.svg)

*Figura 6.25 (a) Uma região limitada pelo gráfico de uma função de $x.$ (b) O sólido de revolução formado quando a região é girada em torno do $y\text{-eixo}\text{.}$*

Como fizemos muitas vezes antes, particionamos o intervalo $\left\lbrack {a,b} \right\rbrack$ usando uma partição regular, $P = \left\{ {x_{0},x_{1}\text{,…},x_{n}} \right\}$ e, para $i = 1,2\text{,…},n,$ escolhemos um ponto $x_{i}^{*} \in \left\lbrack {x_{i - 1},x_{i}} \right\rbrack.$ Em seguida, construímos um retângulo sobre o intervalo $\left\lbrack {x_{i - 1},x_{i}} \right\rbrack$ de altura $f(x_{i}^{*})$ e largura $\text{Δ}x.$ Um retângulo representativo é mostrado na Figura 6.26(a). Quando esse retângulo é girado em torno do eixo *y*, em vez de um disco ou um anel, obtemos uma casca cilíndrica, como mostra a figura a seguir.

![(a) Um retângulo representativo. (b) Quando esse retângulo é girado em torno do eixo y, o resultado é uma casca cilíndrica. (c) Quando juntamos todas as cascas, obtemos uma aproximação do sólido original.](/diagrams/calculus/shell-approximation.svg)

*Figura 6.26 (a) Um retângulo representativo. (b) Quando esse retângulo é girado em torno do $y\text{-eixo},$ o resultado é uma casca cilíndrica. (c) Quando juntamos todas as cascas, obtemos uma aproximação do sólido original.*

Para calcular o volume dessa casca, considere a Figura 6.27.

![Calculando o volume da casca.](/diagrams/calculus/shell-strip.svg)

*Figura 6.27 Calculando o volume da casca.*

A casca é um cilindro, então seu volume é a área da seção transversal multiplicada pela altura do cilindro. As seções transversais são anéis (regiões em forma de anel, essencialmente, círculos com um furo no centro), com raio externo $x_{i}$ e raio interno $x_{i - 1}.$ Assim, a área da seção transversal é $\pi x_{i}^{2} - \pi x_{i - 1}^{2}.$ A altura do cilindro é $f(x_{i}^{*}).$ Então o volume da casca é

$$
\begin{array}{cl}
V_{\text{casca}} & {= f(x_{i}^{*})(\pi x_{i}^{2} - \pi x_{i - 1}^{2})} \\
 & {= \pi f(x_{i}^{*})\left( {x_{i}^{2} - x_{i - 1}^{2}} \right)} \\
 & {= \pi f(x_{i}^{*})\left( {x_{i} + x_{i - 1}} \right)\left( {x_{i} - x_{i - 1}} \right)} \\
 & {= 2\pi f(x_{i}^{*})\left( \frac{x_{i} + x_{i - 1}}{2} \right)\left( {x_{i} - x_{i - 1}} \right).}
\end{array}
$$

Observe que $x_{i} - x_{i - 1} = \text{Δ}x,$ então temos

$$
V_{\text{casca}} = 2\pi f(x_{i}^{*})\left( \frac{x_{i} + x_{i - 1}}{2} \right)\text{Δ}x.
$$

Além disso, $\frac{x_{i} + x_{i - 1}}{2}$ é tanto o ponto médio do intervalo $\left\lbrack {x_{i - 1},x_{i}} \right\rbrack$ quanto o raio médio da casca, e podemos aproximar isso por $x_{i}^{*}.$ Temos então

$$
V_{\text{casca}} \approx 2\pi f(x_{i}^{*})x_{i}^{*}\text{Δ}x.
$$

Outra forma de pensar nisso é imaginar fazer um corte vertical na casca e depois abri-la para formar uma placa plana (Figura 6.28).

![(a) Faça um corte vertical em uma casca representativa. (b) Abra a casca para formar uma placa plana.](/diagrams/calculus/shell-cut-plate.svg)

*Figura 6.28 (a) Faça um corte vertical em uma casca representativa. (b) Abra a casca para formar uma placa plana.*

Na realidade, o raio externo da casca é maior que o raio interno e, portanto, a borda traseira da placa seria um pouco mais longa que a borda frontal da placa. No entanto, podemos aproximar a casca achatada por uma placa plana de altura $f(x_{i}^{*}),$ largura $2\pi x_{i}^{*},$ e espessura $\text{Δ}x$ (Figura 6.28). O volume da casca, então, é aproximadamente o volume da placa plana. Multiplicando a altura, a largura e a profundidade da placa, obtemos

$$
V_{\text{casca}} \approx f(x_{i}^{*})\left( {2\pi x_{i}^{*}} \right)\text{Δ}x,
$$

que é a mesma fórmula que tínhamos antes.

Para calcular o volume do sólido inteiro, somamos então os volumes de todas as cascas e obtemos

$$
V \approx \sum\limits_{i = 1}^{n}\left( {2\pi x_{i}^{*}f(x_{i}^{*})\text{Δ}x} \right).
$$

Aqui temos outra soma de Riemann, desta vez para a função $2\pi xf(x).$ Tomando o limite quando $n\rightarrow\infty$ obtemos

$$
V = \underset{n\rightarrow\infty}{\text{lim}}\sum\limits_{i = 1}^{n}\left( {2\pi x_{i}^{*}f(x_{i}^{*})\text{Δ}x} \right) = {\int_{a}^{b}\left( {2\pi xf(x)} \right)}dx.
$$

Isso nos leva à seguinte regra para o método das cascas cilíndricas.

### Regra: O Método das Cascas Cilíndricas

Seja $f(x)$ contínua e não negativa. Defina $R$ como a região limitada superiormente pelo gráfico de $f(x),$ inferiormente pelo $x\text{-eixo},$ à esquerda pela reta $x = a,$ e à direita pela reta $x = b.$ Então o volume do sólido de revolução formado ao girar $R$ em torno do eixo *y* é dado por

$$
V = {\int_{a}^{b}\left( {2\pi xf(x)} \right)}dx.
$$

(6.6)

Agora vamos considerar um exemplo.

### Exemplo 6.12

#### O Método das Cascas Cilíndricas 1

Defina $R$ como a região limitada superiormente pelo gráfico de $f(x) = {1\text{/}x}$ e inferiormente pelo $x\text{-eixo}$ no intervalo $\left\lbrack {1,3} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno do $y\text{-eixo}.$

#### Solução

Primeiro devemos esboçar a região $R$ e o sólido de revolução associado, como mostra a figura a seguir.

![(a) A região R sob o gráfico de f(x) = 1/x no intervalo [1,3]. (b) O sólido de revolução gerado ao girar R em torno do eixo y.](/diagrams/calculus/one-over-x-solid.svg)

*Figura 6.29 (a) A região $R$ sob o gráfico de $f(x) = 1\text{/}x$ no intervalo $\left\lbrack {1,3} \right\rbrack.$ (b) O sólido de revolução gerado ao girar $R$ em torno do $y\text{-eixo}.$*

Então o volume do sólido é dado por

$$
\begin{array}{cl}
V & {= {\int_{a}^{b}\left( {2\pi xf(x)} \right)}dx} \\
 & {= {\int_{1}^{3}{\left( {2\pi x\left( \frac{1}{x} \right)} \right)dx}}} \\
 & {= {\int_{1}^{3}2}\pi\ dx = \left. {2\pi x} \right|_{1}^{3} = 4\pi\ \text{unidades}^{3}\text{.}}
\end{array}
$$

### Verificação 6.12

Defina *R* como a região limitada superiormente pelo gráfico de $f(x) = x^{2}$ e inferiormente pelo *x*-eixo no intervalo $\left\lbrack {1,2} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno do $y\text{-eixo}.$

### Exemplo 6.13

#### O Método das Cascas Cilíndricas 2

Defina *R* como a região limitada superiormente pelo gráfico de $f(x) = 2x - x^{2}$ e inferiormente pelo $x\text{-eixo}$ no intervalo $\left\lbrack {0,2} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno do $y\text{-eixo}.$

#### Solução

Primeiro esboce a região $R$ e o sólido de revolução associado, como mostra a figura a seguir.

![(a) A região R sob o gráfico de f(x) = 2x - x^2 no intervalo [0,2]. (b) O volume de revolução obtido ao girar R em torno do eixo y.](/diagrams/calculus/two-x-minus-x-squared-solid.svg)

*Figura 6.30 (a) A região $R$ sob o gráfico de $f(x) = 2x - x^{2}$ no intervalo $\left\lbrack {0,2} \right\rbrack.$ (b) O volume de revolução obtido ao girar $R$ em torno do $y\text{-eixo}.$*

Então o volume do sólido é dado por

$$
\begin{array}{cl}
V & {= {\int_{a}^{b}\left( {2\pi xf(x)} \right)}dx} \\
 & {= {\int_{0}^{2}\left( {2\pi x\left( {2x - x^{2}} \right)} \right)}dx = 2\pi{\int_{0}^{2}\left( {2x^{2} - x^{3}} \right)}dx} \\
 & {= \left. {2\pi\left\lbrack {\frac{2x^{3}}{3} - \frac{x^{4}}{4}} \right\rbrack}\  \right|_{0}^{2} = \frac{8\pi}{3}\ \text{unidades}^{3}\text{.}}
\end{array}
$$

### Verificação 6.13

Defina $R$ como a região limitada superiormente pelo gráfico de $f(x) = 3x - x^{2}$ e inferiormente pelo $x\text{-eixo}$ no intervalo $\left\lbrack {0,2} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno do $y\text{-eixo}.$

Assim como com o método dos discos e o método dos anéis, podemos usar o método das cascas cilíndricas com sólidos de revolução, girados em torno do $x\text{-eixo},$ quando queremos integrar em relação a $y.$ A regra análoga para esse tipo de sólido é dada aqui.

### Regra: O Método das Cascas Cilíndricas para Sólidos de Revolução em torno do *x*-eixo

Seja $g(y)$ contínua e não negativa. Defina $Q$ como a região limitada à direita pelo gráfico de $g(y),$ à esquerda pelo $y\text{-eixo},$ inferiormente pela reta $y = c,$ e superiormente pela reta $y = d.$ Então, o volume do sólido de revolução formado ao girar $Q$ em torno do $x\text{-eixo}$ é dado por

$$
V = {\int_{c}^{d}\left( {2\pi yg(y)} \right)}dy.
$$

### Exemplo 6.14

#### O Método das Cascas Cilíndricas para um Sólido Girado em torno do *x*-eixo

Defina $Q$ como a região limitada à direita pelo gráfico de $g(y) = 2\sqrt{y}$ e à esquerda pelo $y\text{-eixo}$ para $y \in \left\lbrack {0,4} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $Q$ em torno do *x*-eixo.

#### Solução

Primeiro, precisamos esboçar a região $Q$ e o sólido de revolução associado, como mostra a figura a seguir.

![(a) A região Q à esquerda da função g(y) no intervalo [0,4]. (b) O sólido de revolução gerado ao girar Q em torno do eixo x.](/diagrams/calculus/paraboloid-hole-solid.svg)

*Figura 6.31 (a) A região $Q$ à esquerda da função $g(y)$ no intervalo $\left\lbrack {0,4} \right\rbrack.$ (b) O sólido de revolução gerado ao girar $Q$ em torno do $x\text{-eixo}.$*

Rotule a região sombreada $Q.$ Então o volume do sólido é dado por

$$
\begin{array}{cl}
V & {= {\int_{c}^{d}\left( {2\pi yg(y)} \right)}dy} \\
 & {= {\int_{0}^{4}\left( {2\pi y\left( {2\sqrt{y}} \right)} \right)}dy = 4\pi{\int_{0}^{4}y^{3\text{/}2}}dy} \\
 & {= {\left. {4\pi\left\lbrack \frac{2y^{5\text{/}2}}{5} \right.} \right\rbrack\left. \  \right|}_{0}^{4} = \frac{256\pi}{5}\ \text{unidades}^{3}\text{.}}
\end{array}
$$

### Verificação 6.14

Defina $Q$ como a região limitada à direita pelo gráfico de $g(y) = {3\text{/}y}$ e à esquerda pelo $y\text{-eixo}$ para $y \in \left\lbrack {1,3} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $Q$ em torno do $x\text{-eixo}.$

Para o próximo exemplo, examinamos um sólido de revolução para o qual o gráfico de uma função é girado em torno de uma reta diferente de um dos dois eixos coordenados. Para montar isso, precisamos revisitar o desenvolvimento do método das cascas cilíndricas. Lembre-se de que encontramos o volume de uma das cascas dado por

$$
\begin{array}{cl}
V_{\text{casca}} & {= f(x_{i}^{*})(\pi x_{i}^{2} - \pi x_{i - 1}^{2})} \\
 & {= \pi f(x_{i}^{*})\left( {x_{i}^{2} - x_{i - 1}^{2}} \right)} \\
 & {= \pi f(x_{i}^{*})\left( {x_{i} + x_{i - 1}} \right)\left( {x_{i} - x_{i - 1}} \right)} \\
 & {= 2\pi f(x_{i}^{*})\left( \frac{x_{i} + x_{i - 1}}{2} \right)\left( {x_{i} - x_{i - 1}} \right).}
\end{array}
$$

Isso foi baseado em uma casca com raio externo $x_{i}$ e raio interno $x_{i - 1}.$ Se, no entanto, girarmos a região em torno de uma reta diferente do $y\text{-eixo},$ temos um raio externo e um raio interno diferentes. Suponha, por exemplo, que giremos a região em torno da reta $x = \text{-}k,$ onde $k$ é alguma constante positiva. Então, o raio externo da casca é $x_{i} + k$ e o raio interno da casca é $x_{i - 1} + k.$ Substituindo esses termos na expressão para o volume, vemos que quando uma região plana é girada em torno da reta $x = \text{-}k,$ o volume de uma casca é dado por

$$
\begin{array}{cl}
V_{\text{casca}} & {= 2\pi f(x_{i}^{*})\left( \frac{\left( {x_{i} + k} \right) + \left( {x_{i - 1} + k} \right)}{2} \right)\left( {\left( {x_{i} + k} \right) - \left( {x_{i - 1} + k} \right)} \right)} \\
 & {= 2\pi f(x_{i}^{*})\left( {\left( \frac{x_{i} + x_{i - 1}}{2} \right) + k} \right)\text{Δ}x.}
\end{array}
$$

Como antes, notamos que $\frac{x_{i} + x_{i - 1}}{2}$ é o ponto médio do intervalo $\left\lbrack {x_{i - 1},x_{i}} \right\rbrack$ e pode ser aproximado por $x_{i}^{*}.$ Então, o volume aproximado da casca é

$$
V_{\text{casca}} \approx 2\pi\left( {x_{i}^{*} + k} \right)f(x_{i}^{*})\text{Δ}x.
$$

O restante do desenvolvimento prossegue como antes, e vemos que

$$
V = {\int_{a}^{b}\left( {2\pi\left( {x + k} \right)f(x)} \right)}dx.
$$

Poderíamos também girar a região em torno de outras retas horizontais ou verticais, como uma reta vertical no semiplano direito. Em cada caso, a fórmula do volume deve ser ajustada de acordo. Especificamente, o $x\text{-termo}$ na integral deve ser substituído por uma expressão que represente o raio de uma casca. Para ver como isso funciona, considere o exemplo a seguir.

### Exemplo 6.15

#### Uma Região de Revolução Girada em torno de uma Reta

Defina $R$ como a região limitada superiormente pelo gráfico de $f(x) = x$ e inferiormente pelo $x\text{-eixo}$ no intervalo $\left\lbrack {1,2} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno da reta $x = -1.$

#### Solução

Primeiro, esboce a região $R$ e o sólido de revolução associado, como mostra a figura a seguir.

![(a) A região R entre o gráfico de f(x) e o eixo x no intervalo [1,2]. (b) O sólido de revolução gerado ao girar R em torno da reta x = -1.](/diagrams/calculus/bowl-offset-axis-solid.svg)

*Figura 6.32 (a) A região $R$ entre o gráfico de $f(x)$ e o $x\text{-eixo}$ no intervalo $\left\lbrack {1,2} \right\rbrack.$ (b) O sólido de revolução gerado ao girar $R$ em torno da reta $x = -1.$*

Observe que o raio de uma casca é dado por $x + 1.$ Então o volume do sólido é dado por

$$
\begin{array}{cl}
V & {= {\int_{1}^{2}\left( {2\pi\left( {x + 1} \right)f(x)} \right)}dx} \\
 & {= {\int_{1}^{2}\left( {2\pi\left( {x + 1} \right)x} \right)}dx = 2\pi{\int_{1}^{2}\left( {x^{2} + x} \right)}dx} \\
 & {= \left. {2\pi\left\lbrack {\frac{x^{3}}{3} + \frac{x^{2}}{2}} \right\rbrack}\  \right|_{1}^{2} = \frac{23\pi}{3}\ \text{unidades}^{3}\text{.}}
\end{array}
$$

### Verificação 6.15

Defina $R$ como a região limitada superiormente pelo gráfico de $f(x) = x^{2}$ e inferiormente pelo $x\text{-eixo}$ no intervalo $\left\lbrack {0,1} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno da reta $x = -2.$

Para nosso último exemplo nesta seção, vamos examinar o volume de um sólido de revolução para o qual a região de revolução é limitada pelos gráficos de duas funções.

### Exemplo 6.16

#### Uma Região de Revolução Limitada pelos Gráficos de Duas Funções

Defina $R$ como a região limitada superiormente pelo gráfico da função $f(x) = \sqrt{x}$ e inferiormente pelo gráfico da função $g(x) = {1\text{/}x}$ no intervalo $\left\lbrack {1,4} \right\rbrack.$ Encontre o volume do sólido de revolução gerado ao girar $R$ em torno do $y\text{-eixo}.$

#### Solução

Primeiro, esboce a região $R$ e o sólido de revolução associado, como mostra a figura a seguir.

![(a) A região R entre o gráfico de f(x) e o gráfico de g(x) no intervalo [1,4]. (b) O sólido de revolução gerado ao girar R em torno do eixo y.](/diagrams/calculus/two-curve-waisted-solid.svg)

*Figura 6.33 (a) A região $R$ entre o gráfico de $f(x)$ e o gráfico de $g(x)$ no intervalo $\left\lbrack {1,4} \right\rbrack.$ (b) O sólido de revolução gerado ao girar $R$ em torno do $y\text{-eixo}.$*

Observe que o eixo de revolução é o $y\text{-eixo},$ então o raio de uma casca é dado simplesmente por $x.$ Não precisamos fazer nenhum ajuste no *x*-termo do nosso integrando. A altura de uma casca, no entanto, é dada por $f(x) - g(x),$ então neste caso precisamos ajustar o termo $f(x)$ do integrando. Então o volume do sólido é dado por

$$
\begin{array}{cl}
V & {= {\int_{1}^{4}\left( {2\pi x\left( {f(x) - g(x)} \right)} \right)}dx} \\
 & {= {\int_{1}^{4}{\left( {2\pi x\left( {\sqrt{x} - \frac{1}{x}} \right)} \right)dx}} = 2\pi{\int_{1}^{4}\left( {x^{3\text{/}2} - 1} \right)}dx} \\
 & {= \left. {2\pi\left\lbrack {\frac{2x^{5\text{/}2}}{5} - x} \right\rbrack}\  \right|_{1}^{4} = \frac{94\pi}{5}\ \text{unidades}^{3}.}
\end{array}
$$

### Verificação 6.16

Defina $R$ como a região limitada superiormente pelo gráfico de $f(x) = x$ e inferiormente pelo gráfico de $g(x) = x^{2}$ no intervalo $\left\lbrack {0,1} \right\rbrack.$ Encontre o volume do sólido de revolução formado ao girar $R$ em torno do $y\text{-eixo}.$

### Qual Método Devemos Usar?

Estudamos vários métodos para encontrar o volume de um sólido de revolução, mas como sabemos qual método usar? Muitas vezes se resume a uma escolha de qual integral é mais fácil de calcular. A Figura 6.34 descreve as diferentes abordagens para sólidos de revolução em torno do $x\text{-eixo}.$ Cabe a você desenvolver a tabela análoga para sólidos de revolução em torno do $y\text{-eixo}.$

![Esta figura é uma tabela comparando os diferentes métodos para encontrar volumes de sólidos de revolução. As colunas da tabela são rotuladas "comparação", "método dos discos", "método dos anéis" e "método das cascas". As linhas são rotuladas "fórmula do volume", "sólido", "intervalo a particionar", "retângulos", "região típica" e "retângulo". Na coluna do método dos discos, a fórmula é dada como a integral definida de a até b de pi vezes [f(x)]^2. O sólido não tem cavidade no centro, a partição é [a,b], os retângulos são verticais, e a região típica é uma região sombreada acima do eixo x e abaixo da curva de f(x). Na coluna do método dos anéis, a fórmula é dada como a integral definida de a até b de pi vezes [f(x)]^2-[g(x)]^2. O sólido tem uma cavidade no centro, a partição é [a,b], os retângulos são verticais, e a região típica é uma região sombreada acima da curva de g(x) e abaixo da curva de f(x). Na coluna do método das cascas, a fórmula é dada como a integral definida de c até d de 2pi vezes yg(y). O sólido tem ou não tem cavidade no centro, a partição é [c,d], os retângulos são horizontais, e a região típica é uma região sombreada acima do eixo x e abaixo da curva de g(y).](/diagrams/calculus/6.34.png)

*Figura 6.34*

Vamos dar uma olhada em alguns problemas adicionais e decidir qual a melhor abordagem para resolvê-los.

### Exemplo 6.17

#### Selecionando o Melhor Método

Para cada um dos problemas a seguir, selecione o melhor método para encontrar o volume de um sólido de revolução gerado ao girar a região dada em torno do $x\text{-eixo},$ e monte a integral para encontrar o volume (não calcule a integral).

1.  A região limitada pelos gráficos de $y = x,$ $y = 2 - x,$ e o $x\text{-eixo}.$
2.  A região limitada pelos gráficos de $y = 4x - x^{2}$ e o $x\text{-eixo}.$

#### Solução

1.  Primeiro, esboce a região e o sólido de revolução como mostrado.  

    ![(a) A região R limitada por duas retas e o eixo x. (b) O sólido de revolução gerado ao girar R em torno do eixo x.](/diagrams/calculus/bicone-x-axis-solid.svg)

    *Figura 6.35 (a) A região $R$ limitada por duas retas e o $x\text{-eixo}.$ (b) O sólido de revolução gerado ao girar $R$ em torno do $x\text{-eixo}.$*

      
    Olhando para a região, se quisermos integrar em relação a $x,$ teríamos que dividir a integral em duas partes, porque temos funções diferentes limitando a região em $\left\lbrack {0,1} \right\rbrack$ e $\left\lbrack {1,2} \right\rbrack.$ Neste caso, usando o método dos discos, teríamos  
    ``` math
    V = {\int_{0}^{1}\left( {\pi x^{2}} \right)}dx + {\int_{1}^{2}\left( {\pi{(2 - x)}^{2}} \right)}dx.
    ```
      
    Se usássemos o método das cascas, usaríamos funções de $y$ para representar as curvas, produzindo  
    ``` math
    \begin{array}{cl}
    V & {= {\int_{0}^{1}\left( {2\pi y\left\lbrack {\left( {2 - y} \right) - y} \right\rbrack} \right)}dy} \\
     & {= {\int_{0}^{1}\left( {2\pi y\left\lbrack {2 - 2y} \right\rbrack} \right)}dy.}
    \end{array}
    ```
      
    Nenhuma dessas integrais é particularmente penosa, mas como o método das cascas requer apenas uma integral, e o integrando requer menos simplificação, provavelmente devemos escolher o método das cascas neste caso.

2.  Primeiro, esboce a região e o sólido de revolução como mostrado.  

    ![(a) A região R entre a curva e o eixo x. (b) O sólido de revolução gerado ao girar R em torno do eixo x.](/diagrams/calculus/lens-x-axis-solid.svg)

    *Figura 6.36 (a) A região $R$ entre a curva e o $x\text{-eixo}.$ (b) O sólido de revolução gerado ao girar $R$ em torno do $x\text{-eixo}.$*

      
    Olhando para a região, seria problemático definir um retângulo horizontal; a região é limitada à esquerda e à direita pela mesma função. Portanto, podemos descartar o método das cascas. O sólido não tem cavidade no meio, então podemos usar o método dos discos. Então  
    ``` math
    V = {\int_{0}^{4}\pi}\left( {4x - x^{2}} \right)^{2}dx.
    ```

### Verificação 6.17

Selecione o melhor método para encontrar o volume de um sólido de revolução gerado ao girar a região dada em torno do $x\text{-eixo},$ e monte a integral para encontrar o volume (não calcule a integral): a região limitada pelos gráficos de $y = 2 - x^{2}$ e $y = x^{2}.$
