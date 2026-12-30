# Classes de Chern e teoria de Chern-Weil

As classes de Chern são as classes características de fibrados vetoriais complexos. Sua classe total se fatora em fatores lineares sobre raízes de Chern formais, reduzindo os cálculos a polinômios simétricos.

## Definição

Para um fibrado vetorial complexo $E$ de posto $r$, as classes de Chern são $c_i(E)\in H^{2i}(M;\mathbb Z)$ para $0\le i\le r$, com $c_0(E)=1$ e $c_i(E)=0$ para $i>r$. A classe de Chern total é
$$c(E)=1+c_1(E)+\cdots+c_r(E).$$
Pelo princípio da decomposição existem raízes de Chern formais $x_1,\dots,x_r$ tais que
$$c(E)=\prod_{i=1}^r(1+x_i).$$
Assim, $c_1=\sum_i x_i$, $c_2=\sum_{i<j}x_ix_j$ e a classe de topo é $c_r=x_1\cdots x_r$. A teoria de Chern-Weil realiza $c_i(E)$ como formas diferenciais construídas a partir da curvatura de qualquer conexão hermitiana: $\det(I+\frac{i}{2\pi}F)=\sum_i c_i(E)$.

## Teorema e demonstração

**Teorema.** As classes de Chern satisfazem a naturalidade $f^*c_i(E)=c_i(f^*E)$, a fórmula da soma de Whitney $c(E\oplus F)=c(E)c(F)$, o anulamento $c_i(E)=0$ para $i>\operatorname{rank}E$ e a dualidade $c_i(E^*)=(-1)^i c_i(E)$. A classe de Chern de topo é igual à classe de Euler do fibrado real orientado subjacente. Para um fibrado de retas, a primeira classe de Chern é o invariante completo, com $c_1(L_1\otimes L_2)=c_1(L_1)+c_1(L_2)$. Em uma variedade complexa, as classes de Chern do fibrado tangente são calculadas a partir das raízes de Chern do espaço tangente holomorfo.

**Esboço da demonstração.** O princípio da decomposição diz que, para qualquer fibrado vetorial complexo $E$, existe um pullback $\pi:\mathrm{Flag}(E)\to M$ que induz uma injeção na cohomologia e tal que $\pi^*E$ se decompõe como soma direta de fibrados de retas $L_1\oplus\cdots\oplus L_r$. Defina $x_i=c_1(L_i)$; então a fórmula da soma de Whitney para fibrados de retas dá $c(\pi^*E)=\prod_i(1+x_i)$, e isso caracteriza as classes de Chern porque $\pi^*$ é injetora. Construção de Chern-Weil: para uma conexão com curvatura $F$, o polinômio invariante $\det(I+t\frac{i}{2\pi}F)$ é fechado pela identidade de Bianchi e sua classe de de Rham independe da conexão; expandindo em $t$ obtêm-se as classes $c_i$. A naturalidade decorre da funtorialidade do pullback e da curvatura. Dualizar um fibrado complexo substitui as matrizes de transição pela transposta inversa; a expansão do determinante produz o sinal alternado $(-1)^i$. Para um fibrado de retas complexo, as funções de transição são $U(1)$ e a classificação por $H^2(M;\mathbb Z)$ é a sequência exata exponencial, de modo que $c_1$ é completo.

## Exemplo resolvido

Seja um fibrado vetorial complexo de posto três com raízes de Chern 2, 3, 5. Então
$$c_1=2+3+5=10,$$
$$c_2=2\cdot3+2\cdot5+3\cdot5=6+10+15=31,$$
e
$$c_3=2\cdot3\cdot5=30.$$
Assim, a classe total é o produto $(1+x_1)(1+x_2)(1+x_3)$ com coeficientes $1+10t+31t^2+30t^3$, em que $x_1=2$, $x_2=3$ e $x_3=5$. Para o fibrado dual, $c_1(E^*)=-10$ e $c_2(E^*)=31$, enquanto $c_3(E^*)=-30$, pois $c_i(E^*)=(-1)^ic_i(E)$.

## Contraexemplo

Para um fibrado de retas complexo $L$, $c_1(L^*)=-c_1(L)$, de modo que a primeira classe de Chern não é invariante sob dualidade. Por exemplo, em $S^2$ o fibrado de retas tautológico $O(1)$ tem $c_1$ avaliando em 1, enquanto seu dual $O(-1)$ avalia em $-1$. Além disso, para um fibrado real não há classes de Chern em $H^{2i}(M;\mathbb Z)$ até que se complexifique o fibrado ou se usem as classes de Pontryagin e de Stiefel-Whitney.

## Erros comuns

A classe de Chern total de uma soma direta é o produto das classes totais, não a soma das classes totais individuais; os termos cruzados de grau mais alto codificam as classes mistas. Além disso, as classes de Chern de um fibrado de retas complexo são completas, mas, para posto mais alto, as classes individuais não capturam toda classe de isomorfismo de fibrado.

## Conceitos relacionados

Baseia-se em classes características, formas de curvatura e análise complexa. Conduz ao princípio da decomposição, a Riemann-Roch e a invariantes topológicos de Chern-Weil.
