# Homogeneização e desomogeneização

A homogeneização transforma um polinômio afim em um polinômio homogêneo em uma variável extra, de modo que ele desça ao espaço projetivo. A desomogeneização fixa essa variável extra de volta em um e recupera a carta afim. As duas operações são inversas a menos de uma potência da variável de homogeneização, e os pontos adicionados no infinito registram a parte homogênea dominante do polinômio original, que determina o comportamento do fecho projetivo.

## Definições e hipóteses

Seja $f\in k[x_1,\dots,x_n]$ com grau total $d$. Introduza a variável de homogeneização $x_0$ e defina
$$f^h(x_0,x_1,\dots,x_n)=x_0^d\,f\!\left(\frac{x_1}{x_0},\dots,\frac{x_n}{x_0}\right),$$
que é um polinômio homogêneo de grau $d$ em $x_0,\dots,x_n$. Reciprocamente, para um polinômio homogêneo $F$ de grau $d$, a desomogeneização em relação a $x_0$ é $F(1,x_1,\dots,x_n)$.

**Definição.** Um polinômio homogêneo $F$ é a homogeneização de $f$ precisamente quando $(f^h)(x_0,\dots,x_n)=x_0^d f(x_1/x_0,\dots)$ e $(f^h)(1,x_1,\dots,x_n)=f(x_1,\dots,x_n)$. Para um ideal $I\subset k[x_1,\dots,x_n]$ define-se o ideal homogeneizado gerado por todos os $f^h$ com $f\in I$, e sua saturação em relação a $x_0$ dá o ideal do fecho projetivo de $V(I)\subset\mathbb{A}^n_k$.

## Teorema e demonstração

**Teorema.** Seja $k$ algebricamente fechado e seja $X=V(I)\subset\mathbb{A}^n_k$. O fecho projetivo $\overline{X}\subset\mathbb{P}^n_k$ é $V_h(I^h_{\mathrm{sat}})$, onde $I^h$ é gerado pelas homogeneizações dos elementos de $I$ e a saturação remove componentes suportadas onde $x_0=0$. Na carta $x_0=1$ o fecho projetivo recupera $X$, e seus pontos no infinito são determinados pelas partes homogêneas dominantes dos geradores de $I$.

**Esboço da demonstração.** A identidade $(f^h)(1,x_1,\dots,x_n)=f(x_1,\dots,x_n)$ mostra que $V(I^h)\cap\{x_0\neq0\}$ corresponde exatamente a $V(I)$ sob a identificação da carta. O fecho é o menor conjunto algébrico projetivo que contém $X$, e todo zero projetivo de todos os $f^h$ com $x_0\neq0$ está em $X$, enquanto os pontos com $x_0=0$ são os limites no infinito. Tomar a saturação remove componentes que estão inteiramente no hiperplano $x_0=0$ e surgem porque homogeneizar geradores individualmente não precisa comutar com somas e produtos. Essa derivação explica por que a homogeneização no nível de ideais exige saturação, enquanto a homogeneização no nível de polinômios não precisa de nenhuma.

O grau das equações homogeneizadas e a saturação não alteram a parte afim, de modo que o cálculo na carta é uma verificação fiel do fecho projetivo.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $f(x,y)=x^2-y$ em $\mathbb{A}^2_k$. Seu grau total é 2, logo
$$f^h(x_0,x,y)=x^2-yx_0.$$
Fazendo $x_0=1$ retorna-se $x^2-y$ como esperado. Fazendo $x_0=0$ obtém-se $x^2=0$, então o único ponto no infinito é $[0:0:1]$. Perto desse ponto a curva projetiva tem um único ramo e a parábola afim se fecha adicionando um ponto no infinito. O grau é dois, então o fecho projetivo é uma cônica lisa.

**Contraexemplo.** A hipérbole afim $xy=1$ tem o mesmo grau 2 e homogeneíza para $xy-z^2=0$ nas coordenadas $[z:x:y]$. Fazendo $z=0$ obtém-se $xy=0$, então há dois pontos distintos no infinito $[0:1:0]$ e $[0:0:1]$. Uma figura afim sozinha esconde ambos os pontos, e o fecho projetivo é uma cônica lisa com dois pontos racionais no infinito, em vez de uma curva sem comportamento no infinito.

**Erro comum.** Um erro frequente é homogeneizar apenas os termos de maior grau ou omitir as potências necessárias de $x_0$ nos termos de grau inferior. Para $f=x^2-y$ o grau correto é dois e o termo $-y$ deve se tornar $-yx_0$, não $-y$. Esquecer o fator deixa um polinômio não homogêneo que não tem conjunto de zeros bem definido no espaço projetivo, porque a escala altera seus valores.

## Conceitos relacionados

Esta aula se apoia em espaço projetivo, cartas afins e ideais homogêneos. Ela é usada para calcular fechos projetivos, pontos no infinito e números de interseção no teorema de Bézout.
