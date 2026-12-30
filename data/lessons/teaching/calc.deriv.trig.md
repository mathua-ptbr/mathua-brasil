> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 3.5 Derivadas das Funções Trigonométricas

### Objetivos de Aprendizagem

- 3.5.1 Encontrar as derivadas das funções seno e cosseno.
- 3.5.2 Encontrar as derivadas das funções trigonométricas usuais.
- 3.5.3 Calcular as derivadas de ordem superior do seno e do cosseno.

Um dos tipos mais importantes de movimento na física é o movimento harmônico simples, que está associado a sistemas como um objeto com massa oscilando em uma mola. O movimento harmônico simples pode ser descrito usando funções seno ou cosseno. Nesta seção, ampliamos nosso conhecimento de fórmulas de derivadas para incluir as derivadas dessas e de outras funções trigonométricas. Começamos com as derivadas das funções seno e cosseno e, em seguida, usamos essas fórmulas para obter as derivadas das quatro funções trigonométricas restantes. Saber calcular as derivadas das funções seno e cosseno nos permitirá encontrar a velocidade e a aceleração do movimento harmônico simples.

### Derivadas das Funções Seno e Cosseno

Começamos nossa exploração da derivada da função seno usando a fórmula para fazer uma estimativa razoável de sua derivada. Lembre-se de que, para uma função $f(x),$

$$
f'(x) = \underset{h\rightarrow 0}{\text{lim}}\frac{f\left( {x + h} \right) - f(x)}{h}.
$$

Consequentemente, para valores de $h$ muito próximos de 0, $f'(x) \approx \frac{f\left( {x + h} \right) - f(x)}{h}.$ Vemos que, usando $h = 0,01,$

$$
\frac{d}{dx}(\text{sin} x) \approx \frac{\text{sin}\left( {x + 0,01} \right) - \text{sin} x}{0,01}
$$

Definindo $D(x) = \frac{\text{sin}\left( {x + 0,01} \right) - \text{sin} x}{0,01}$ e usando um recurso gráfico, podemos obter o gráfico de uma aproximação para a derivada de $\text{sin} x$ (Figura 3.25).

![O gráfico da função D(x) se parece muito com uma curva cosseno.](/diagrams/calculus/difference-quotient.svg)

*Figura 3.25 O gráfico da função $D(x)$ se parece muito com uma curva cosseno.*

Ao inspecionar, o gráfico de $D(x)$ parece estar muito próximo do gráfico da função cosseno. De fato, mostraremos que

$$
\frac{d}{dx}\left( {\text{sin} x} \right) = \text{cos} x.
$$

Se seguíssemos os mesmos passos para aproximar a derivada da função cosseno, encontraríamos que

$$
\frac{d}{dx}(\text{cos} x) = \text{−}\text{sin}{x.}
$$

### Teorema 3.8

#### As Derivadas de sen *x* e cos *x*

A derivada da função seno é o cosseno e a derivada da função cosseno é o simétrico do seno.

$$
\frac{d}{dx}\left( {\text{sin} x} \right) = \text{cos} x
$$

(3.11)
$$
\frac{d}{dx}\left( {\text{cos} x} \right) = \text{−}\text{sin} x
$$

(3.12)

#### Demonstração

Como as demonstrações para $\frac{d}{dx}\left( {\text{sin} x} \right) = \text{cos} x$ e $\frac{d}{dx}\left( {\text{cos} x} \right) = \text{-}\text{sin} x$ usam técnicas semelhantes, apresentamos apenas a demonstração para $\frac{d}{dx}\left( {\text{sin} x} \right) = \text{cos} x.$ Antes de começar, lembre-se de dois limites trigonométricos importantes que aprendemos em Introdução aos Limites:

$$
\underset{h\rightarrow 0}{\text{lim}}\frac{\text{sin} h}{h} = 1\ \text{e}\ \underset{h\rightarrow 0}{\text{lim}}\frac{\text{cos} h - 1}{h} = 0.
$$

Os gráficos de $y = \frac{\left( {\text{sin} h} \right)}{h}$ e $y = \frac{\left( {\text{cos} h - 1} \right)}{h}$ são mostrados na Figura 3.26.

![Esses gráficos mostram dois limites importantes necessários para estabelecer as fórmulas das derivadas das funções seno e cosseno.](/diagrams/calculus/two-limits.svg)

*Figura 3.26 Esses gráficos mostram dois limites importantes necessários para estabelecer as fórmulas das derivadas das funções seno e cosseno.*

Também recordamos a seguinte identidade trigonométrica para o seno da soma de dois ângulos:

$$
\text{sin}\left( {x + h} \right) = \text{sin} x\text{cos} h + \text{cos} x\text{sin} h.
$$

Agora que reunimos todas as equações e identidades necessárias, prosseguimos com a demonstração.

$$
\begin{array}{clccl}
{\frac{d}{dx}\text{sin} x} & {= \underset{h\rightarrow 0}{\text{lim}}\frac{\text{sin}\left( {x + h} \right) - \text{sin} x}{h}} & & & {\text{Aplicar a definição}\ \text{de derivada.}} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{\text{sin} x\text{cos} h + \text{cos} x\text{sin} h - \text{sin} x}{h}} & & & \text{Usar a identidade trigonométrica para o seno da soma de dois ângulos.} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\left( {\frac{\text{sin} x\text{cos} h - \text{sin} x}{h} + \frac{\text{cos} x\text{sin} h}{h}} \right)} & & & \text{Reagrupar.} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\left( {\text{sin} x\left( \frac{\text{cos} h - 1}{h} \right) + \text{cos} x\left( \frac{\text{sin} h}{h} \right)} \right)} & & & {\text{Colocar}\ \text{sin} x\ \text{e}\ \text{cos} x\ \text{em evidência.}} \\
 & {= \text{sin} x{\cdot 0} + \text{cos} x{\cdot 1}} & & & \text{Aplicar as fórmulas dos limites trigonométricos.} \\
 & {= \text{cos} x} & & & \text{Simplificar.}
\end{array}
$$

□

A Figura 3.27 mostra a relação entre o gráfico de $f(x) = \text{sin} x$ e sua derivada $f'(x) = \text{cos} x.$ Observe que, nos pontos em que $f(x) = \text{sin} x$ tem reta tangente horizontal, sua derivada $f'(x) = \text{cos} x$ assume o valor zero. Vemos também que, onde $f(x) = \text{sin} x$ é crescente, $f'(x) = \text{cos} x > 0$ e, onde $f(x) = \text{sin} x$ é decrescente, $f'(x) = \text{cos} x < 0.$

![Onde f(x) tem um máximo ou um mínimo, f'(x) = 0, ou seja, f'(x) = 0 onde f(x) tem reta tangente horizontal. Esses pontos estão marcados com pontos nos gráficos.](/diagrams/calculus/sine-and-cosine.svg)

*Figura 3.27 Onde $f(x)$ tem um máximo ou um mínimo, $f'(x) = 0$, ou seja, $f'(x) = 0$ onde $f(x)$ tem reta tangente horizontal. Esses pontos estão marcados com pontos nos gráficos.*

### Exemplo 3.39

#### Derivando uma Função que Contém sen *x*

Encontre a derivada de $f(x) = 5x^{3}\text{sin} x.$

#### Solução

Usando a regra do produto, temos

$$
\begin{array}{cl}
{f'(x)} & {= \frac{d}{dx}\left( {5x^{3}} \right) \cdot \text{sin} x + \frac{d}{dx}\left( {\text{sin} x} \right) \cdot 5x^{3}} \\
 & {= 15x^{2} \cdot \text{sin} x + \text{cos} x \cdot 5x^{3}.}
\end{array}
$$

Após simplificar, obtemos

$$
f'(x) = 15x^{2}\text{sin} x + 5x^{3}\text{cos} x.
$$

### Ponto de Verificação 3.25

Encontre a derivada de $f(x) = \text{sin} x\text{cos} x.$

### Exemplo 3.40

#### Encontrando a Derivada de uma Função que Contém cos *x*

Encontre a derivada de $g(x) = \frac{\text{cos} x}{4x^{2}}.$

#### Solução

Aplicando a regra do quociente, temos

$$
g'(x) = \frac{(\text{−}\text{sin} x)4x^{2} - 8x(\text{cos} x)}{\left( {4x^{2}} \right)^{2}}.
$$

Simplificando, obtemos

$$
\begin{array}{cl}
{g'(x)} & {= \frac{-4x^{2}\text{sin} x - 8x\text{cos} x}{16x^{4}}} \\
 & {= \frac{\text{−}x\text{sin} x - 2\text{cos} x}{4x^{3}}.}
\end{array}
$$

### Ponto de Verificação 3.26

Encontre a derivada de $f(x) = \frac{x}{\text{cos} x}.$

### Exemplo 3.41

#### Uma Aplicação à Velocidade

Uma partícula se move ao longo de um eixo coordenado de modo que sua posição no instante $t$ é dada por $s(t) = 2\text{sin} t - t$ para $0 \leq t \leq 2\pi.$ Em que instantes a partícula está em repouso?

#### Solução

Para determinar quando a partícula está em repouso, faça $s'(t) = v(t) = 0.$ Comece encontrando $s'(t).$ Obtemos

$$
s'(t) = 2\text{cos} t - 1,
$$

então devemos resolver

$$
2\text{cos} t - 1 = 0\ \text{para}\ 0 \leq t \leq 2\pi.
$$

As soluções dessa equação são $t = \frac{\pi}{3}$ e $t = \frac{5\pi}{3}.$ Assim, a partícula está em repouso nos instantes $t = \frac{\pi}{3}$ e $t = \frac{5\pi}{3}.$

### Ponto de Verificação 3.27

Uma partícula se move ao longo de um eixo coordenado. Sua posição no instante $t$ é dada por $s(t) = \sqrt{3}t + 2\text{cos} t$ para $0 \leq t \leq 2\pi.$ Em que instantes a partícula está em repouso?

### Derivadas das Outras Funções Trigonométricas

Como as quatro funções trigonométricas restantes podem ser expressas como quocientes envolvendo seno, cosseno, ou ambos, podemos usar a regra do quociente para encontrar as fórmulas de suas derivadas.

### Exemplo 3.42

#### A Derivada da Função Tangente

Encontre a derivada de $f(x) = \text{tan} x.$

#### Solução

Comece expressando $\text{tan} x$ como o quociente de $\text{sin} x$ e $\text{cos} x:$

$$
f(x) = \text{tan} x = \frac{\text{sin} x}{\text{cos} x}.
$$

Agora aplique a regra do quociente para obter

$$
f'(x) = \frac{\text{cos} x\text{cos} x - (\text{−}\text{sin} x)\text{sin} x}{\left( {\text{cos} x} \right)^{2}}.
$$

Simplificando, obtemos

$$
f'(x) = \frac{\text{cos}^{2}x + {\ \text{sin}}^{2}x}{\text{cos}^{2}x}.
$$

Reconhecendo que $\text{cos}^{2}x + \text{sin}^{2}x = 1,$ pelo teorema de Pitágoras, agora temos

$$
f'(x) = \frac{1}{\text{cos}^{2}x}.
$$

Por fim, use a identidade $\text{sec} x = \frac{1}{\text{cos} x}$ para obter

$$
f'(x) = \text{sec}^{2}x.
$$

### Ponto de Verificação 3.28

Encontre a derivada de $f(x) = \text{cot} x.$

As derivadas das funções trigonométricas restantes podem ser obtidas usando técnicas semelhantes. Apresentamos essas fórmulas no teorema a seguir.

### Teorema 3.9

#### Derivadas de $\text{tan} x,\text{cot} x,\text{sec} x,$ e $\text{csc} x$

As derivadas das funções trigonométricas restantes são as seguintes:

$$
\frac{d}{dx}\left( {\text{tan} x} \right) = \text{sec}^{2}x
$$

(3.13)
$$
\frac{d}{dx}(\text{cot} x) = \text{−}\text{csc}^{2}x
$$

(3.14)
$$
\frac{d}{dx}(\text{sec} x) = \text{sec} x\text{tan} x
$$

(3.15)
$$
\frac{d}{dx}(\text{csc} x) = \text{−}\text{csc} x\text{cot}{x.}
$$

(3.16)

### Exemplo 3.43

#### Encontrando a Equação de uma Reta Tangente

Encontre a equação da reta tangente ao gráfico de $f(x) = \text{cot} x$ em $x = \frac{\text{π}}{4}.$

#### Solução

Para encontrar a equação da reta tangente, precisamos de um ponto e da inclinação nesse ponto. Para encontrar o ponto, calcule

$$
f\left( \frac{\pi}{4} \right) = \text{cot}\ \frac{\pi}{4} = 1.
$$

Assim, a reta tangente passa pelo ponto $\left( {\frac{\pi}{4},1} \right).$ Em seguida, encontre a inclinação calculando a derivada de $f(x) = \text{cot} x$ e avaliando-a em $\frac{\pi}{4}\text{:}$

$$
f'(x) = \text{−}\text{csc}^{2}x\ \text{e}\ f'\left( \frac{\pi}{4} \right) = \text{−}\text{csc}^{2}\left( \frac{\pi}{4} \right) = -2.
$$

Usando a equação ponto-inclinação da reta, obtemos

$$
y - 1 = -2\left( {x - \frac{\pi}{4}} \right)
$$

ou, equivalentemente,

$$
y = -2x + 1 + \frac{\pi}{2}.
$$

### Exemplo 3.44

#### Encontrando a Derivada de Funções Trigonométricas

Encontre a derivada de $f(x) = \text{csc} x + x\text{tan} x.$

#### Solução

Para encontrar essa derivada, devemos usar tanto a regra da soma quanto a regra do produto. Usando a regra da soma, encontramos

$$
f'(x) = \frac{d}{dx}\left( {\text{csc} x} \right) + \frac{d}{dx}(x\text{tan} x).
$$

No primeiro termo, $\frac{d}{dx}\left( {\text{csc} x} \right) = \text{-}\text{csc} x\text{cot} x,$ e, aplicando a regra do produto ao segundo termo, obtemos

$$
\frac{d}{dx}(x\text{tan} x) = (1)(\text{tan} x) + (\text{sec}^{2}x)(x).
$$

Portanto, temos

$$
f'(x) = \text{−}\text{csc} x\text{cot} x + \text{tan} x + x\text{sec}^{2}x.
$$

### Ponto de Verificação 3.29

Encontre a derivada de $f(x) = 2\text{tan} x - 3\text{cot} x.$

### Ponto de Verificação 3.30

Encontre a inclinação da reta tangente ao gráfico de $f(x) = \text{tan} x$ em $x = \frac{\pi}{6}.$

### Derivadas de Ordem Superior

As derivadas de ordem superior de $\text{sin} x$ e $\text{cos} x$ seguem um padrão que se repete. Seguindo o padrão, podemos encontrar qualquer derivada de ordem superior de $\text{sin} x$ e $\text{cos} x.$

### Exemplo 3.45

#### Encontrando Derivadas de Ordem Superior de $y = \text{sin} x$

Encontre as quatro primeiras derivadas de $y = \text{sin} x.$

#### Solução

Cada passo da cadeia é direto:

$$
\begin{array}{rll}
y & = & {\text{sin} x} \\
\frac{dy}{dx} & = & {\text{cos} x} \\
\frac{d^{2}y}{dx^{2}} & = & {\text{−}\text{sin} x} \\
\frac{d^{3}y}{dx^{3}} & = & {\text{−}\text{cos} x} \\
\frac{d^{4}y}{dx^{4}} & = & {\text{sin} x.}
\end{array}
$$

#### Análise

Depois de reconhecer o padrão das derivadas, podemos encontrar qualquer derivada de ordem superior determinando o passo do padrão ao qual ela corresponde. Por exemplo, toda quarta derivada de sen *x* é igual a sen *x*, então

$$
\begin{array}{l}
{\frac{d^{4}}{dx^{4}}\left( {\text{sin} x} \right) = \frac{d^{8}}{dx^{8}}\left( {\text{sin} x} \right) = \frac{d^{12}}{dx^{12}}\left( {\text{sin} x} \right) = \text{…} = \frac{d^{4n}}{dx^{4n}}\left( {\text{sin} x} \right) = \text{sin} x} \\
{\frac{d^{5}}{dx^{5}}\left( {\text{sin} x} \right) = \frac{d^{9}}{dx^{9}}\left( {\text{sin} x} \right) = \frac{d^{13}}{dx^{13}}\left( {\text{sin} x} \right) = \text{…} = \frac{d^{4n + 1}}{dx^{4n + 1}}\left( {\text{sin} x} \right) = \text{cos} x.}
\end{array}
$$

### Ponto de Verificação 3.31

Para $y = \text{cos} x,$ encontre $\frac{d^{4}y}{dx^{4}}.$

### Exemplo 3.46

#### Usando o Padrão para Derivadas de Ordem Superior de $y = \text{sin} x$

Encontre $\frac{d^{74}}{dx^{74}}\left( {\text{sin} x} \right).$

#### Solução

Podemos ver imediatamente que, para a 74ª derivada de $\text{sin} x,74 = 4(18) + 2,$ então

$$
\frac{d^{74}}{dx^{74}}\left( {\text{sin} x} \right) = \frac{d^{72 + 2}}{dx^{72 + 2}}\left( {\text{sin} x} \right) = \frac{d^{2}}{dx^{2}}\left( {\text{sin} x} \right) = \text{−}\text{sin} x.
$$

### Ponto de Verificação 3.32

Para $y = \text{sin} x,$ encontre $\frac{d^{59}}{dx^{59}}\left( {\text{sin} x} \right).$

### Exemplo 3.47

#### Uma Aplicação à Aceleração

Uma partícula se move ao longo de um eixo coordenado de modo que sua posição no instante $t$ é dada por $s(t) = 2 - \text{sin} t.$ Encontre $v\left( {\pi\text{/}4} \right)$ e $a\left( {\pi\text{/}4} \right).$ Compare esses valores e decida se a partícula está acelerando ou desacelerando.

#### Solução

Primeiro encontre $v(t) = s'(t)\text{:}$

$$
v(t) = s'(t) = \text{−}\text{cos} t.
$$

Assim,

$$
v\left( \frac{\pi}{4} \right) = - \frac{1}{\sqrt{2}}.
$$

Em seguida, encontre $a(t) = v'(t).$ Assim, $a(t) = v'(t) = \text{sin} t$ e temos

$$
a\left( \frac{\pi}{4} \right) = \frac{1}{\sqrt{2}}.
$$

Como $v\left( \frac{\pi}{4} \right) = - \frac{1}{\sqrt{2}} < 0$ e $a\left( \frac{\pi}{4} \right) = \frac{1}{\sqrt{2}} > 0,$ vemos que a velocidade e a aceleração atuam em direções opostas; ou seja, o objeto está sendo acelerado na direção oposta à direção em que está se deslocando. Consequentemente, a partícula está desacelerando.

### Ponto de Verificação 3.33

Um bloco preso a uma mola se move verticalmente. Sua posição no instante $t$ é dada por $s(t) = 2\text{sin} t.$ Encontre $v\left( \frac{5\pi}{6} \right)$ e $a\left( \frac{5\pi}{6} \right).$ Compare esses valores e decida se o bloco está acelerando ou desacelerando.
