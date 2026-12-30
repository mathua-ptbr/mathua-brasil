# Coleções balanceadas e o teorema de Bondareva-Shapley

O teorema de Bondareva-Shapley caracteriza quando um jogo cooperativo tem núcleo não vazio por meio de coleções balanceadas de coalizões. Uma coleção balanceada atribui pesos não negativos às coalizões de modo que cada jogador seja coberto exatamente uma vez. O teorema conecta a não vacuidade do núcleo a uma família de desigualdades lineares, tornando o núcleo tratável pela dualidade da programação linear.

## Coleções balanceadas e somas ponderadas

Uma coleção $\mathcal{B}$ de coalizões com pesos $w_S\ge0$ é balanceada se, para cada jogador $i$,
$$\sum_{S\ni i}w_S=1.$$
A condição de núcleo de Bondareva-Shapley exige $\sum_{S\in\mathcal{B}}w_Sv(S)\le v(N)$ para toda coleção balanceada. Para a coleção que atribui peso $1/2$ a cada um dos três pares em um jogo de três jogadores com valor de par $p$, a soma ponderada é
$$\tfrac12 p+\tfrac12 p+\tfrac12 p=\frac{3p}{2}.$$
Por exemplo, com $p=20$, a soma ponderada é 30.

## Excedente do núcleo e a desigualdade balanceada

Para a coleção balanceada dos três pares e valor da grande coalizão $V$, a desigualdade de Bondareva-Shapley se escreve $3p/2\le V$. O excedente
$$V-\frac{3p}{2}$$
mede quanto de folga a grande coalizão tem acima da soma ponderada balanceada. Por exemplo, com $p=40$ e $V=80$, a soma ponderada dos pares é 60, deixando excedente 20. Um excedente não negativo significa que essa desigualdade balanceada em particular não obstrui a existência de uma alocação no núcleo.

## Déficit e valor mínimo da grande coalizão

Se a desigualdade balanceada falha, o déficit é
$$\max\left(0,\ \frac{3p}{2}-V\right).$$
Este é o menor aumento no valor da grande coalizão necessário para que a desigualdade balanceada dos três pares valha. Por exemplo, com $p=50$ e $V=60$, a soma ponderada dos pares é $75>60$, então o déficit é $75-60=15$; elevar $V$ até 75 restaura a desigualdade. Quando $V$ já é pelo menos $3p/2$, o déficit é zero.

## Definição

Uma coleção $\mathcal{B}\subseteq2^N\setminus\{\varnothing\}$ com pesos $w_S\ge0$ para $S\in\mathcal{B}$ é balanceada se $\sum_{S\ni i}w_S=1$ para cada jogador $i\in N$. Um jogo $v$ tem núcleo não vazio se e somente se, para toda coleção balanceada,
$$\sum_{S\in\mathcal{B}}w_Sv(S)\le v(N).$$
Este é o teorema de Bondareva-Shapley, que decorre do teorema minimax ou da dualidade da programação linear aplicada às restrições do núcleo.

## Dedução

O núcleo exige $x(N)=v(N)$ e $x(S)\ge v(S)$ para todo $S$. Multiplique cada desigualdade de coalizão por $w_S\ge0$ e some. O lado esquerdo se torna
$$\sum_{S}w_S x(S)=\sum_{i\in N}x_i\sum_{S\ni i}w_S=\sum_{i\in N}x_ix_i=x(N)=v(N)$$
pelo balanceamento, de modo que a necessidade de $\sum_Sw_Sv(S)\le v(N)$ é imediata. A suficiência decorre do dual do problema de programação linear que minimiza $x(N)-v(N)$ sujeito às restrições de coalizão; uma coleção balanceada com uma desigualdade violada fornece um certificado dual de inviabilidade, enquanto a ausência de qualquer violação produz uma alocação viável no núcleo. Para a coleção dos três pares, cada jogador pertence a dois pares de peso $1/2$, então o balanceamento vale e a soma ponderada é $3p/2$.

## Exemplo resolvido

Em um jogo simétrico de três jogadores, cada par tem valor $p=30$ e a grande coalizão tem valor $V=50$. A coleção balanceada com peso $1/2$ em cada par tem soma ponderada $(3/2)(30)=45\le50$, então essa desigualdade é satisfeita. Uma segunda coleção balanceada com peso 1 na grande coalizão dá $V\le V$, o que sempre vale. Como $V=50\ge45$, a obstrução balanceada óbvia está ausente e o núcleo contém alocações como a divisão igualitária $(50/3,50/3,50/3)$, desde que os demais valores de coalizão satisfaçam suas restrições.

## Contraexemplo

Se $V=40$ com valor de par $p=30$, a soma ponderada é $45>40$ e a desigualdade balanceada falha. Escrevendo $x(N)=40$, se cada par exigisse pelo menos 30, somar as três desigualdades dos pares daria $2x(N)=80\ge90$, uma contradição. Logo, não existe alocação no núcleo. Essa testemunha mostra como uma coleção balanceada pode certificar a vacuidade do núcleo sem enumerar todos os vetores de pagamento.

### Erro comum

Os estudantes às vezes confundem os pesos de uma coleção balanceada com uma distribuição de probabilidade sobre as coalizões, ou exigem que os pesos somem um ao longo das coalizões. O balanceamento é uma condição sobre o peso total de cada jogador, e para a coleção dos três pares os pesos somam $3/2$ mesmo que a cobertura de cada jogador seja exatamente um.

## Conceitos relacionados

Esta aula se apoia em Imputações e o núcleo de um jogo coalicional e Dualidade forte.
