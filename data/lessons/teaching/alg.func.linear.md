> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Definição Técnica de Função

Na Seção , discutimos uma compreensão conceitual de funções e a Definição . Nesta seção, começaremos com uma definição mais técnica do que é uma função, consistente com as ideias da Seção .

## Definindo Formalmente uma Função

**Definição**

Função (Definição Técnica)

Uma *função* é uma coleção de pares ordenados $(x,y)$ tal que qualquer valor particular de $x$ está associado a no máximo um valor de $y$.

Como essa definição é consistente com a Definição informal , que descreve uma função como um *processo*? Bem, se você tem uma coleção de pares ordenados $(x,y)$, pode optar por ver o número da esquerda como uma entrada e o valor da direita como a saída. Se o nome da função é $f$ e você quer encontrar $f(x)$ para um número particular $x$, procure na coleção de pares ordenados para ver se $x$ aparece entre as primeiras coordenadas. Se aparecer, então $f(x)$ é o valor (único) de $y$ com o qual ele foi associado. Se não aparecer, então esse $x$ simplesmente não está no domínio de $f$, porque você não tem como determinar qual seria $f(x)$.

**Exemplo**

Usando a Definição , uma função $f$ poderia ser dada por $\{(1,4), (2,3), (5,3), (6,1)\}$.

1. Qual é o valor de $f(1)?$ Como o par ordenado $(1,4)$ aparece na coleção de pares ordenados, $f(1)=4$.
2. Qual é o valor de $f(2)?$ Como o par ordenado $(2,3)$ aparece na coleção de pares ordenados, $f(2)=3$.
3. Qual é o valor de $f(3)?$ Nenhum dos pares ordenados da coleção começa com 3, então $f(3)$ é indefinido, e diríamos que 3 não está no domínio de $f$.

**Exemplo**

Uma Função Dada como uma Tabela

Considere a função $g$ expressa pela Figura . Como isso é "uma coleção de pares ordenados?" Com tabelas, a conexão é mais facilmente perceptível. Associe cada valor de $x$ com seu valor de $y$.

Neste caso, podemos ver esta função como:

$$
 \left\{(12,0{,}16), (15,3{,}2), (18,3{,}2), (21,1{,}4), (24,0{,}98)\right\} 
$$

.

**Exemplo**

Uma Função Dada como uma Fórmula

Considere a função $h$ expressa pela fórmula $h(x)=x^2$. Como isso é "uma coleção de pares ordenados?"

Desta vez, a coleção é *muito grande*. Imagine um valor de $x$, como $x=2$. Podemos calcular que $f(2)=2^2=4$. Então a entrada 2 se associa à saída 4 e o par ordenado $(2,4)$ faz parte da coleção.

Você poderia passar para *qualquer* valor de $x$, como, digamos, $x=2{,}1$. Podemos calcular que $f(2{,}1)=2{,}1^2=4{,}41$. Então a entrada 2.1 se associa à saída 4.41 e o par ordenado $(2{,}1,4{,}41)$ faz parte da coleção.

A coleção é tão grande que não podemos literalmente listar todos os pares ordenados como foi feito no Exemplo e no Exemplo . Temos apenas que imaginar essa coleção gigante de pares ordenados. E, se ajudar a conceituar, sabemos que os pares ordenados $(2,4)$ e $(2{,}1,4{,}41)$ estão incluídos.

**Exemplo**

Uma Função Dada como um Gráfico

Considere as funções $p$ e $q$ expressas na Figura e na Figura . Como cada uma delas é "uma coleção de pares ordenados?"

Na Figura , vemos que $p(1)=4$, $p(2)=3$, $p(5)=3$ e $p(6)=1$. O gráfico *é literalmente* a coleção

$$
 \left\{(1,4), (2,3), (5,3), (6,1)\right\} 
$$

.

Na Figura , podemos ver alguns valores de função que são números inteiros, como $q(0)=0$ e $q(1)=2$. Mas a curva inteira tem infinitos pontos e nunca conseguiríamos listá-los todos. Temos apenas que imaginar a coleção gigante de pares ordenados. E, se ajudar a conceituar, sabemos que os pares ordenados $(0,0)$ e $(1,2)$ estão incluídos.

**Exercício**

## Identificando o que *Não* é uma Função

Só porque você tem um conjunto de pares ordenados, uma tabela, um gráfico ou uma equação, isso não significa necessariamente que você tem uma função. Conceitualmente, o que você tiver precisa fornecer saídas consistentes se você fornecer a mesma entrada. Mais tecnicamente, o conjunto de pares ordenados não pode ter dois pares ordenados que tenham o mesmo valor de $x$, mas valores de $y$ diferentes.

**Exemplo**

Considere cada conjunto de pares ordenados. Ele define uma função?

1. $\left\{\left(5,9\right),\left(3,2\right),\left(\frac{1}{2},0{,}6\right),\left(5,1\right)\right\}$
2. $\left\{\left(-5,12\right),\left(3,7\right),\left(\sqrt{2},1\right),\left(-0{,}9,4\right)\right\}$
3. $\left\{\left(5,9\right),\left(3,9\right),\left(4{,}2,\sqrt{2}\right),\left(\frac{4}{3},\frac{1}{2}\right)\right\}$
4. $\left\{\left(5,9\right),\left(0{,}7,2\right),\left(\sqrt{25},3\right),\left(\frac{2}{3},\frac{3}{2}\right)\right\}$

1) Este conjunto de pares ordenados *não* é uma função. O problema é que ele tem tanto $(5,9)$ quanto $(5,1)$. Ele usa o mesmo valor de $x$ associado a dois valores de $y$ diferentes. Não temos uma maneira clara de transformar a entrada 5 em uma saída.
2) Este conjunto de pares ordenados *é* uma função. É uma coleção de pares ordenados, e os valores de $x$ nunca se repetem.
3) Este conjunto de pares ordenados *é* uma função. É uma coleção de pares ordenados, e os valores de $x$ nunca se repetem. Você pode notar que o valor de *saída* 9 aparece duas vezes, mas isso não importa. Isso apenas nos diz que a função transforma 5 em 9 e também transforma 3 em 9.
4) Este conjunto de pares ordenados *não* é uma função, mas é um pouco complicado. Um dos pares ordenados usa $\sqrt{25}$ como valor de entrada. Mas isso é o mesmo que 5, que também é usado como valor de entrada.

Agora que entendemos como alguns conjuntos de pares ordenados podem não ser funções, e quanto a tabelas, gráficos e equações? Se recebermos uma dessas coisas, podemos dizer se ela nos dá ou não uma função?

**Exercício**

Esta Tabela Define uma Função?

**Exemplo**

Este Gráfico Define uma Função?

Qual destes gráficos faz de $y$ uma função de $x$?

O gráfico da Figura *não* faz de $y$ uma função de $x$. Dois pares ordenados nesse gráfico são $(-3,1)$ e $(-3,-2)$, então um valor de entrada é usado duas vezes com valores de saída diferentes.

O gráfico da Figura *não* faz de $y$ uma função de $x$. Há muitos pares ordenados com o mesmo valor de entrada, mas valores de saída diferentes. Por exemplo, $(2,-2)$ e $(2,4)$.

O gráfico da Figura *faz* de $y$ uma função de $x$. Parece que, não importa qual valor de $x$ você escolha no eixo $x$, há exatamente um valor de $y$ associado a ele no gráfico.

O gráfico da Figura *faz* de $y$ uma função de $x$, mas devemos discutir. Os pontos vazados na reta indicam que a reta vai até esse ponto, mas nunca o alcança. Dizemos que há um "buraco" no gráfico nesses lugares. Para dois desses buracos, há um par ordenado separado imediatamente acima ou abaixo do buraco. O gráfico tem o par ordenado $(-4,4)$. Ele *também* tem pares ordenados como $(\text{muito próximo de }{-4},\text{muito próximo de }0)$, mas não tem $(-4,0)$. No geral, não há valor de $x$ que seja usado duas vezes com valores de $y$ diferentes, então este gráfico faz de $y$ uma função de $x$

O gráfico da Figura *não* faz de $y$ uma função de $x$. Há muitos pares ordenados com o mesmo valor de entrada, mas valores de saída diferentes. Por exemplo, $(0,1)$, $(0,3)$, $(0,-1)$, $(0,5)$ e $(0,-6)$ todos usam $x=0$.

O gráfico da Figura *não* faz de $y$ uma função de $x$. Há muitos pares ordenados com o mesmo valor de entrada, mas valores de saída diferentes. Por exemplo, em $x=2$, há tanto um valor de $y$ positivo quanto um negativo associados. É difícil dizer exatamente quais são esses valores de $y$, mas não precisamos.

Este último conjunto de exemplos pode revelar algo para você. Por exemplo, na Figura , o problema é que há lugares no gráfico com o mesmo valor de $x$, mas valores de $y$ diferentes. Visualmente, o que isso significa é que há lugares no gráfico que estão diretamente acima/abaixo um do outro. Pensar sobre isso leva a um rápido "teste" visual para determinar se um gráfico dá $y$ como uma função de $x$.

**Fato**

Teste da Reta Vertical

Dado um gráfico no plano $xy$, se uma reta vertical o tocar em mais de um lugar, o gráfico *não* dá $y$ como uma função de $x$. Se as retas verticais tocarem o gráfico apenas uma vez ou nunca, então o gráfico *dá* $y$ como uma função de $x$.

**Exemplo**

Em cada gráfico do Exemplo , podemos aplicar o   .

*Uma reta vertical tocando o gráfico duas vezes faz com que este gráfico não dê $y$ como uma função de $x$.*

*Uma reta vertical tocando o gráfico duas vezes faz com que este gráfico não dê $y$ como uma função de $x$.*

*Todas as retas verticais tocam o gráfico apenas uma vez, então este gráfico dá $y$ como uma função de $x$.*

*Todas as retas verticais tocam o gráfico apenas uma vez, ou não o tocam, então este gráfico dá $y$ como uma função de $x$.*

*Uma reta vertical tocando o gráfico mais de uma vez faz com que este gráfico não dê $y$ como uma função de $x$.*

*Uma reta vertical tocando o gráfico mais de uma vez faz com que este gráfico não dê $y$ como uma função de $x$.*

Por fim, chegamos às equações. Certas equações com variáveis $x$ e $y$ claramente fazem de $y$ uma função de $x$. Por exemplo, $y=x^2+1$ diz que, se você tem um valor de $x$, tudo o que você precisa fazer é substituí-lo nessa equação e você terá determinado um valor de saída $y$. Você poderia então nomear a função $f$ e dar uma fórmula para ela: $f(x)=x^2+1$.

Com outras equações, pode não estar imediatamente claro se elas fazem ou não de $y$ uma função de $x$.

**Exemplo**

Cada uma destas equações faz de $y$ uma função de $x$?

1. $2x+3y=5$
2. $y=\pm\sqrt{x+4}$
3. $x^2+y^2=9$

1) A equação $2x+3y=5$*faz* de $y$ uma função de $x$. Aqui estão três explicações possíveis.
   1. Você reconhece que o gráfico desta equação seria uma reta não vertical e, portanto, passaria no   .
   2. Imagine que você tem um valor específico para $x$ e o substitui em $2x+3y=5$. Você conseguirá usar álgebra para resolver em relação a $y$? Tudo o que você precisará é simplificar, subtrair de ambos os lados e dividir em ambos os lados, então você conseguirá determinar $y$.
   3. Você consegue simplesmente isolar $y$ em termos de $x$? Sim, alguns passos de álgebra podem transformar $2x+3y=5$ em $y=\frac{5-2x}{3}$. Agora você tem uma fórmula explícita para $y$ em termos de $x$, então $y$ é uma função de $x$.
2) A equação $y=\pm\sqrt{x+4}$ *não* faz de $y$ uma função de $x$. Só o fato de haver o $\pm$ (mais *ou* menos) na equação já lhe diz que, para quase qualquer valor válido de $x$, haveria *dois* valores de $y$ associados.
3) A equação $x^2+y^2=9$ *não* faz de $y$ uma função de $x$. Aqui estão três explicações possíveis.
   1. Imagine que você tem um valor específico para $x$ e o substitui em $x^2+y^2=9$. Você conseguirá usar álgebra para resolver em relação a $y$? Por exemplo, se você substituir $x=1$, então você tem $1+y^2=9$, que simplifica para $y^2=8$. Você consegue realmente determinar o que é $y$? Não, porque poderia ser $\sqrt{8}$ ou poderia ser $-\sqrt{8}$. Então esta equação não lhe fornece uma maneira de transformar valores de $x$ em valores de $y$.
   2. Você consegue simplesmente isolar $y$ em termos de $x$? Você pode começar e usar álgebra para converter $x^2+y^2=9$ em $y^2=9-x^2$. Mas e agora? O melhor que você pode fazer é reconhecer que $y$ é ou a raiz quadrada positiva ou a negativa de $9 - x^2$. Você poderia escrever $y=\pm\sqrt{9-x^2}$. Mas agora, para quase qualquer valor válido de $x$, há *dois* valores de $y$ associados.
   3. Você reconhece que o gráfico desta equação seria um círculo de raio 3 e, portanto, não passaria no   .

**Exercício**

##

**Exercício**

Suponha que você tenha uma "relação". Ou seja, um conjunto de pares ordenados, uma tabela de valores de $x$ e $y$, um gráfico ou uma equação em $x$ e $y$. Qual é a única coisa que poderia acontecer que faria a relação *não* ser uma função?

**Exercício**

Explique como usar o teste da reta vertical.

##
