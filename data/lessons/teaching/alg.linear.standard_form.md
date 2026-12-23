> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Forma geral

Vimos que uma relação linear pode ser expressa por uma equação na forma reduzida ou na forma ponto-inclinação. Há uma terceira forma que você pode usar para escrever equações de retas. Ela é conhecida como "forma geral".

## Definição de forma geral

Imagine que você está arrecadando doações para pagar um procedimento médico de $$\$10.000$$ que você não pode pagar. Simplificando um pouco a matemática, suponha que existam apenas dois tipos de doadores no mundo: os que doarão $$\$20$$ e os que doarão $$\$100$$. Quantos de cada tipo, ou que combinação, você precisa para atingir a meta de arrecadação? Isto é, se $x$ pessoas doarem $$\$20$$ e $y$ pessoas doarem $$\$100$$, quais números $x$ e $y$ poderiam ser para atingir sua meta? Os doadores do primeiro tipo doaram, coletivamente, $20x$ dólares, e os doadores do segundo tipo doaram, coletivamente, $100y$.

Para atingir $$\$10.000$$, no total você precisaria ter

$$
 20x+100y=10000 
$$

Este é um exemplo de equação de reta na *forma geral*.

**Definição**

Forma geral

É sempre possível escrever uma equação de uma reta na forma

$$
 Ax+By=C 
$$

em que $A$, $B$ e $C$ são três números (cada um deles pode ser 0, embora pelo menos um entre $A$ e $B$ deva ser diferente de zero). Essa forma de equação de reta é chamada de *forma geral*. No contexto de uma aplicação, o significado de $A$, $B$ e $C$ depende desse contexto. Essa equação é chamada de forma "geral" talvez porque *qualquer* reta pode ser escrita assim, até mesmo retas verticais, que não têm coeficiente angular e, portanto, não podem ser escritas usando a forma reduzida ou a forma ponto-inclinação.

**Exercício**

Voltando ao exemplo das doações para o procedimento médico, vamos examinar a equação

$$
 20x+100y=10000 
$$

. Que unidades estão associadas a cada parte dessa equação? O 10000 está em dólares. Tanto $x$ quanto $y$ são números de pessoas. Tanto o 20 quanto o 100 estão em dólares por pessoa. Assim, os termos $20x$ e $100y$ estão, em última análise, em dólares. Observe como ambos os lados da equação estão em dólares.

Qual é o coeficiente angular da relação linear? Ele não é imediatamente visível, pois $m$ não faz parte da equação na forma geral. Mas podemos usar álgebra para isolar $y$:

$$
\begin{aligned}20x+100y&=10000 \\ 100y&=\highlight{-20x}+10000 \\ y&=\divideunder{-20x+10000}{100} \\ y&=\frac{-20x}{100}+\frac{10000}{100} \\ y&=-\frac{1}{5}x+100\end{aligned}
$$

. E vemos que o coeficiente angular é $-\frac{1}{5}$.

Quais unidades estão nesse coeficiente angular? Como sempre, as unidades do coeficiente angular são $\frac{\text{unidade de }y}{\text{unidade de }x}$. Neste caso, isso é $\frac{\text{pessoa}}{\text{pessoa}}$, o que soa um pouco estranho, mas esse coeficiente angular de $-\frac{1}{5}\frac{\text{pessoa}}{\text{pessoa}}$ está dizendo que, para cada 5 *pessoas* a mais que doarem $$\$20$$, você precisa de 1 *pessoa* a menos doando $$\$100$$ para ainda atingir sua meta.

Qual é a interseção com o eixo $y$? Como já convertemos a equação para a forma reduzida, podemos ver que ela está em $(0,100)$. Isso nos diz que, se 0 pessoas doarem $$\$20$$, então você precisará de 100 pessoas doando $$\$100$$ para atingir a meta.

Como é o gráfico dessa reta? Já convertemos para a forma reduzida, e poderíamos usar isso para fazer o gráfico. Mas, quando recebemos uma reta na forma geral, há outra abordagem que pode ser preferível. Voltando a

$$
 20x+100y=10000 
$$

, vamos calcular a interseção com o eixo $y$ e a interseção com o eixo $x$ do zero. Lembre-se de que esses são *pontos* em que a reta cruza o eixo $y$ e o eixo $x$. Estar no eixo $y$ significa que $x=0$, e estar no eixo $x$ significa que $y=0$. Todos esses "0"s tornam a álgebra resultante fácil de terminar:

$$
\begin{aligned}20x+100y&=10000&20x+100y&=10000 \\ 20(\substitute{0})+100y&=10000&20x+100(\substitute{0})&=10000 \\ 100y&=10000&20x&=10000 \\ y&=\divideunder{10000}{100}& x&=\divideunder{10000}{20} \\ y&=100& x&=500\end{aligned}
$$

Assim, temos uma interseção com o eixo $y$ em $(0,100)$ e uma interseção com o eixo $x$ em $(500,0)$. Se marcarmos esses pontos, conseguimos destacar pontos especialmente relevantes dado o contexto, e então traçar uma reta entre eles nos dá a figura.

## A importância das interseções com os eixos $x$ e $y$

Com uma relação linear (e também com outros tipos de equações), frequentemente nos interessamos pela interseção com o eixo $x$ e pela interseção com o eixo $y$ porque elas têm significado especial no contexto. Por exemplo, na figura, a interseção com o eixo $x$ implica que, se *ninguém* doar $$\$100$$, você precisa de 500 pessoas doando $$\$20$$ para chegar a $$\$10.000$$. E a interseção com o eixo $y$ implica que, se *ninguém* doar $$\$20$$, você precisa de 100 pessoas doando $$\$100$$. Vejamos outro exemplo.

**Exemplo**

James é dono de um restaurante que usa cerca de 14,5 kg de farinha todos os dias. Ele acabou de comprar 544 kg de farinha. Modele a quantidade de farinha que resta $x$ dias depois com uma equação linear e interprete o significado de sua interseção com o eixo $x$ e de sua interseção com o eixo $y$.

Como a taxa de variação é constante ($-14,5$ kg por dia), e conhecemos o valor inicial, podemos modelar a quantidade de farinha no restaurante com uma equação na forma reduzida:

$$
 y=-14,5x+544 
$$

em que $x$ representa o número de dias passados desde a compra inicial, e $y$ representa a quantidade de farinha restante (em kg).

A interseção de uma reta com o eixo $x$ está sobre o eixo $x$, então seu valor de $y$ deve ser 0. Para encontrar a interseção dessa reta com o eixo $x$, substituímos $y$ por 0 e resolvemos para $x$:

$$
\begin{aligned}y&=-14,5x+544 \\ \substitute{0}&=-14,5x+544 \\ \highlight{-544}&=-14,5x \\ \divideunder{-544}{-14,5}&=x \\ 37,5&=x\end{aligned}
$$

Assim, a interseção da reta com o eixo $x$ está em $(37,5;0)$. No contexto, isso significa que a farinha duraria 37,5 dias.

A interseção de uma reta com o eixo $y$ está sobre o eixo $y$, então seu valor de $x$ deve ser 0. Essa equação de reta já está na forma reduzida, então simplesmente reconhecemos que sua interseção com o eixo $y$ está em $(0,544)$. Em geral, porém, substituiríamos $x$ por 0, e teríamos:

$$
\begin{aligned}y&=-14,5x+544 \\ y&=-14,5(\substitute{0})+544 \\ y&=544\end{aligned}
$$

Então sim, a interseção da reta com o eixo $y$ está em $(0,544)$. Isso significa que, quando a farinha foi comprada, havia 544 kg dela. Em outras palavras, a interseção com o eixo $y$ nos diz uma das informações originais: no início, James comprou 544 kg de farinha.

O importante é que ambas as interseções têm significado relevante no contexto do exemplo. Uma era a quantidade inicial de farinha, e a outra era quanto tempo levaria até que a farinha acabasse.

Se uma reta está na forma geral, pode ser mais fácil fazer seu gráfico usando suas duas interseções.

**Exemplo**

Faça o gráfico de $2x-3y=-6$ usando suas interseções. E depois use as interseções para calcular o coeficiente angular da reta.

Para fazer o gráfico de uma reta por sua interseção com o eixo $x$ e sua interseção com o eixo $y$, pode ajudar primeiro montar uma tabela como na figura:

*Interseções de $2x-3y=-6$*

Uma tabela como essa pode ajudar você a se manter focado na busca por *dois* pontos. Para encontrar uma interseção com o eixo $x$, $y$ deve ser 0. É por isso que colocamos 0 na célula do valor de $y$ da linha da interseção com o eixo $x$. De modo semelhante, a interseção de uma reta com o eixo $y$ tem $x=0$, e colocamos 0 na célula do valor de $x$ da linha da interseção com o eixo $y$.

Em seguida, calculamos a interseção da reta com o eixo $x$ substituindo $y=0$ na equação

$$
\begin{aligned}2x-3y&=-6 \\ 2x-3(\substitute{0})&=-6 \\ 2x&=-6 \\ x&=-3\end{aligned}
$$

Assim, a interseção da reta com o eixo $x$ é $(-3,0)$.

De modo semelhante, substituímos $x=0$ na equação para calcular a interseção com o eixo $y$:

$$
\begin{aligned}2x-3y&=-6 \\ 2(\substitute{0})-3y&=-6 \\ -3y&=-6 \\ y&=2\end{aligned}
$$

Assim, a interseção da reta com o eixo $y$ é $(0,2)$.

*Interseções de $2x-3y=-6$*

Com as coordenadas das duas interseções, podemos fazer o gráfico da reta:
Há um triângulo de inclinação da interseção com o eixo $x$ até a origem e até a interseção com o eixo $y$. Ele nos diz que o coeficiente angular é

$$
 m=\frac{\Delta y}{\Delta x}=\frac{2}{3} 
$$

.

Esse último exemplo se generaliza em um fato que vale a pena observar.

**Fato**

Se a interseção de uma reta com o eixo $x$ está em $(r,0)$ e sua interseção com o eixo $y$ está em $(0,b)$, então o coeficiente angular da reta é $-\frac{b}{r}$. (A menos que a reta passe pela origem, caso em que tanto $r$ quanto $b$ são iguais a 0, e então essa fração é indefinida. E o coeficiente angular da reta poderia ser qualquer valor.)

**Exercício**

Qual é sua interseção com o eixo $x$?

Solução

Qual é sua interseção com o eixo $y$?

Solução

Qual é seu coeficiente angular?

Solução

**Exercício**

## Transformando entre a forma geral e a forma reduzida

Às vezes uma equação linear aparece na forma geral, mas seria útil ver essa equação na forma reduzida. Ou talvez o contrário.

**Exemplo**

Mude $2x-3y=-6$ para a forma reduzida e depois faça seu gráfico. (Esta é a mesma equação do exemplo).

Como uma reta na forma reduzida se parece com $y=\ldots$, vamos isolar $y$:

$$
\begin{aligned}2x-3y&=-6 \\ -3y&=-6\subtractright{2x} \\ -3y&=-2x-6 \\ y&=\divideunder{-2x-6}{-3} \\ y&=\frac{-2x}{-3}-\frac{6}{-3} \\ y&=\frac{2}{3}x+2\end{aligned}
$$

Na terceira linha, escrevemos $-2x-6$ no lado direito, em vez de $-6-2x$. A única razão para fazermos isso é que estamos indo em direção à forma reduzida, em que o termo com $x$ é tradicionalmente escrito primeiro.

Agora podemos ver que o coeficiente angular é $\frac{2}{3}$ e a interseção com o eixo $y$ está em $(0,2)$. Com esses elementos encontrados, podemos fazer o gráfico da reta usando triângulos de inclinação.

Compare este método de gráfico com o método de gráfico por interseções do exemplo. Temos mais pontos neste gráfico, assim podemos fazer o gráfico da reta com mais precisão.

*Gráfico de $2x-3y=-6 $ com triângulos de inclinação*

**Exemplo**

Faça o gráfico de $2x-3y=0$.

Primeiro, tentaremos (e falharemos) fazer o gráfico dessa reta usando suas interseções com os eixos $x$ e $y$.

Tentando encontrar a interseção com o eixo $x$:

$$
\begin{aligned}2x-3y&=0 \\ 2x-3(\substitute{0})&=0 \\ 2x&=0 \\ x&=0\end{aligned}
$$

Assim, a interseção da reta com o eixo $x$ está em $(0,0)$, na origem. Hmm, a origem *também* está no eixo $y$. Então também encontramos a interseção com o eixo $y$, mesmo que esse não fosse o objetivo imediato.

Como as duas interseções são o mesmo ponto, não há como usar apenas as interseções para fazer o gráfico dessa reta. Então o que pode ser feito?

Uma opção é converter a equação da reta para a forma reduzida:

$$
\begin{aligned}2x-3y&=0 \\ -3y&=0\subtractright{2x} \\ -3y&=-2x \\ y&=\divideunder{-2x}{-3} \\ y&=\frac{2}{3}x\end{aligned}
$$

Assim, o coeficiente angular da reta é $\frac{2}{3}$, e podemos fazer o gráfico da reta usando triângulos de inclinação e a interseção em $(0,0)$, como na figura.

*Gráfico de $2x-3y=0 $ com triângulos de inclinação*

Se $C=0$ em uma equação na forma geral, é conveniente fazer seu gráfico convertendo primeiro a equação para a forma reduzida.

**Exemplo**

Escreva a equação $y=\frac{2}{3}x+2$ na forma geral.

Depois de subtrair $\frac{2}{3}x$ em ambos os lados da equação, temos

$$
 -\frac{2}{3}x+y=2 
$$

Tecnicamente, essa equação já está na forma geral $Ax+By=C$. No entanto, você pode preferir terminar com uma equação que não tenha frações, então poderia multiplicar cada lado por 3:

$$
\begin{aligned}\multiplyleft{3}\left(-\frac{2}{3}x+y\right)&=\multiplyleft{3}2 \\ -2x+3y&=6\end{aligned}
$$

##

**Exercício**

Que tipo de reta tem uma equação na forma geral, mas não pode ser escrita na forma reduzida ou na forma ponto-inclinação?

**Exercício**

Quais são algumas razões pelas quais você poderia querer encontrar as interseções de uma reta com os eixos $x$ e $y$?

**Exercício**

O que não é imediatamente aparente na forma geral, mas *é* imediatamente aparente na forma reduzida e na forma ponto-inclinação?

##
