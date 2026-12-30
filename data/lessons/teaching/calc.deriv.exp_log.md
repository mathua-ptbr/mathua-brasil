## 3.9 Derivadas de Funções Exponenciais e Logarítmicas

### Objetivos de Aprendizagem

- 3.9.1 Encontrar a derivada de funções exponenciais.
- 3.9.2 Encontrar a derivada de funções logarítmicas.
- 3.9.3 Usar a derivação logarítmica para determinar a derivada de uma função.

Até agora, aprendemos a derivar uma variedade de funções, incluindo funções trigonométricas, inversas e implícitas. Nesta seção, exploramos as derivadas de funções exponenciais e logarítmicas. Como discutimos em Introdução a Funções e Gráficos, as funções exponenciais desempenham um papel importante na modelagem do crescimento populacional e do decaimento de materiais radioativos. As funções logarítmicas podem ajudar a reescalar grandes quantidades e são particularmente úteis para reescrever expressões complicadas.

### Derivada da Função Exponencial

Assim como quando encontramos as derivadas de outras funções, podemos encontrar as derivadas de funções exponenciais e logarítmicas usando fórmulas. À medida que desenvolvemos essas fórmulas, precisamos fazer certas suposições básicas. As provas de que essas suposições são válidas estão além do escopo deste curso.

Em primeiro lugar, começamos com a suposição de que a função $B(x) = b^{x},b > 0,$ está definida para todo número real e é contínua. Em cursos anteriores, os valores das funções exponenciais para todos os números racionais foram definidos, começando com a definição de $b^{n},$ onde $n$ é um inteiro positivo, como o produto de $b$ multiplicado por si mesmo $n$ vezes. Mais tarde, definimos $b^{0} = 1,b^{\text{-}n} = \frac{1}{b^{n}},$ para um inteiro positivo $n,$ e $b^{s\text{/}t} = (\sqrt[t]{b})^{s}$ para inteiros positivos $s$ e $t.$ Essas definições deixam em aberto a questão do valor de $b^{r}$ onde $r$ é um número real arbitrário. Ao assumir a *continuidade* de $B(x) = b^{x},b > 0,$ podemos interpretar $b^{r}$ como $\underset{x\rightarrow r}{\text{lim}}b^{x}$ onde os valores de $x$ à medida que tomamos o limite são racionais. Por exemplo, podemos ver $4^{\pi}$ como o número que satisfaz

$$
\begin{array}{l}
{4^{3} < 4^{\pi} < 4^{4},4^{3.1} < 4^{\pi} < 4^{3.2},4^{3.14} < 4^{\pi} < 4^{3.15},} \\
{4^{3.141} < 4^{\pi} < 4^{3.142},4^{3.1415} < 4^{\pi} < 4^{3.1416}\text{,}\text{…}.}
\end{array}
$$

Como vemos na tabela a seguir, $4^{\pi} \approx 77,88.$

| $x$       | $4^{x}$     | $x$        | $4^{x}$     |
|-------------|---------------|--------------|---------------|
| 3       | 64            | 3,141593 | 77,8802710486 |
| 3,1     | 73,5166947198 | 3,1416   | 77,8810268071 |
| 3,14    | 77,7084726013 | 3,142    | 77,9242251944 |
| 3,141   | 77,8162741237 | 3,15     | 78,7932424541 |
| 3,1415  | 77,8702309526 | 3,2      | 84,4485062895 |
| 3,14159 | 77,8799471543 | 4        | 256           |

Tabela 3.6 Aproximando um Valor de $4^{\pi}$

Também assumimos que para $B(x) = b^{x},b > 0,$ o valor $B'(0)$ da derivada existe. Nesta seção, mostramos que, fazendo essa única suposição adicional, é possível provar que a função $B(x)$ é diferenciável em todos os pontos.

Fazemos uma última suposição: que existe um único valor de $b > 0$ para o qual $B'(0) = 1.$ Definimos $e$ como esse único valor, como fizemos em Introdução a Funções e Gráficos. A Figura 3.33 fornece os gráficos das funções $y = 2^{x},y = 3^{x},y = 2.7^{x},$ e $y = 2.8^{x}.$ Uma estimativa visual das inclinações das retas tangentes a essas funções em 0 fornece evidências de que o valor de *e* está em algum lugar entre 2,7 e 2,8. A função $E(x) = e^{x}$ é chamada de função exponencial natural. Sua inversa, $L(x) = \text{log}_{e}x = \text{ln} x$ é chamada de função logarítmica natural.

![O gráfico de E(x) = e^x está entre y = 2^x e y = 3^x.](/diagrams/calculus/exponential-family.svg)

*Figura 3.33 O gráfico de $E(x) = e^{x}$ está entre $y = 2^{x}$ e $y = 3^{x}.$*

Para uma melhor estimativa de $e,$ podemos construir uma tabela de estimativas de $B'(0)$ para funções da forma $B(x) = b^{x}.$ Antes de fazer isso, lembre-se de que

$$
B'(0) = \underset{x\rightarrow 0}{\text{lim}}\frac{b^{x} - b^{0}}{x - 0} = \underset{x\rightarrow 0}{\text{lim}}\frac{b^{x} - 1}{x} \approx \frac{b^{x} - 1}{x}
$$

para valores de $x$ muito próximos de zero. Para nossas estimativas, escolhemos $x = 0,00001$ e $x = -0,00001$ para obter a estimativa

$$
\frac{b^{-0.00001} - 1}{-0.00001} < B'(0) < \frac{b^{0.00001} - 1}{0.00001}.
$$

Veja a tabela a seguir.

| $b$ | $\frac{b^{-0.00001} - 1}{-0.00001} < B'(0) < \frac{b^{0.00001} - 1}{0.00001}$ | $b$ | $\frac{b^{-0.00001} - 1}{-0.00001} < B'(0) < \frac{b^{0.00001} - 1}{0.00001}$ |
|----|----|----|----|
| 2 | $0,693145 < B'(0) < 0,69315$ | 2,7183 | $1,000002 < B'(0) < 1,000012$ |
| 2,7 | $0,993247 < B'(0) < 0,993257$ | 2,719 | $1,000259 < B'(0) < 1,000269$ |
| 2,71 | $0,996944 < B'(0) < 0,996954$ | 2,72 | $1,000627 < B'(0) < 1,000637$ |
| 2,718 | $0,999891 < B'(0) < 0,999901$ | 2,8 | $1,029614 < B'(0) < 1,029625$ |
| 2,7182 | $0,999965 < B'(0) < 0,999975$ | 3 | $1,098606 < B'(0) < 1,098618$ |

Tabela 3.7 Estimando um Valor de $e$

As evidências da tabela sugerem que $2,7182 < e < 2,7183.$

O gráfico de $E(x) = e^{x}$ juntamente com a reta $y = x + 1$ são mostrados na Figura 3.34. Essa reta é tangente ao gráfico de $E(x) = e^{x}$ em $x = 0.$

![A reta tangente a E(x) = e^x em x = 0 tem inclinação 1.](/diagrams/calculus/3.34.png)

*Figura 3.34 A reta tangente a $E(x) = e^{x}$ em $x = 0$ tem inclinação 1.*

Agora que estabelecemos nossas suposições básicas, começamos nossa investigação explorando a derivada de $B(x) = b^{x},b > 0.$ Lembre-se de que assumimos que $B'(0)$ existe. Aplicando a definição de limite à derivada, concluímos que

$$
B'(0) = \underset{h\rightarrow 0}{\text{lim}}\frac{b^{0 + h} - b^{0}}{h} = \underset{h\rightarrow 0}{\text{lim}}\frac{b^{h} - 1}{h}.
$$

(3.28)

Passando para $B'(x),$ obtemos o seguinte.

$$
\begin{array}{clccl}
{B'(x)} & {= \underset{h\rightarrow 0}{\text{lim}}\frac{b^{x + h} - b^{x}}{h}} & & & \text{Aplique a definição de limite da derivada.} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{b^{x}b^{h} - b^{x}}{h}} & & & {\text{Observe que}\ b^{x + h} = b^{x}b^{h}.} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{b^{x}(b^{h} - 1)}{h}} & & & {\text{Coloque}\ b^{x}\ \text{em evidência}.} \\
 & {= b^{x}\underset{h\rightarrow 0}{\text{lim}}\frac{b^{h} - 1}{h}} & & & \text{Aplique uma propriedade dos limites.} \\
 & {= b^{x}B'(0)} & & & {\text{Use}\ B'(0) = \underset{h\rightarrow 0}{\text{lim}}\frac{b^{0 + h} - b^{0}}{h} = \underset{h\rightarrow 0}{\text{lim}}\frac{b^{h} - 1}{h}.}
\end{array}
$$

Vemos que, com base na suposição de que $B(x) = b^{x}$ é diferenciável em $0,B(x)$ não é apenas diferenciável em todos os pontos, mas sua derivada é

$$
B'(x) = b^{x}B'(0).
$$

(3.29)

Para $E(x) = e^{x},E'(0) = 1.$ Assim, temos $E'(x) = e^{x}.$ (O valor de $B'(0)$ para uma função arbitrária da forma $B(x) = b^{x},b > 0,$ será deduzido mais adiante.)

### Teorema 3.14

#### Derivada da Função Exponencial Natural

Seja $E(x) = e^{x}$ a função exponencial natural. Então

$$
E'(x) = e^{x}.
$$

Em geral,

$$
\frac{d}{dx}\left( e^{g(x)} \right) = e^{g(x)}g'(x).
$$

### Exemplo 3.74

#### Derivada de uma Função Exponencial

Encontre a derivada de $f(x) = e^{\text{tan}(2x)}.$

#### Solução

Usando a fórmula da derivada e a regra da cadeia,

$$
\begin{array}{cl}
{f'(x)} & {= e^{\text{tan}{({2x})}}\frac{d}{dx}\left( {\text{tan}\left( {2x} \right)} \right)} \\
 & {= e^{\text{tan}(2x)}\text{sec}^{2}\left( {2x} \right) \cdot 2.}
\end{array}
$$

### Exemplo 3.75

#### Combinando Regras de Derivação

Encontre a derivada de $y = \frac{e^{x^{2}}}{x}.$

#### Solução

Use a derivada da função exponencial natural, a regra do quociente e a regra da cadeia.

$$
\begin{array}{clccl}
y' & {= \frac{\left( {e^{x^{2}} \cdot 2} \right)x \cdot x - 1 \cdot e^{x^{2}}}{x^{2}}} & & & \text{Aplique a regra do quociente.} \\
 & {= \frac{e^{x^{2}}\left( {2x^{2} - 1} \right)}{x^{2}}} & & & \text{Simplifique.}
\end{array}
$$

### Verificação 3.50

Encontre a derivada de $h(x) = xe^{2x}.$

### Exemplo 3.76

#### Aplicando a Função Exponencial Natural

Uma colônia de mosquitos tem uma população inicial de 1000. Após $t$ dias, a população é dada por $A(t) = 1000e^{0.3t}.$ Mostre que a razão entre a taxa de variação da população, $A'(t),$ e a população, $A(t)$ é constante.

#### Solução

Primeiro encontre $A'(t).$ Usando a regra da cadeia, temos $A'(t) = 300e^{0.3t}.$ Assim, a razão entre a taxa de variação da população e a população é dada por

$$
\frac{A^{'}(t)}{A(t)} = \frac{300e^{0.3t}}{1000e^{0.3t}} = 0,3.
$$

A razão entre a taxa de variação da população e a população é a constante 0,3.

### Verificação 3.51

Se $A(t) = 1000e^{0.3t}$ descreve a população de mosquitos após $t$ dias, como no exemplo anterior, qual é a taxa de variação de $A(t)$ após 4 dias?

### Derivada da Função Logarítmica

Agora que temos a derivada da função exponencial natural, podemos usar a derivação implícita para encontrar a derivada de sua inversa, a função logarítmica natural.

### Teorema 3.15

#### A Derivada da Função Logarítmica Natural

Se $x > 0$ e $y = \text{ln} x,$ então

$$
\frac{dy}{dx} = \frac{1}{x}.
$$

(3.30)

De forma mais geral, seja $g(x)$ uma função diferenciável. Para todos os valores de $x$ para os quais $g(x) > 0,$ a derivada de $h(x) = \text{ln}\left( {g(x)} \right)$ é dada por

$$
h'(x) = \frac{1}{g(x)}g'(x).
$$

(3.31)

#### Demonstração

Se $x > 0$ e $y = \text{ln} x,$ então $e^{y} = x.$ Derivando ambos os lados dessa equação, obtemos a equação

$$
e^{y}\frac{dy}{dx} = 1.
$$

Resolvendo para $\frac{dy}{dx},$ obtemos

$$
\frac{dy}{dx} = \frac{1}{e^{y}}.
$$

Por fim, substituímos $x = e^{y}$ para obter

$$
\frac{dy}{dx} = \frac{1}{x}.
$$

Também podemos deduzir esse resultado aplicando o teorema da função inversa, como segue. Como $y = g(x) = \text{ln} x$ é a inversa de $f(x) = e^{x},$ aplicando o teorema da função inversa temos

$$
\frac{dy}{dx} = \frac{1}{f'\left( {g(x)} \right)} = \frac{1}{e^{\text{ln} x}} = \frac{1}{x}.
$$

Usando esse resultado e aplicando a regra da cadeia a $h(x) = \text{ln}\left( {g(x)} \right),$ obtemos

$$
h'(x) = \frac{1}{g(x)}g'(x).
$$

□

O gráfico de $y = \text{ln} x$ e sua derivada $\frac{dy}{dx} = \frac{1}{x}$ são mostrados na Figura 3.35.

![A função y = ln x é crescente em (0,+∞). Sua derivada y' = 1/x é maior que zero em (0,+∞).](/diagrams/calculus/3.35.png)

*Figura 3.35 $\text{A função}\ y = \text{ln} x$ é crescente em $(0,\text{+}\infty).$ Sua derivada $y' = \frac{1}{x}$ é maior que zero em $(0,\text{+}\infty).$*

### Exemplo 3.77

#### Calculando a Derivada de um Logaritmo Natural

Encontre a derivada de $f(x) = \text{ln}\left( {x^{3} + 3x - 4} \right).$

#### Solução

Use a Equação 3.31 diretamente.

$$
\begin{array}{clccl}
{f'(x)} & {= \frac{1}{x^{3} + 3x - 4} \cdot \left( {3x^{2} + 3} \right)} & & & {\text{Use}\ g(x) = x^{3} + 3x - 4\ \text{em}\ h'(x) = \frac{1}{g(x)}g'(x).} \\
 & {= \frac{3x^{2} + 3}{x^{3} + 3x - 4}} & & & \text{Reescreva.}
\end{array}
$$

### Exemplo 3.78

#### Usando Propriedades dos Logaritmos em uma Derivada

Encontre a derivada de $f(x) = \text{ln}\left( \frac{x^{2}\text{sin} x}{2x + 1} \right).$

#### Solução

À primeira vista, calcular essa derivada parece bastante complicado. No entanto, usando as propriedades dos logaritmos antes de encontrar a derivada, podemos tornar o problema muito mais simples.

$$
\begin{array}{rllccl}
{f(x)} & = & {\text{ln}\left( \frac{x^{2}\text{sin} x}{2x + 1} \right) = 2\text{ln} x + \text{ln}\left( {\text{sin} x} \right) - \text{ln}\left( {2x + 1} \right)} & & & \text{Aplique as propriedades dos logaritmos.} \\
{f'(x)} & = & {\frac{2}{x} + \text{cot} x - \frac{2}{2x + 1}} & & & {\text{Aplique a regra da soma e}\ h'(x) = \frac{1}{g(x)}g'(x).}
\end{array}
$$

### Verificação 3.52

Derive: $f(x) = \text{ln}\left( {3x + 2} \right)^{5}.$

Agora que podemos derivar a função logarítmica natural, podemos usar esse resultado para encontrar as derivadas de $y = log_{b}x$ e $y = b^{x}$ para $b > 0,b \neq 1.$

### Teorema 3.16

#### Derivadas de Funções Exponenciais e Logarítmicas Gerais

Seja $b > 0,b \neq 1,$ e seja $g(x)$ uma função diferenciável.

1.  Se, $y = \text{log}_{b}x,$ então  
    ``` math
    \frac{dy}{dx} = \frac{1}{x\text{ln} b}.
    ```
    (3.32)  
    De forma mais geral, se $h(x) = \text{log}_{b}\left( {g(x)} \right),$ então para todos os valores de *x* para os quais $g(x) > 0,$  
    ``` math
    h'(x) = \frac{g'(x)}{g(x)\text{ln} b}.
    ```
    (3.33)
2.  Se $y = b^{x},$ então  
    ``` math
    \frac{dy}{dx} = b^{x}\text{ln} b.
    ```
    (3.34)  
    De forma mais geral, se $h(x) = b^{g(x)},$ então  
    ``` math
    h'(x) = b^{g(x)}g\text{'}(x)\text{ln} b.
    ```
    (3.35)

#### Demonstração

Se $y = \text{log}_{b}x,$ então $b^{y} = x.$ Segue que $\text{ln}\left( b^{y} \right) = \text{ln}\ x.$ Assim $y\ \text{ln}\ b = \text{ln}\ x.$ Resolvendo para $y,$ temos $y = \frac{\text{ln} x}{\text{ln} b}.$ Derivando e lembrando que $\text{ln} b$ é uma constante, vemos que

$$
\frac{dy}{dx} = \frac{1}{x\text{ln} b}.
$$

A derivada na Equação 3.32 agora segue da regra da cadeia.

Se $y = b^{x},$ então $\text{ln}\ y = x\text{ln} b.$ Usando a derivação implícita, novamente lembrando que $\text{ln} b$ é constante, segue que $\frac{1}{y}\ \frac{dy}{dx} = \text{ln} b.$ Resolvendo para $\frac{dy}{dx}$ e substituindo $y = b^{x},$ vemos que

$$
\frac{dy}{dx} = y\text{ln} b = b^{x}\text{ln} b.
$$

A derivada mais geral (Equação 3.35) segue da regra da cadeia.

□

### Exemplo 3.79

#### Aplicando Fórmulas de Derivação

Encontre a derivada de $h(x) = \frac{3^{x}}{3^{x} + 2}.$

#### Solução

Use a regra do quociente e as Derivadas de Funções Exponenciais e Logarítmicas Gerais.

$$
\begin{array}{clccl}
{h'(x)} & {= \frac{3^{x}\text{ln} 3\left( {3^{x} + 2} \right) - 3^{x}\text{ln} 3\left( 3^{x} \right)}{\left( {3^{x} + 2} \right)^{2}}} & & & \text{Aplique a regra do quociente.} \\
 & {= \frac{2 \cdot 3^{x}\text{ln} 3}{\left( {3^{x} + 2} \right)^{2}}} & & & \text{Simplifique.}
\end{array}
$$

### Exemplo 3.80

#### Encontrando a Inclinação de uma Reta Tangente

Encontre a inclinação da reta tangente ao gráfico de $y = \text{log}_{2}\left( {3x + 1} \right)$ em $x = 1.$

#### Solução

Para encontrar a inclinação, devemos calcular $\frac{dy}{dx}$ em $x = 1.$ Usando a Equação 3.33, vemos que

$$
\frac{dy}{dx} = \frac{3}{\left( {3x + 1} \right)\text{ln} 2}.
$$

Calculando a derivada em $x = 1,$ vemos que a reta tangente tem inclinação

$$
\frac{dy}{dx}{\left| \begin{array}{l}
 \\
{}_{x = 1}
\end{array} \right. = \frac{3}{4\text{ln} 2} = \frac{3}{\text{ln} 16}.}
$$

### Verificação 3.53

Encontre a inclinação da reta tangente a $y = 3^{x}$ em $x = 2.$

### Derivação Logarítmica

Neste ponto, podemos calcular derivadas de funções da forma $y = \left( {g(x)} \right)^{n}$ para certos valores de $n,$ bem como funções da forma $y = b^{g(x)},$ onde $b > 0$ e $b \neq 1.$ Infelizmente, ainda não conhecemos as derivadas de funções como $y = x^{x}$ ou $y = x^{\pi}.$ Essas funções exigem uma técnica chamada derivação logarítmica, que nos permite derivar qualquer função da forma $h(x) = g(x)^{f(x)}.$ Ela também pode ser usada para converter um problema de derivação muito complexo em um mais simples, como encontrar a derivada de $y = \frac{x\sqrt{2x + 1}}{e^{x}\text{sin}^{3}x}.$ Descrevemos essa técnica na seguinte estratégia de resolução de problemas.

### Estratégia de Resolução de Problemas

#### Usando a Derivação Logarítmica

1.  Para derivar $y = h(x)$ usando derivação logarítmica, tome o logaritmo natural de ambos os lados da equação para obter $\text{ln}\ y = \text{ln}\left( {h(x)} \right).$
2.  Use as propriedades dos logaritmos para expandir $\text{ln}\left( {h(x)} \right)$ o máximo possível.
3.  Derive ambos os lados da equação. À esquerda teremos $\frac{1}{y}\ \frac{dy}{dx}.$
4.  Multiplique ambos os lados da equação por $y$ para resolver para $\frac{dy}{dx}.$
5.  Substitua $y$ por $h(x).$

### Exemplo 3.81

#### Usando a Derivação Logarítmica

Encontre a derivada de $y = \left( {2x^{4} + 1} \right)^{\text{tan} x}.$

#### Solução

Use a derivação logarítmica para encontrar essa derivada.

$$
\begin{array}{rllccl}
{\text{ln} y} & = & {\text{ln}\left( {2x^{4} + 1} \right)^{\text{tan} x}} & & & \text{Passo 1. Tome o logaritmo natural de ambos os lados.} \\
{\text{ln} y} & = & {\text{tan} x\text{ln}\left( {2x^{4} + 1} \right)} & & & \text{Passo 2. Expanda usando as propriedades dos logaritmos.} \\
{\frac{1}{y}\ \frac{dy}{dx}} & = & {\text{sec}^{2}x\text{ln}\left( {2x^{4} + 1} \right) + \frac{8x^{3}}{2x^{4} + 1} \cdot \text{tan} x} & & & \begin{array}{l}
\text{Passo 3. Derive ambos os lados. Use a} \\
\text{regra do produto à direita.}
\end{array} \\
\frac{dy}{dx} & = & {y \cdot \left( {\text{sec}^{2}x\text{ln}\left( {2x^{4} + 1} \right) + \frac{8x^{3}}{2x^{4} + 1} \cdot \text{tan} x} \right)} & & & {\text{Passo 4. Multiplique por}\ y\ \text{em ambos os lados.}} \\
\frac{dy}{dx} & = & {\left( {2x^{4} + 1} \right)^{\text{tan} x}\left( {\text{sec}^{2}x\text{ln}\left( {2x^{4} + 1} \right) + \frac{8x^{3}}{2x^{4} + 1} \cdot \text{tan} x} \right)} & & & {\text{Passo 5. Substitua}\ y = \left( {2x^{4} + 1} \right)^{\text{tan} x}.}
\end{array}
$$

### Exemplo 3.82

#### Usando a Derivação Logarítmica

Encontre a derivada de $y = \frac{x\sqrt{2x + 1}}{e^{x}\text{sin}^{3}x}.$

#### Solução

Este problema realmente faz uso das propriedades dos logaritmos e das regras de derivação apresentadas neste capítulo.

$$
\begin{array}{rllccl}
{\text{ln} y} & = & {\text{ln}\ \frac{x\sqrt{2x + 1}}{e^{x}\text{sin}^{3}x}} & & & \text{Passo 1. Tome o logaritmo natural de ambos os lados.} \\
{\text{ln} y} & = & {\text{ln} x + \frac{1}{2}\text{ln}\left( {2x + 1} \right) - x\text{ln} e - 3\text{ln}\text{sin} x} & & & \text{Passo 2. Expanda usando as propriedades dos logaritmos.} \\
{\frac{1}{y}\ \frac{dy}{dx}} & = & {\frac{1}{x} + \frac{1}{2x + 1} - 1 - 3\frac{\text{cos} x}{\text{sin} x}} & & & \text{Passo 3. Derive ambos os lados.} \\
\frac{dy}{dx} & = & {y\left( {\frac{1}{x} + \frac{1}{2x + 1} - 1 - 3\text{cot} x} \right)} & & & {\text{Passo 4. Multiplique por}\ y\ \text{em ambos os lados.}} \\
\frac{dy}{dx} & = & {\frac{x\sqrt{2x + 1}}{e^{x}\text{sin}^{3}x}\left( {\frac{1}{x} + \frac{1}{2x + 1} - 1 - 3\text{cot} x} \right)} & & & {\text{Passo 5. Substitua}\ y = \frac{x\sqrt{2x + 1}}{e^{x}\text{sin}^{3}x}.}
\end{array}
$$

### Exemplo 3.83

#### Estendendo a Regra da Potência

Encontre a derivada de $y = x^{r}$ onde $r$ é um número real arbitrário.

#### Solução

O processo é o mesmo do Exemplo 3.82, embora com menos complicações.

$$
\begin{array}{rllccl}
{\text{ln} y} & = & {\text{ln}x^{r}} & & & \text{Passo 1. Tome o logaritmo natural de ambos os lados.} \\
{\text{ln} y} & = & {r\text{ln} x} & & & \text{Passo 2. Expanda usando as propriedades dos logaritmos.} \\
{\frac{1}{y}\ \frac{dy}{dx}} & = & {r\frac{1}{x}} & & & \text{Passo 3. Derive ambos os lados.} \\
\frac{dy}{dx} & = & {y\frac{r}{x}} & & & {\text{Passo 4. Multiplique por}\ y\ \text{em ambos os lados.}} \\
\frac{dy}{dx} & = & {x^{r}\frac{r}{x}} & & & {\text{Passo 5. Substitua}\ y = x^{r}.} \\
\frac{dy}{dx} & = & {rx^{r - 1}} & & & \text{Simplifique.}
\end{array}
$$

### Verificação 3.54

Use a derivação logarítmica para encontrar a derivada de $y = x^{x}.$

### Verificação 3.55

Encontre a derivada de $y = \left( {\text{tan} x} \right)^{\pi}.$
