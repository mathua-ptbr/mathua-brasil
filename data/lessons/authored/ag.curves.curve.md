# Curvas algébricas

Uma curva algébrica é uma variedade algébrica unidimensional. Seu estudo é a ponte entre a geometria algébrica e a teoria das superfícies de Riemann, com curvas suaves completas governadas por seu gênero e corpo de funções. Curvas planas fornecem exemplos concretos em que o grau determina o gênero aritmético, enquanto a normalização conecta modelos planos singulares a curvas projetivas suaves com o mesmo corpo de funções.

## Definições e hipóteses

Seja $k$ um corpo algebricamente fechado. Uma curva algébrica projetiva sobre $k$ é uma subvariedade fechada unidimensional $C\subset\mathbb{P}^n_k$. Ela é irredutível quando seu anel de coordenadas homogêneas é um domínio, e completa porque o espaço projetivo é completo. Uma curva projetiva plana é $C=V_h(F)$ para um polinômio homogêneo sem fatores quadrados $F\in k[x_0,x_1,x_2]$ de grau $d\ge1$.

**Definição.** O gênero de uma curva projetiva suave $C$ é $g=\dim_k H^0(C,\Omega^1_C)$, a dimensão do espaço das diferenciais holomorfas. Para uma curva plana suave $C=V_h(F)$ de grau $d$, o gênero é
$$g=\frac{(d-1)(d-2)}{2}.$$
Uma curva afim é a interseção de uma curva projetiva com uma carta afim; ela tem o mesmo corpo de funções, mas não possui pontos no infinito.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva plana projetiva irredutível suave de grau $d\ge1$ sobre um corpo algebricamente fechado. Então $C$ tem gênero $g=(d-1)(d-2)/2$, seu divisor canônico tem grau $2g-2=d(d-3)$ e, para qualquer reta $L\subset\mathbb{P}^2_k$ não contida em $C$, a interseção $C\cap L$ consiste em $d$ pontos contados com multiplicidade. Duas curvas planas projetivas suaves de graus $m$ e $n$ que se intersectam sem componente comum se intersectam em $mn$ pontos contados com multiplicidade.

**Esboço da demonstração.** A fórmula de adjunção para uma hipersuperfície suave $C$ de grau $d$ em $\mathbb{P}^2$ fornece $K_C=(K_{\mathbb{P}^2}+C)|_C=(-3+d)H|_C$, onde $H$ é a classe do hiperplano de grau um sobre uma reta. Assim, $\deg K_C=d(d-3)=2g-2$, o que resulta em $g=(d-1)(d-2)/2$. Como o grau do divisor canônico é igual a $2g-2$ e $C$ é suave, a definição fornece a fórmula do gênero. As interseções com uma reta decorrem do fato de que restringir o polinômio definidor de $C$ à reta fornece uma forma binária de grau $d$, cujas raízes sobre um corpo algebricamente fechado são contadas com multiplicidade. O teorema de Bézout decorre do cálculo do grau do resultante. Essa derivação relaciona grau, classe canônica e gênero em um único cálculo de divisores.

A suavidade é essencial: a adjunção exige que $C$ seja um divisor de Cartier suave, e curvas planas singulares podem ter gênero estritamente menor que o valor dado pela fórmula do gênero aritmético.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Uma cúbica plana suave $C=V_h(F)$ de grau 3 sobre $\mathbb{C}$ tem gênero
$$g=\frac{(3-1)(3-2)}{2}=\frac{2\cdot1}{2}=1.$$
O grau de seu divisor canônico é $2g-2=0$, e o grau da restrição da cúbica é 3 vezes a contagem de interseção com a reta. A cúbica de Fermat $F=x_0^3+x_1^3+x_2^3$ é suave porque suas derivadas parciais $3x_i^2$ se anulam simultaneamente apenas na origem, que não é um ponto projetivo, desde que a característica não seja 3. Ela tem gênero um e é uma curva elíptica uma vez escolhido um ponto racional como origem.

**Contraexemplo.** A cúbica plana singular $C=V_h(y^2z-x^3)$ tem o valor da fórmula do gênero aritmético $(3-1)(3-2)/2=1$, mas sua normalização é $\mathbb{P}^1$, de gênero 0. A fórmula se aplica apenas a curvas planas suaves, ou ao gênero aritmético do modelo singular. Aqui a cúspide em $[0:0:1]$ reduz o gênero geométrico em uma unidade, de modo que usar a fórmula do grau plano sem verificar a suavidade reporta o gênero errado.

**Erro comum.** Os estudantes frequentemente tratam a parte afim de uma curva plana como a curva inteira e esquecem os pontos no infinito. A curva afim $y^2=x^3-x$ perde seu ponto no infinito. Homogeneizando com coordenadas $[z:x:y]$, obtém-se $y^2z=x^3-xz^2$; fazendo $z=0$, obtém-se $x=0$, logo $[0:0:1]$ é o único ponto no infinito. O fecho projetivo é necessário antes de aplicar Bézout e as fórmulas de gênero.

## Conceitos relacionados

Esta aula se baseia em variedades projetivas, dimensão e singularidades. Ela conduz a valorações, divisores, gênero, Riemann-Roch e curvas elípticas, todos centrais para a teoria das curvas.
