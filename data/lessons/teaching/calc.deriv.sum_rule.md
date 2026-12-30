> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 3.3 Regras de Diferenciação

### Objetivos de Aprendizagem

- 3.3.1 Enunciar as regras da constante, do múltiplo constante e da potência.
- 3.3.2 Aplicar as regras da soma e da diferença para combinar derivadas.
- 3.3.3 Usar a regra do produto para encontrar a derivada de um produto de funções.
- 3.3.4 Usar a regra do quociente para encontrar a derivada de um quociente de funções.
- 3.3.5 Estender a regra da potência para funções com expoentes negativos.
- 3.3.6 Combinar as regras de diferenciação para encontrar a derivada de um polinômio ou de uma função racional.

Encontrar derivadas de funções usando a definição de derivada pode ser um processo longo e, para certas funções, bastante desafiador. Por exemplo, anteriormente encontramos que $\frac{d}{dx}\left( \sqrt{x} \right) = \frac{1}{2\sqrt{x}}$ usando um processo que envolvia multiplicar uma expressão por um conjugado antes de calcular um limite. O processo que poderíamos usar para calcular $\frac{d}{dx}\left( \sqrt[3]{x} \right)$ usando a definição, embora semelhante, é mais complicado. Nesta seção, desenvolvemos regras para encontrar derivadas que nos permitem contornar esse processo. Começamos pelo básico.

### As Regras Básicas

As funções $f(x) = c$ e $g(x) = x^{n}$, em que $n$ é um inteiro positivo, são os blocos de construção a partir dos quais todos os polinômios e funções racionais são construídos. Para encontrar derivadas de polinômios e funções racionais de forma eficiente, sem recorrer à definição de derivada por limite, devemos primeiro desenvolver fórmulas para diferenciar essas funções básicas.

#### A Regra da Constante

Aplicamos primeiro a definição de derivada por limite para encontrar a derivada da função constante, $f(x) = c.$ Para essa função, tanto $f(x) = c$ quanto $f\left( {x + h} \right) = c,$ de modo que obtemos o seguinte resultado:

$$
\begin{array}{cl}
{f'(x)} & {= \underset{h\rightarrow 0}{\text{lim}}\frac{f\left( {x + h} \right) - f(x)}{h}} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{c - c}{h}} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{0}{h}} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}0 = 0.}
\end{array}
$$

A regra para diferenciar funções constantes é chamada de regra da constante. Ela afirma que a derivada de uma função constante é zero; isto é, como uma função constante é uma reta horizontal, o coeficiente angular, ou a taxa de variação, de uma função constante é 0. Reenunciamos essa regra no teorema a seguir.

### Teorema 3.2

#### A Regra da Constante

Seja $c$ uma constante.

Se $f(x) = c,$ então $f'(x) = 0.$

Alternativamente, podemos expressar essa regra como

$$
\frac{d}{dx}(c) = 0.
$$

### Exemplo 3.17

#### Aplicando a Regra da Constante

Encontre a derivada de $f(x) = 8.$

#### Solução

Esta é apenas uma aplicação em um único passo da regra:

$$
f'(x) = 0.
$$

### Ponto de Verificação 3.11

Encontre a derivada de $g(x) = -3.$

### A Regra da Potência

Mostramos que

$$
\frac{d}{dx}\left( x^{2} \right) = 2x\ \text{e}\ \frac{d}{dx}\left( x^{1\text{/}2} \right) = \frac{1}{2}x^{\text{−}{1\text{/}2}}.
$$

Neste ponto, você pode começar a perceber um padrão se desenvolvendo para derivadas da forma $\frac{d}{dx}\left( x^{n} \right).$ Continuamos nosso exame das fórmulas de derivadas diferenciando funções potência da forma $f(x) = x^{n}$ em que $n$ é um inteiro positivo. Desenvolvemos fórmulas para derivadas desse tipo de função em etapas, começando com potências inteiras positivas. Antes de enunciar e provar a regra geral para derivadas de funções dessa forma, examinamos um caso específico, $\frac{d}{dx}(x^{3}).$ Ao acompanhar essa dedução, observe que a técnica usada nesse caso é essencialmente a mesma usada para provar o caso geral.

### Exemplo 3.18

#### Diferenciando $x^{3}$

Encontre $\frac{d}{dx}\left( x^{3} \right).$

#### Solução

$$
\begin{array}{clccc}
{\frac{d}{dx}\left( x^{3} \right)} & {= \underset{h\rightarrow 0}{\text{lim}}\frac{{(x + h)}^{3} - x^{3}}{h}} & & & \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{x^{3} + 3x^{2}h + 3xh^{2} + h^{3} - x^{3}}{h}} & & & \begin{array}{l}
\text{Observe que o primeiro termo da expansão de} \\
{{(x + h)}^{3}\ \text{é}\ x^{3}\ \text{e o segundo termo é}\ 3x^{2}h.\ \text{Todos}} \\
{\text{os outros termos contêm potências de}\ h\ \text{que são dois ou}} \\
\text{maiores.}
\end{array} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{3x^{2}h + 3xh^{2} + h^{3}}{h}} & & & \begin{array}{l}
{\text{Neste passo os termos}\ x^{3}\ \text{foram cancelados,}} \\
{\text{restando apenas termos que contêm}\ h.}
\end{array} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}\frac{h(3x^{2} + 3xh + h^{2})}{h}} & & & {\text{Coloque o fator comum}\ h\ \text{em evidência.}} \\
 & {= \underset{h\rightarrow 0}{\text{lim}}(3x^{2} + 3xh + h^{2})} & & & \begin{array}{l}
{\text{Após cancelar o fator comum}\ h,\text{o}} \\
{\text{único termo que não contém}\ h\ \text{é}\ 3x^{2}.}
\end{array} \\
 & {= 3x^{2}} & & & {\text{Faça}\ h\ \text{tender a 0.}}
\end{array}
$$

### Ponto de Verificação 3.12

Encontre $\frac{d}{dx}\left( x^{4} \right).$

Como veremos, o procedimento para encontrar a derivada da forma geral $f(x) = x^{n}$ é muito semelhante. Embora muitas vezes não seja aconselhável tirar conclusões gerais de exemplos específicos, observamos que, ao diferenciar $f(x) = x^{3},$ o expoente de $x$ torna-se o coeficiente de $x^{2}$ na derivada e o expoente de $x$ na derivada diminui em 1. O teorema a seguir afirma que a regra da potência vale para todas as potências inteiras positivas de $x.$ Eventualmente estenderemos esse resultado para potências inteiras negativas. Mais adiante, veremos que essa regra também pode ser estendida primeiro para potências racionais de $x$ e depois para potências arbitrárias de $x.$ Esteja ciente, no entanto, de que essa regra não se aplica a funções em que uma constante é elevada a um expoente variável, como $f(x) = 3^{x}.$

### Teorema 3.3

#### A Regra da Potência

Seja $n$ um inteiro positivo. Se $f(x) = x^{n},$ então

$$
f'(x) = nx^{n - 1}.
$$

Alternativamente, podemos expressar essa regra como

$$
\frac{d}{dx}x^{n} = nx^{n - 1}.
$$

#### Demonstração

Para $f(x) = x^{n}$ em que $n$ é um inteiro positivo, temos

$$
f'(x) = \underset{h\rightarrow 0}{\text{lim}}\frac{{(x + h)}^{n} - x^{n}}{h}.
$$

$$
\text{Como}\ {(x + h)}^{n} = x^{n} + nx^{n - 1}h + \begin{pmatrix}
n \\
2
\end{pmatrix}\ x^{n - 2}h^{2} + \begin{pmatrix}
n \\
3
\end{pmatrix}\ x^{n - 3}h^{3} + \text{…} + nxh^{n - 1} + h^{n},
$$

vemos que

$$
{(x + h)}^{n} - x^{n} = nx^{n - 1}h + \begin{pmatrix}
n \\
2
\end{pmatrix}\ x^{n - 2}h^{2} + \begin{pmatrix}
n \\
3
\end{pmatrix}\ x^{n - 3}h^{3} + \text{…} + nxh^{n - 1} + h^{n}.
$$

Em seguida, dividimos ambos os lados por *h*:

$$
\frac{\left( {x + h} \right)^{n} - x^{n}}{h} = \frac{nx^{n - 1}h + \begin{pmatrix}
n \\
2
\end{pmatrix}\ x^{n - 2}h^{2} + \begin{pmatrix}
n \\
3
\end{pmatrix}\ x^{n - 3}h^{3} + \text{…} + nxh^{n - 1} + h^{n}}{h}.
$$

Assim,

$$
\frac{\left( {x + h} \right)^{n} - x^{n}}{h} = nx^{n - 1} + \begin{pmatrix}
n \\
2
\end{pmatrix}\ x^{n - 2}h + \begin{pmatrix}
n \\
3
\end{pmatrix}\ x^{n - 3}h^{2} + \text{…} + nxh^{n - 2} + h^{n - 1}.
$$

Finalmente,

$$
\begin{array}{cl}
{f'(x)} & {= \underset{h\rightarrow 0}{\text{lim}}\left( {nx^{n - 1} + \begin{pmatrix}
n \\
2
\end{pmatrix}\ x^{n - 2}h + \begin{pmatrix}
n \\
3
\end{pmatrix}\ x^{n - 3}h^{2} + \text{…} + nxh^{n - 2} + h^{n - 1}} \right)} \\
 & {= nx^{n - 1}.}
\end{array}
$$

□

### Exemplo 3.19

#### Aplicando a Regra da Potência

Encontre a derivada da função $f(x) = x^{10}$ aplicando a regra da potência.

#### Solução

Usando a regra da potência com $n = 10,$ obtemos

$$
f'(x) = 10x^{10 - 1} = 10x^{9}.
$$

### Ponto de Verificação 3.13

Encontre a derivada de $f(x) = x^{7}.$

### As Regras da Soma, da Diferença e do Múltiplo Constante

Encontramos nossas próximas regras de diferenciação observando as derivadas de somas, diferenças e múltiplos constantes de funções. Assim como ao trabalhar com funções, existem regras que facilitam encontrar derivadas de funções que somamos, subtraímos ou multiplicamos por uma constante. Essas regras estão resumidas no teorema a seguir.

### Teorema 3.4

#### Regras da Soma, da Diferença e do Múltiplo Constante

Sejam $f(x)$ e $g(x)$ funções diferenciáveis e $k$ uma constante. Então cada uma das equações a seguir é válida.

Regra da Soma. A derivada da soma de uma função $f$ e uma função $g$ é igual à soma da derivada de $f$ com a derivada de $g.$

$$
\frac{d}{dx}\left( {f(x) + g(x)} \right) = \frac{d}{dx}\left( {f(x)} \right) + \frac{d}{dx}\left( {g(x)} \right);
$$

isto é,

$$
\text{para}\ j(x) = f(x) + g(x),j'(x) = f'(x) + g'(x).
$$

Regra da Diferença. A derivada da diferença de uma função *f* e uma função *g* é igual à diferença da derivada de *f* com a derivada de $g\text{:}$

$$
\frac{d}{dx}\left( {f(x) - g(x)} \right) = \frac{d}{dx}\left( {f(x)} \right) - \frac{d}{dx}\left( {g(x)} \right);
$$

isto é,

$$
\text{para}\ j(x) = f(x) - g(x),j'(x) = f'(x) - g'(x).
$$

Regra do Múltiplo Constante. A derivada de uma constante *k* multiplicada por uma função *f* é igual à constante multiplicada pela derivada:

$$
\frac{d}{dx}\left( {kf(x)} \right) = k\frac{d}{dx}\left( {f(x)} \right);
$$

isto é,

$$
\text{para}\ j(x) = kf(x),j'(x) = kf'(x).
$$

#### Demonstração

Apresentamos aqui apenas a demonstração da regra da soma. As demais seguem de maneira semelhante.

Para funções diferenciáveis $f(x)$ e $g(x),$ definimos $j(x) = f(x) + g(x).$ Usando a definição de derivada por limite, temos

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\frac{j\left( {x + h} \right) - j(x)}{h}.
$$

Substituindo $j\left( {x + h} \right) = f\left( {x + h} \right) + g\left( {x + h} \right)$ e $j(x) = f(x) + g(x),$ obtemos

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\frac{\left( {f\left( {x + h} \right) + g\left( {x + h} \right)} \right) - \left( {f(x) + g(x)} \right)}{h}.
$$

Reorganizando e reagrupando os termos, temos

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\left( {\frac{f\left( {x + h} \right) - f(x)}{h} + \frac{g\left( {x + h} \right) - g(x)}{h}} \right).
$$

Aplicamos agora a lei da soma para limites e a definição de derivada para obter

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\left( \frac{f\left( {x + h} \right) - f(x)}{h} \right) + \underset{h\rightarrow 0}{\text{lim}}\left( \frac{g\left( {x + h} \right) - g(x)}{h} \right) = f'(x) + g'(x).
$$

□

### Exemplo 3.20

#### Aplicando a Regra do Múltiplo Constante

Encontre a derivada de $g(x) = 3x^{2}$ e compare-a com a derivada de $f(x) = x^{2}.$

#### Solução

Usamos a regra da potência diretamente:

$$
g'(x) = \frac{d}{dx}\left( {3x^{2}} \right) = 3\frac{d}{dx}\left( x^{2} \right) = 3\left( {2x} \right) = 6x.
$$

Como $f(x) = x^{2}$ tem derivada $f'(x) = 2x,$ vemos que a derivada de $g(x)$ é 3 vezes a derivada de $f(x).$ Essa relação é ilustrada na Figura 3.18.

![A derivada de g(x) é 3 vezes a derivada de f(x).](/diagrams/calculus/3.18.png)

*Figura 3.18 A derivada de $g(x)$ é 3 vezes a derivada de $f(x).$*

### Exemplo 3.21

#### Aplicando as Regras Básicas de Diferenciação

Encontre a derivada de $f(x) = 2x^{5} + 7.$

#### Solução

Começamos aplicando a regra para diferenciar a soma de duas funções, seguida pelas regras para diferenciar múltiplos constantes de funções e pela regra para diferenciar potências. Para entender melhor a sequência em que as regras de diferenciação são aplicadas, usamos a notação de Leibniz ao longo da solução:

$$
\begin{array}{clccc}
{f'(x)} & {= \frac{d}{dx}\left( {2x^{5} + 7} \right)} & & & \\
 & {= \frac{d}{dx}\left( {2x^{5}} \right) + \frac{d}{dx}(7)} & & & \text{Aplique a regra da soma.} \\
 & {= 2\frac{d}{dx}\left( x^{5} \right) + \frac{d}{dx}(7)} & & & \text{Aplique a regra do múltiplo constante.} \\
 & {= 2\left( {5x^{4}} \right) + 0} & & & \text{Aplique a regra da potência e a regra da constante.} \\
 & {= 10x^{4}.} & & & \text{Simplifique.}
\end{array}
$$

### Ponto de Verificação 3.14

Encontre a derivada de $f(x) = 2x^{3} - 6x^{2} + 3.$

### Exemplo 3.22

#### Encontrando a Equação de uma Reta Tangente

Encontre uma equação da reta tangente ao gráfico de $f(x) = x^{2} - 4x + 6$ em $x = 1.$

#### Solução

Para encontrar uma equação da reta tangente, precisamos de um ponto e de um coeficiente angular. Para encontrar o ponto, calcule

$$
f(1) = 1^{2} - 4(1) + 6 = 3.
$$

Isso nos dá o ponto $\left( {1,3} \right).$ Como o coeficiente angular da reta tangente em 1 é $f'(1),$ devemos primeiro encontrar $f'(x).$ Usando a definição de derivada, temos

$$
f'(x) = 2x - 4
$$

de modo que o coeficiente angular da reta tangente é $f'(1) = -2.$ Usando a fórmula ponto-inclinação, vemos que a equação da reta tangente é

$$
y - 3 = -2\left( {x - 1} \right).
$$

Colocando a equação da reta na forma reduzida, obtemos

$$
y = -2x + 5.
$$

### Ponto de Verificação 3.15

Encontre uma equação da reta tangente ao gráfico de $f(x) = 3x^{2} - 11$ em $x = 2.$ Use a forma ponto-inclinação.

### A Regra do Produto

Agora que examinamos as regras básicas, podemos começar a analisar algumas das regras mais avançadas. A primeira examina a derivada do produto de duas funções. Embora possa ser tentador supor que a derivada do produto é o produto das derivadas, de modo semelhante às regras da soma e da diferença, a regra do produto não segue esse padrão. Para ver por que não podemos usar esse padrão, considere a função $f(x) = x^{2},$ cuja derivada é $f'(x) = 2x$ e não $\frac{d}{dx}(x) \cdot \frac{d}{dx}(x) = 1 \cdot 1 = 1.$

### Teorema 3.5

#### Regra do Produto

Sejam $f(x)$ e $g(x)$ funções diferenciáveis. Então

$$
\frac{d}{dx}\left( {f(x)g(x)} \right) = \frac{d}{dx}\left( {f(x)} \right) \cdot g(x) + \frac{d}{dx}\left( {g(x)} \right) \cdot f(x).
$$

Isto é,

$$
\text{se}\ j(x) = f(x)g(x),\text{então}\ j'(x) = f'(x)g(x) + g'(x)f(x).
$$

Isso significa que a derivada de um produto de duas funções é a derivada da primeira função vezes a segunda função mais a derivada da segunda função vezes a primeira função.

#### Demonstração

Começamos supondo que $f(x)$ e $g(x)$ são funções diferenciáveis. Em um ponto-chave desta demonstração, precisamos usar o fato de que, como $g(x)$ é diferenciável, ela também é contínua. Em particular, usamos o fato de que, como $g(x)$ é contínua, $\underset{h\rightarrow 0}{\text{lim}}g\left( {x + h} \right) = g(x).$

Aplicando a definição de derivada por limite a $j(x) = f(x)g(x),$ obtemos

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\frac{f\left( {x + h} \right)g\left( {x + h} \right) - f(x)g(x)}{h}.
$$

Somando e subtraindo $f(x)g(x + h)$ no numerador, temos

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\frac{f\left( {x + h} \right)g\left( {x + h} \right) - f(x)g\left( {x + h} \right) + f(x)g\left( {x + h} \right) - f(x)g(x)}{h}.
$$

Depois de separar esse quociente e aplicar a lei da soma para limites, a derivada se torna

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\left( \frac{f\left( {x + h} \right)g\left( {x + h} \right) - f(x)g\left( {x + h} \right)}{h} \right) + \underset{h\rightarrow 0}{\text{lim}}\left( \frac{f(x)g\left( {x + h} \right) - f(x)g(x)}{h} \right).
$$

Reorganizando, obtemos

$$
j'(x) = \underset{h\rightarrow 0}{\text{lim}}\left( {\frac{f\left( {x + h} \right) - f(x)}{h} \cdot g(x + h)} \right) + \underset{h\rightarrow 0}{\text{lim}}\left( {\frac{g\left( {x + h} \right) - g(x)}{h} \cdot f(x)} \right).
$$

Usando a continuidade de $g(x),$ a definição das derivadas de $f(x)$ e $g(x),$ e aplicando as leis dos limites, chegamos à regra do produto,

$$
j'(x) = f'(x)g(x) + g'(x)f(x).
$$

□

### Exemplo 3.23

#### Aplicando a Regra do Produto a Funções em um Ponto

Para $j(x) = f(x)g(x),$ use a regra do produto para encontrar $j'(2)$ se $f(2) = 3,f'(2) = -4,g(2) = 1,$ e $g'(2) = 6.$

#### Solução

Como $j(x) = f(x)g(x),j'(x) = f'(x)g(x) + g'(x)f(x),$ e portanto

$$
j'(2) = f'(2)g(2) + g'(2)f(2) = (-4)(1) + (6)(3) = 14.
$$

### Exemplo 3.24

#### Aplicando a Regra do Produto a Binômios

Para $j(x) = (x^{2} + 2)(3x^{3} - 5x),$ encontre $j'(x)$ aplicando a regra do produto. Verifique o resultado encontrando primeiro o produto e depois diferenciando.

#### Solução

Se definirmos $f(x) = x^{2} + 2$ e $g(x) = 3x^{3} - 5x,$ então $f'(x) = 2x$ e $g'(x) = 9x^{2} - 5.$ Assim,

$$
j'(x) = f'(x)g(x) + g'(x)f(x) = \left( {2x} \right)\left( {3x^{3} - 5x} \right) + (9x^{2} - 5)(x^{2} + 2).
$$

Simplificando, temos

$$
j'(x) = 15x^{4} + 3x^{2} - 10.
$$

Para verificar, vemos que $j(x) = 3x^{5} + x^{3} - 10x$ e, consequentemente, $j'(x) = 15x^{4} + 3x^{2} - 10.$

### Ponto de Verificação 3.16

Use a regra do produto para obter a derivada de $j(x) = 2x^{5}\left( {4x^{2} + x} \right).$

### A Regra do Quociente

Tendo desenvolvido e praticado a regra do produto, consideramos agora a diferenciação de quocientes de funções. Como vemos no teorema a seguir, a derivada do quociente não é o quociente das derivadas; em vez disso, é a derivada da função no numerador vezes a função no denominador menos a derivada da função no denominador vezes a função no numerador, tudo dividido pelo quadrado da função no denominador. Para compreender melhor por que não podemos simplesmente tomar o quociente das derivadas, lembre-se de que

$$
\frac{d}{dx}\left( x^{2} \right) = 2x,\text{não}\ \frac{\frac{d}{dx}\left( x^{3} \right)}{\frac{d}{dx}(x)} = \frac{3x^{2}}{1} = 3x^{2}.
$$

### Teorema 3.6

#### A Regra do Quociente

Sejam $f(x)$ e $g(x)$ funções diferenciáveis. Então

$$
\frac{d}{dx}\left( \frac{f(x)}{g(x)} \right) = \frac{\frac{d}{dx}(f(x)) \cdot g(x) - \frac{d}{dx}(g(x)) \cdot f(x)}{{(g(x))}^{2}}.
$$

Isto é,

$$
\text{se}\ j(x) = \frac{f(x)}{g(x)},\text{então}\ j'(x) = \frac{f'(x)g(x) - g'(x)f(x)}{{(g(x))}^{2}}.
$$

A demonstração da regra do quociente é muito semelhante à demonstração da regra do produto, por isso é omitida aqui. Em vez disso, aplicamos essa nova regra para encontrar derivadas no próximo exemplo.

### Exemplo 3.25

#### Aplicando a Regra do Quociente

Use a regra do quociente para encontrar a derivada de $k(x) = \frac{5x^{2}}{4x + 3}.$

#### Solução

Sejam $f(x) = 5x^{2}$ e $g(x) = 4x + 3.$ Assim, $f'(x) = 10x$ e $g'(x) = 4.$ Substituindo na regra do quociente, temos

$$
k'(x) = \frac{f'(x)g(x) - g'(x)f(x)}{{(g(x))}^{2}} = \frac{10x\left( {4x + 3} \right) - 4(5x^{2})}{{(4x + 3)}^{2}}.
$$

Simplificando, obtemos

$$
k'(x) = \frac{20x^{2} + 30x}{{(4x + 3)}^{2}}.
$$

### Ponto de Verificação 3.17

Encontre a derivada de $h(x) = \frac{3x + 1}{4x - 3}.$

Agora é possível usar a regra do quociente para estender a regra da potência e encontrar derivadas de funções da forma $x^{k}$ em que $k$ é um inteiro negativo.

### Teorema 3.7

#### Regra da Potência Estendida

Se $k$ é um inteiro negativo, então

$$
\frac{d}{dx}\left( x^{k} \right) = kx^{k - 1}.
$$

#### Demonstração

Se $k$ é um inteiro negativo, podemos definir $n = \text{-}k,$ de modo que *n* é um inteiro positivo com $k = \text{-}n.$ Como, para cada inteiro positivo $n,x^{\text{-}n} = \frac{1}{x^{n}},$ podemos agora aplicar a regra do quociente definindo $f(x) = 1$ e $g(x) = x^{n}.$ Nesse caso, $f'(x) = 0$ e $g'(x) = nx^{n - 1}.$ Assim,

$$
\frac{d}{dx}\left( x^{\text{−}n} \right) = \frac{0\left( x^{n} \right) - 1\left( {nx^{n - 1}} \right)}{\left( x^{n} \right)^{2}}.
$$

Simplificando, vemos que

$$
\frac{d}{dx}\left( x^{\text{−}n} \right) = \frac{\text{−}nx^{n - 1}}{x^{2n}} = \text{−}nx^{{({n - 1})} - 2n} = \text{−}nx^{\text{−}n - 1}.
$$

Finalmente, observe que, como $k = \text{-}n,$ substituindo temos

$$
\frac{d}{dx}\left( x^{k} \right) = kx^{k - 1}.
$$

□

### Exemplo 3.26

#### Usando a Regra da Potência Estendida

Encontre $\frac{d}{dx}\left( x^{-4} \right).$

#### Solução

Aplicando a regra da potência estendida com $k = -4,$ obtemos

$$
\frac{d}{dx}\left( x^{-4} \right) = -4x^{-4 - 1} = -4x^{-5}.
$$

### Exemplo 3.27

#### Usando a Regra da Potência Estendida e a Regra do Múltiplo Constante

Use a regra da potência estendida e a regra do múltiplo constante para encontrar a derivada de $f(x) = \frac{6}{x^{2}}.$

#### Solução

Pode parecer tentador usar a regra do quociente para encontrar essa derivada, e certamente não seria incorreto fazê-lo. No entanto, é muito mais fácil diferenciar essa função reescrevendo-a primeiro como $f(x) = 6x^{-2}.$

$$
\begin{array}{clccl}
{f'(x)} & {= \frac{d}{dx}\left( \frac{6}{x^{2}} \right) = \frac{d}{dx}\left( {6x^{-2}} \right)} & & & {\text{Reescreva}\ \frac{6}{x^{2}}\ \text{como}\ 6x^{-2}.} \\
 & {= 6\frac{d}{dx}(x^{-2})} & & & \text{Aplique a regra do múltiplo constante.} \\
 & {= 6(-2x^{-3})} & & & {\text{Use a regra da potência estendida para diferenciar}\ x^{-2}.} \\
 & {= -12x^{-3}} & & & \text{Simplifique.}
\end{array}
$$

### Ponto de Verificação 3.18

Encontre a derivada de $g(x) = \frac{1}{x^{7}}$ usando a regra da potência estendida.

### Combinando as Regras de Diferenciação

Como vimos ao longo dos exemplos desta seção, raramente somos chamados a aplicar apenas uma regra de diferenciação para encontrar a derivada de uma função dada. Neste ponto, combinando as regras de diferenciação, podemos encontrar as derivadas de qualquer polinômio ou função racional. Mais adiante encontraremos combinações mais complexas de regras de diferenciação. Uma boa regra prática a usar ao aplicar várias regras é aplicá-las na ordem inversa daquela em que avaliaríamos a função.

### Exemplo 3.28

#### Combinando Regras de Diferenciação

Para $k(x) = 3h(x) + x^{2}g(x),$ encontre $k'(x).$

#### Solução

Encontrar essa derivada exige a regra da soma, a regra do múltiplo constante e a regra do produto.

$$
\begin{array}{clccc}
{k'(x)} & {= \frac{d}{dx}\left( {3h(x) + x^{2}g(x)} \right) = \frac{d}{dx}\left( {3h(x)} \right) + \frac{d}{dx}\left( {x^{2}g(x)} \right)} & & & \text{Aplique a regra da soma.} \\
 & {= 3\frac{d}{dx}\left( {h(x)} \right) + \left( {\frac{d}{dx}\left( x^{2} \right)g(x) + \frac{d}{dx}\left( {g(x)} \right)x^{2}} \right)} & & & \begin{array}{l}
\text{Aplique a regra do múltiplo constante para} \\
{\text{diferenciar}\ 3h(x)\ \text{e a regra do produto}} \\
{\text{para diferenciar}\ x^{2}g(x).}
\end{array} \\
 & {= 3h^{'}(x) + 2xg(x) + x^{2}g^{'}(x)} & & & 
\end{array}
$$

### Exemplo 3.29

#### Estendendo a Regra do Produto

Para $k(x) = f(x)g(x)h(x),$ expresse $k'(x)$ em termos de $f(x),g(x),h(x),$ e de suas derivadas.

#### Solução

Podemos pensar na função $k(x)$ como o produto da função $f(x)g(x)$ e da função $h(x).$ Isto é, $k(x) = \left( {f(x)g(x)} \right) \cdot h(x).$ Assim,

$$
\begin{array}{clccl}
{k'(x)} & {= \frac{d}{dx}\left( {f(x)g(x)} \right) \cdot h(x) + \frac{d}{dx}\left( {h(x)} \right) \cdot \left( {f(x)g(x)} \right)} & & & \begin{array}{l}
\text{Aplique a regra do produto ao produto} \\
{\text{de}\ f(x)g(x)\ \text{e}\ h(x).}
\end{array} \\
 & {= \left( {f'(x)g(x) + g'(x)f{(x))}h} \right.(x) + h'(x)f(x)g(x)} & & & {\text{Aplique a regra do produto a}\ f(x)g(x).} \\
 & {= f'(x)g(x)h(x) + f(x)g'(x)h(x) + f(x)g(x)h'\left( x\text{).} \right.} & & & \text{Simplifique.}
\end{array}
$$

### Exemplo 3.30

#### Combinando a Regra do Quociente e a Regra do Produto

Para $h(x) = \frac{2x^{3}k(x)}{3x + 2},$ encontre $h'(x).$

#### Solução

Este procedimento é típico para encontrar a derivada de uma função racional.

$$
\begin{matrix}
{h^{'}(x)} & {= \frac{\frac{d}{dx}\left( 2x^{3}k(x) \right) \cdot (3x + 2) - \frac{d}{dx}(3x + 2) \cdot \left( 2x^{3}k(x) \right)}{(3x + 2)^{2}}} & & & \text{Aplique a regra do quociente.} & \\
 & {= \frac{\left( 6x^{2}k(x) + k^{'}(x) \cdot 2x^{3} \right)(3x + 2) - 3\left( 2x^{3}k(x) \right)}{(3x + 2)^{2}}} & & & \begin{array}{l}
\text{Aplique a regra do produto para encontrar} \\
{\frac{d}{dx}\left( 2x^{3}k(x) \right).\ \text{Use}\ \frac{d}{dx}(3x + 2) = 3.}
\end{array} & \\
 & {= \frac{-6x^{3}k(x) + 18x^{3}k(x) + 12x^{2}k(x) + 6x^{4}k^{'}(x) + 4x^{3}k^{'}(x)}{(3x + 2)^{2}}} & & & \text{Simplifique.} & \\
 & {= \frac{12k(x)\left( {x^{3} + x^{2}} \right) + 2k'(x)\left( {3x^{4} + 2x^{3}} \right)}{\left( {3x + 2} \right)^{2}}} & & & & 
\end{matrix}
$$

### Ponto de Verificação 3.19

Encontre $\frac{d}{dx}\left( {3f(x) - 2g(x)} \right).$

### Exemplo 3.31

#### Determinando Onde uma Função Tem uma Reta Tangente Horizontal

Determine os valores de $x$ para os quais $f(x) = x^{3} - 7x^{2} + 8x + 1$ tem uma reta tangente horizontal.

#### Solução

Para encontrar os valores de $x$ para os quais $f(x)$ tem uma reta tangente horizontal, devemos resolver $f'(x) = 0.$ Como

$$
f'(x) = 3x^{2} - 14x + 8 = \left( {3x - 2} \right)\left( {x - 4} \right),
$$

devemos resolver $\left( {3x - 2} \right)\left( {x - 4} \right) = 0.$ Assim, vemos que a função tem retas tangentes horizontais em $x = \frac{2}{3}$ e $x = 4$ como mostra o gráfico a seguir.

![Esta função tem retas tangentes horizontais em *x* = 2/3 e *x* = 4.](/diagrams/calculus/3.19.png)

*Figura 3.19 Esta função tem retas tangentes horizontais em *x* = 2/3 e *x* = 4.*

### Exemplo 3.32

#### Encontrando uma Velocidade

A posição de um objeto em um eixo coordenado no instante $t$ é dada por $s(t) = \frac{t}{t^{2} + 1}.$ Qual é a velocidade inicial do objeto?

#### Solução

Como a velocidade inicial é $v(0) = s'(0),$ comece encontrando $s'(t)$ aplicando a regra do quociente:

$$
s'(t) = \frac{1\left( {t^{2} + 1} \right) - 2t(t)}{\left( {t^{2} + 1} \right)^{2}} = \frac{1 - t^{2}}{\left( {t^{2} + 1} \right)^{2}}.
$$

Após calcular, vemos que $v(0) = 1.$

### Ponto de Verificação 3.20

Encontre os valores de $x$ para os quais o gráfico de $f(x) = 4x^{2} - 3x + 2$ tem uma reta tangente paralela à reta $y = 2x + 3.$

### Projeto do Estudante

#### Arquibancadas de Fórmula 1

As corridas de carros de Fórmula 1 podem ser muito emocionantes de assistir e atraem muitos espectadores. Os projetistas de pistas de Fórmula 1 precisam garantir que haja espaço suficiente para arquibancadas ao redor da pista para acomodar esses espectadores. No entanto, corridas de carros podem ser perigosas, e as considerações de segurança são fundamentais. As arquibancadas devem ser colocadas onde os espectadores não estarão em perigo caso um piloto perca o controle do carro (Figura 3.20).

![A arquibancada ao lado de uma reta do circuito de Barcelona-Catalunha, localizada onde os espectadores não estão em perigo.](/diagrams/calculus/3.20.png)

*Figura 3.20 A arquibancada ao lado de uma reta do circuito de Barcelona-Catalunha, localizada onde os espectadores não estão em perigo.*

**********

A segurança é especialmente preocupante nas curvas. Se um piloto não reduzir a velocidade o suficiente antes de entrar na curva, o carro pode deslizar para fora da pista. Normalmente, isso resulta apenas em uma curva mais ampla, o que faz o piloto reduzir a velocidade. Mas se o piloto perder completamente o controle, o carro pode sair voando da pista, em uma trajetória tangente à curva da pista.

Suponha que você esteja projetando uma nova pista de Fórmula 1. Uma seção da pista pode ser modelada pela função $f(x) = x^{3} + 3x^{2} + x$ (Figura 3.21). O plano atual prevê a construção de arquibancadas ao longo da primeira reta e em torno de uma parte da primeira curva. Os planos preveem que o canto frontal da arquibancada esteja localizado no ponto $\left( {-1.9,2.8} \right).$ Queremos determinar se essa localização coloca os espectadores em perigo caso um piloto perca o controle do carro.

![(a) Uma seção da pista pode ser modelada pela função f(x) = x^3 + 3x^2 + x. (b) O canto frontal da arquibancada está localizado em (-1.9,2.8).](/diagrams/calculus/3.21.png)

*Figura 3.21 (a) Uma seção da pista pode ser modelada pela função $f(x) = x^{3} + 3x^{2} + x.$ (b) O canto frontal da arquibancada está localizado em $\left( {-1.9,2.8} \right).$*

1.  Físicos determinaram que os pilotos têm maior probabilidade de perder o controle de seus carros ao se aproximarem de uma curva, no ponto em que o coeficiente angular da reta tangente é 1. Encontre as coordenadas $\left( {x,y} \right)$ desse ponto próximo à curva.
2.  Encontre uma equação da reta tangente à curva nesse ponto.
3.  Para determinar se os espectadores estão em perigo nesse cenário, encontre a coordenada *x* do ponto em que a reta tangente cruza a reta $y = 2.8.$ Esse ponto está seguramente à direita da arquibancada? Ou os espectadores estão em perigo?
4.  E se um piloto perder o controle antes do que os físicos projetam? Suponha que um piloto perca o controle no ponto $\left( {-2.5,0.625} \right).$ Qual é o coeficiente angular da reta tangente nesse ponto?
5.  Se um piloto perder o controle como descrito no item 4, os espectadores estão seguros?
6.  Você deve prosseguir com o projeto atual da arquibancada, ou as arquibancadas devem ser movidas?
