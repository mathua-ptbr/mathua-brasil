> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 3.8 Derivação implícita

### Objetivos de aprendizagem

- 3.8.1 Encontrar a derivada de uma função complicada usando derivação implícita.
- 3.8.2 Usar a derivação implícita para determinar a equação de uma reta tangente.

Já estudamos como encontrar equações de retas tangentes a funções e a taxa de variação de uma função em um ponto específico. Em todos esses casos, tínhamos a equação explícita da função e derivamos essas funções explicitamente. Suponha, em vez disso, que queiramos determinar a equação de uma reta tangente a uma curva arbitrária ou a taxa de variação de uma curva arbitrária em um ponto. Nesta seção, resolvemos esses problemas encontrando as derivadas de funções que definem $y$ implicitamente em termos de $x.$

### Derivação implícita

Na maioria das discussões de matemática, se a variável dependente $y$ é uma função da variável independente $x,$ expressamos *y* em termos de $x.$ Se for esse o caso, dizemos que $y$ é uma função explícita de $x.$ Por exemplo, quando escrevemos a equação $y = x^{2} + 1,$ estamos definindo *y* explicitamente em termos de $x.$ Por outro lado, se a relação entre a função $y$ e a variável $x$ é expressa por uma equação em que $y$ não está expresso inteiramente em termos de $x,$ dizemos que a equação define *y* implicitamente em termos de $x.$ Por exemplo, a equação $y - x^{2} = 1$ define a função $y = x^{2} + 1$ implicitamente.

A derivação implícita nos permite encontrar coeficientes angulares de retas tangentes a curvas que claramente não são funções (elas não passam no teste da reta vertical). Estamos usando a ideia de que porções de $y$ são funções que satisfazem a equação dada, mas que $y$ não é, na verdade, uma função de $x.$

Em geral, uma equação define uma função implicitamente se a função satisfaz essa equação. Uma equação pode definir muitas funções diferentes implicitamente. Por exemplo, as funções

${y = \sqrt{25 - x^{2}}}{,~y = - \sqrt{25 - x^{2}},}$ e \$y = \left\{ \begin{matrix}
{\sqrt{25 - x^{2}}\ \text{se} - 5 < x < 0} \\
{\text{−}\sqrt{25 - x^{2}}\ \text{se}\ 0 < x < 25}
\end{matrix} \right.,$ que estão ilustradas na Figura 3.30, são apenas três das muitas funções definidas implicitamente pela equação $x^{2} + y^{2} = 25.\$

![A equação x^2 + y^2 = 25 define muitas funções implicitamente.](/diagrams/calculus/3.30.png)

*Figura 3.30 A equação $x^{2} + y^{2} = 25$ define muitas funções implicitamente.*

Se quisermos encontrar o coeficiente angular da reta tangente ao gráfico de $x^{2} + y^{2} = 25$ no ponto $\left( {3,4} \right),$ poderíamos calcular a derivada da função $y = \sqrt{25 - x^{2}}$ em $x = 3.$ Por outro lado, se quisermos o coeficiente angular da reta tangente no ponto $\left( {3,-4} \right),$ poderíamos usar a derivada de $y = \text{-}\sqrt{25 - x^{2}}.$ No entanto, nem sempre é fácil isolar uma função definida implicitamente por uma equação. Felizmente, a técnica de derivação implícita nos permite encontrar a derivada de uma função definida implicitamente sem nunca isolar a função explicitamente. O processo de encontrar $\frac{dy}{dx}$ usando derivação implícita é descrito na seguinte estratégia de resolução de problemas.

### Estratégia de resolução de problemas

#### Derivação implícita

Para realizar a derivação implícita em uma equação que define uma função $y$ implicitamente em termos de uma variável $x,$ use os seguintes passos:

1.  Derive ambos os lados da equação. Lembre-se de que *y* é uma função de *x*. Consequentemente, enquanto $\frac{d}{dx}\left( {\text{sen} x} \right) = \text{cos} x,\frac{d}{dx}(\text{sen} y) = \text{cos} y\frac{dy}{dx}$ porque devemos usar a regra da cadeia para derivar $\text{sen} y$ em relação a $x.$
2.  Reescreva a equação de modo que todos os termos que contêm $\frac{dy}{dx}$ fiquem à esquerda e todos os termos que não contêm $\frac{dy}{dx}$ fiquem à direita.
3.  Coloque $\frac{dy}{dx}$ em evidência à esquerda.
4.  Resolva para $\frac{dy}{dx}$ dividindo ambos os lados da equação por uma expressão algébrica apropriada.

### Exemplo 3.68

#### Usando a derivação implícita

Supondo que $y$ é definida implicitamente pela equação $x^{2} + y^{2} = 25,$ encontre $\frac{dy}{dx}.$

#### Solução

Siga os passos da estratégia de resolução de problemas.

$$
\begin{array}{rllccl}
{\frac{d}{dx}\left( {x^{2} + y^{2}} \right)} & = & {\frac{d}{dx}(25)} & & & \text{Passo 1. Derive ambos os lados da equação.} \\
{\frac{d}{dx}\left( x^{2} \right) + \frac{d}{dx}\left( y^{2} \right)} & = & 0 & & & \begin{array}{l}
\text{Passo 1.1. Use a regra da soma à esquerda.} \\
{\text{À direita,}\ \frac{d}{dx}(25) = 0.}
\end{array} \\
{2x + 2y\frac{dy}{dx}} & = & 0 & & & \begin{array}{l}
{\text{Passo 1.2. Calcule as derivadas, então}\ \frac{d}{dx}\left( x^{2} \right) = 2x} \\
{\text{e}\ \frac{d}{dx}\left( y^{2} \right) = 2y\frac{dy}{dx}.}
\end{array} \\
{2y\frac{dy}{dx}} & = & {-2x} & & & \begin{array}{l}
{\text{Passo 2. Mantenha os termos com}\ \frac{dy}{dx}\ \text{à esquerda.}} \\
\text{Mova os demais termos para a direita.}
\end{array} \\
\frac{dy}{dx} & = & {- \frac{x}{y}} & & & \begin{array}{l}
\text{Passo 4. Divida ambos os lados da equação por} \\
{2y.\ \text{(O passo 3 não se aplica neste caso.)}}
\end{array}
\end{array}
$$

#### Análise

Observe que a expressão resultante para $\frac{dy}{dx}$ está em termos tanto da variável independente $x$ quanto da variável dependente $y.$ Embora em alguns casos seja possível expressar $\frac{dy}{dx}$ apenas em termos de $x,$ em geral isso não é possível.

### Exemplo 3.69

#### Usando a derivação implícita e a regra do produto

Supondo que $y$ é definida implicitamente pela equação $x^{3}\text{sen} y + y = 4x + 3,$ encontre $\frac{dy}{dx}.$

#### Solução

$$
\begin{array}{rllccl}
{\frac{d}{dx}\left( {x^{3}\text{sen} y + y} \right)} & = & {\frac{d}{dx}\left( {4x + 3} \right)} & & & \text{Passo 1: Derive ambos os lados da equação.} \\
{\frac{d}{dx}\left( {x^{3}\text{sen} y} \right) + \frac{d}{dx}(y)} & = & 4 & & & \begin{array}{l}
\text{Passo 1.1: Aplique a regra da soma à esquerda.} \\
{\text{À direita,}\ \frac{d}{dx}\left( {4x + 3} \right) = 4.}
\end{array} \\
{\left( {\frac{d}{dx}\left( x^{3} \right) \cdot \text{sen} y + \frac{d}{dx}\left( {\text{sen} y} \right) \cdot x^{3}} \right) + \frac{dy}{dx}} & = & 4 & & & \begin{array}{l}
\text{Passo 1.2: Use a regra do produto para encontrar} \\
{\frac{d}{dx}\left( {x^{3}\text{sen} y} \right).\ \text{Observe que}\ \frac{d}{dx}(y) = \frac{dy}{dx}.}
\end{array} \\
{3x^{2}\text{sen} y + \left( {\text{cos} y\frac{dy}{dx}} \right) \cdot x^{3} + \frac{dy}{dx}} & = & 4 & & & \begin{array}{l}
{\text{Passo 1.3: Sabemos que}\ \frac{d}{dx}\left( x^{3} \right) = 3x^{2}.\ \text{Use a}} \\
{\text{regra da cadeia para obter}\ \frac{d}{dx}\left( {\text{sen} y} \right) = \text{cos} y\frac{dy}{dx}.}
\end{array} \\
{\text{x}^{3}\text{cos} y\frac{dy}{dx} + \frac{dy}{dx}} & = & {4 - 3x^{2}\text{sen} y} & & & \begin{array}{l}
{\text{Passo 2: Mantenha todos os termos que contêm}\ \frac{dy}{dx}\ \text{à}} \\
\text{esquerda. Mova todos os outros termos para a direita.}
\end{array} \\
{\frac{dy}{dx}\left( {\text{x}^{3}\text{cos} y + 1} \right)} & = & {4 - 3x^{2}\text{sen} y} & & & {\text{Passo 3: Coloque}\ \frac{dy}{dx}\ \text{em evidência à esquerda.}} \\
\frac{dy}{dx} & = & \frac{4 - 3x^{2}\text{sen} y}{x^{3}\text{cos} y + 1} & & & \begin{array}{l}
{\text{Passo 4: Resolva para}\ \frac{dy}{dx}\ \text{dividindo ambos os lados da}} \\
{\text{equação por}\ \text{x}^{3}\text{cos} y + 1.}
\end{array}
\end{array}
$$

### Exemplo 3.70

#### Usando a derivação implícita para encontrar uma segunda derivada

Encontre $\frac{d^{2}y}{dx^{2}}$ se $x^{2} + y^{2} = 25.$

#### Solução

No Exemplo 3.68, mostramos que $\frac{dy}{dx} = - \frac{x}{y}.$ Podemos derivar ambos os lados dessa equação para encontrar $\frac{d^{2}y}{dx^{2}}.$

$$
\begin{array}{clccl}
\frac{d^{2}y}{dx^{2}} & {= \frac{d}{dx}\left( {- \frac{x}{y}} \right)} & & & {\text{Diferencie ambos os lados de}\ \frac{dy}{dx} = - \frac{x}{y}.} \\
 & {= - \frac{\left( {1 \cdot y - x\frac{dy}{dx}} \right)}{y^{2}}} & & & {\text{Use a regra do quociente para encontrar}\ \frac{d}{dy}\left( {- \frac{x}{y}} \right).} \\
 & {= \frac{\text{−}y + x\frac{dy}{dx}}{y^{2}}} & & & \text{Simplifique.} \\
 & {= \frac{\text{−}y + x\left( {- \frac{x}{y}} \right)}{y^{2}}} & & & {\text{Substitua}\ \frac{dy}{dx} = - \frac{x}{y}.} \\
 & {= \frac{\text{−}y^{2} - x^{2}}{y^{3}}} & & & \text{Simplifique.}
\end{array}
$$

Neste ponto, encontramos uma expressão para $\frac{d^{2}y}{dx^{2}}.$ Se quisermos, podemos simplificar ainda mais a expressão lembrando que $x^{2} + y^{2} = 25$ e fazendo essa substituição no numerador para obter $\frac{d^{2}y}{dx^{2}} = - \frac{25}{y^{3}}.$

### Ponto de verificação 3.48

Encontre $\frac{dy}{dx}$ para $y$ definida implicitamente pela equação $4x^{5} + \text{tan} y = y^{2} + 5x.$

### Encontrando retas tangentes implicitamente

Agora que vimos a técnica de derivação implícita, podemos aplicá-la ao problema de encontrar equações de retas tangentes a curvas descritas por equações.

### Exemplo 3.71

#### Encontrando uma reta tangente a um círculo

Encontre uma equação da reta tangente à curva $x^{2} + y^{2} = 25$ no ponto $\left( {3,-4} \right).$

#### Solução

Embora pudéssemos encontrar essa equação sem usar a derivação implícita, usar esse método torna tudo muito mais fácil. No Exemplo 3.68, encontramos $\frac{dy}{dx} = - \frac{x}{y}.$

O coeficiente angular da reta tangente é encontrado substituindo $\left( {3,-4} \right)$ nessa expressão. Consequentemente, o coeficiente angular da reta tangente é
$$\frac{dy}{dx}\left| \begin{array}{l}
\\
{}_{({3,-4})}
\end{array} \right. = - \frac{3}{-4} = \frac{3}{4}.$$

Usando o ponto $\left( {3,-4} \right)$ e o coeficiente angular $\frac{3}{4}$ na equação ponto-inclinação da reta, obtemos a equação $y = \frac{3}{4}x - \frac{25}{4}$ (Figura 3.31).

![A reta y = 3/4x - 25/4 é tangente a x^2 + y^2 = 25 no ponto (3, −4).](/diagrams/calculus/3.31.png)

*Figura 3.31 A reta $y = \frac{3}{4}x - \frac{25}{4}$ é tangente a $x^{2} + y^{2} = 25$ no ponto (3, −4).*

### Exemplo 3.72

#### Encontrando a equação da reta tangente a uma curva

Encontre uma equação da reta tangente ao gráfico de $y^{3} + x^{3} - 3xy = 0$ no ponto $\left( {\frac{3}{2},\frac{3}{2}} \right)$ (Figura 3.32). Essa curva é conhecida como folium (ou folha) de Descartes.

![Encontrando a reta tangente ao folium de Descartes em (3/2,3/2).](/diagrams/calculus/3.32.png)

*Figura 3.32 Encontrando a reta tangente ao folium de Descartes em $\left( {\frac{3}{2},\frac{3}{2}} \right).$*

#### Solução

Comece encontrando $\frac{dy}{dx}.$

$$
\begin{array}{rll}
{\frac{d}{dx}\left( {y^{3} + x^{3} - 3xy} \right)} & = & {\frac{d}{dx}(0)} \\
{3y^{2}\frac{dy}{dx} + 3x^{2} - \left( {3y + \frac{dy}{dx}3x} \right)} & = & 0 \\
\frac{dy}{dx} & = & {\frac{3y - 3x^{2}}{3y^{2} - 3x}.}
\end{array}
$$

Em seguida, substitua $\left( {\frac{3}{2},\frac{3}{2}} \right)$ em $\frac{dy}{dx} = \frac{3y - 3x^{2}}{3y^{2} - 3x}$ para encontrar o coeficiente angular da reta tangente:

$$
\frac{dy}{dx}\left| \begin{array}{l}
 \\
{}_{({\frac{3}{2},\frac{3}{2}})}
\end{array} \right. = -1.
$$

Por fim, substitua na equação ponto-inclinação da reta para obter

$$
y = \text{−}x + 3.
$$

### Exemplo 3.73

#### Aplicando a derivação implícita

Em um jogo de videogame simples, um foguete viaja em uma órbita elíptica cuja trajetória é descrita pela equação $4x^{2} + 25y^{2} = 100.$ O foguete pode disparar mísseis ao longo de retas tangentes à sua trajetória. O objetivo do jogo é destruir um asteroide que se aproxima viajando ao longo do eixo *x* positivo em direção a $\left( {0,0} \right).$ Se o foguete dispara um míssil quando está localizado em $\left( {3,\frac{8}{5}} \right),$ onde ele interceptará o eixo *x*?

#### Solução

Para resolver esse problema, devemos determinar onde a reta tangente ao gráfico de

$4x^{2} + 25y^{2} = 100$ em $\left( {3,\frac{8}{5}} \right)$ intercepta o eixo *x*. Comece encontrando $\frac{dy}{dx}$ implicitamente.

Derivando, temos

$$
8x + 50y\frac{dy}{dx} = 0.
$$

Resolvendo para $\frac{dy}{dx},$ temos

$$
\frac{dy}{dx} = - \frac{4x}{25y}.
$$

O coeficiente angular da reta tangente é $\frac{dy}{dx}\left| {}_{({3,\frac{8}{5}})} \right. = - \frac{3}{10}.$ A equação da reta tangente é $y = - \frac{3}{10}x + \frac{5}{2}.$ Para determinar onde a reta intercepta o eixo *x*, resolva $0 = - \frac{3}{10}x + \frac{5}{2}.$ A solução é $x = \frac{25}{3}.$ O míssil intercepta o eixo *x* no ponto $\left( {\frac{25}{3},0} \right).$

### Ponto de verificação 3.49

Encontre uma equação da reta tangente à hipérbole $x^{2} - y^{2} = 16$ no ponto $\left( {5,3} \right).$
