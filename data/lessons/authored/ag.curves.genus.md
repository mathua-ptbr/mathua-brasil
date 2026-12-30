# Gênero de uma curva

O gênero de uma curva projetiva lisa é o invariante topológico e algébrico fundamental que mede o seu número de buracos. Sobre os números complexos, é o número de alças da superfície de Riemann compacta e, algebricamente, é a dimensão do espaço dos diferenciais holomorfos. Para curvas imersas no plano, o grau determina o gênero por meio da fórmula quadrática, enquanto modelos planos singulares exigem normalização antes de se ler o gênero geométrico.

## Definições e hipóteses

Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado $k$. O gênero de $C$ é definido por qualquer um dos invariantes equivalentes
$$g=\dim_k H^0(C,\Omega^1_C)=\dim_k H^1(C,\mathcal{O}_C)=l(K_C),$$
onde $\Omega^1_C$ é o feixe de diferenciais regulares e $K_C$ é um divisor canônico de grau $2g-2$.

**Definição.** O gênero aritmético de uma variedade projetiva é a característica de Euler $p_a=1-\chi(\mathcal{O}_C)$, que para uma curva plana de grau $d$ é igual a $(d-1)(d-2)/2$. Para uma curva projetiva lisa, o gênero aritmético e o gênero geométrico coincidem. Para uma curva singular, o gênero geométrico é o gênero da sua normalização e satisfaz $g=p_a-\delta$, onde $\delta$ é o invariante delta total das singularidades.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva plana projetiva lisa sobre um corpo algebricamente fechado, com polinômio homogêneo definidor de grau $d\ge1$. Então
$$g(C)=\frac{(d-1)(d-2)}{2}.$$
De modo mais geral, se $\pi:C\to C'$ é um morfismo finito separável de curvas projetivas lisas de grau $n$, o divisor de ramificação $R$ satisfaz a fórmula de Riemann-Hurwitz
$$2g(C)-2=n\bigl(2g(C')-2\bigr)+\deg R.$$
O divisor canônico de qualquer curva projetiva lisa tem grau $2g-2$, e $g\ge0$, com $g=0$ precisamente para curvas isomorfas a $\mathbb{P}^1$.

**Esboço da demonstração.** Para uma curva plana de grau $d$, a fórmula de adjunção calcula $K_C=(-3+d)H|_C$, cujo grau é $d(d-3)$. Como $\deg K_C=2g-2$, resolver $2g-2=d(d-3)$ dá $g=(d-1)(d-2)/2$. A fórmula de Riemann-Hurwitz vem de comparar o divisor canônico de $C$ com o pullback do divisor canônico de $C'$; localmente, em um ponto de ramificação de índice $e$, o diferente contribui com $e-1$ para o divisor canônico, somando $\deg R$. Para gênero zero, Riemann-Roch mostra que um divisor de grau um tem espaço de seções de dimensão um, o que fornece um isomorfismo com $\mathbb{P}^1$. Essa derivação mostra como a geometria de uma aplicação controla o gênero da fonte.

A desigualdade $g\ge0$ decorre do fato de que $H^0(C,\Omega^1_C)$ é um espaço vetorial, e toda curva projetiva lisa de gênero zero tem um ponto racional sobre um corpo algebricamente fechado.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Uma quártica plana lisa $C=V_h(F)\subset\mathbb{P}^2_k$ de grau $d=4$ tem gênero
$$g=\frac{(4-1)(4-2)}{2}=\frac{3\cdot2}{2}=3.$$
Seu divisor canônico tem grau $2g-2=4$, que coincide com o valor da adjunção $d(d-3)=4\cdot1=4$. Por outro lado, a reta projetiva $\mathbb{P}^1$ tem gênero 0 e grau canônico $-2$. Uma cobertura dupla lisa de $\mathbb{P}^1$ ramificada em 6 pontos tem, por Riemann-Hurwitz, $2g-2=2(-2)+6=2$, logo $g=2$.

**Contraexemplo.** A cúbica plana $V_h(y^2z-x^2(x+z))$ é irredutível com um nó em $[0:0:1]$. Seu gênero aritmético pela fórmula do grau é $(3-1)(3-2)/2=1$, mas sua normalização é $\mathbb{P}^1$, de gênero zero. A queda é igual ao invariante delta $\delta=1$ do nó. Assim, a fórmula do grau plano não calcula o gênero geométrico de uma curva singular sem subtrair delta.

**Erro comum.** Um erro frequente é usar a fórmula do gênero de curva plana lisa para uma curva plana singular ou confundir gênero aritmético com gênero geométrico. Outro erro é pensar que o gênero conta pontos singulares; ele conta alças ou diferenciais holomorfos, e uma curva racional pode ter muitas singularidades mantendo gênero zero. Sempre normalize primeiro ou subtraia o invariante delta total.

## Conceitos relacionados

Esta lição se apoia em curvas, diferenciais, auxiliares de Riemann-Hurwitz e teoria de divisores. Ela conduz a Riemann-Roch, divisores canônicos e à classificação de curvas por gênero.
