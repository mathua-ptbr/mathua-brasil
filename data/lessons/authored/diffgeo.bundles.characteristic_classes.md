# Introdução às classes características

As classes características associam classes de cohomologia a fibrados de maneira natural e medem o torcimento global. As classes de Chern, de Stiefel-Whitney, de Pontryagin e de Euler são os principais exemplos, distinguidos pelo anel de coeficientes e pelo grau.

## Definição

Uma classe característica é uma atribuição natural de uma classe de cohomologia a cada fibrado vetorial suave sobre uma variedade, invariante sob isomorfismo de fibrados e compatível com o pullback: $c(f^*E)=f^*c(E)$ para aplicações suaves $f$. Para um fibrado vetorial complexo $E$ de posto $r$, as classes de Chern são $c_i(E)\in H^{2i}(M;\mathbb Z)$ para $i=1,\dots,r$, com $c_0(E)=1$ e $c_i(E)=0$ para $i>r$. Para um fibrado vetorial real, as classes de Stiefel-Whitney satisfazem $w_i(E)\in H^i(M;\mathbb Z_2)$ para $i=0,\dots,r$, e as classes de Pontryagin satisfazem $p_i(E)\in H^{4i}(M;\mathbb Z)$ para $2i\le r$ no caso real orientado. A classe de Euler $e(E)\in H^r(M;\mathbb Z)$ é definida para um fibrado real orientado de posto $r$.

## Teorema e demonstração

**Teorema.** As classes de Chern satisfazem a naturalidade, a fórmula da soma de Whitney
$$c(E\oplus F)=c(E)c(F)$$
com as classes totais multiplicadas em cohomologia, e a normalização de que, para o fibrado de retas tautológico sobre $\mathbb{CP}^1$, a primeira classe de Chern assume o valor 1 sobre a classe fundamental. Para um fibrado vetorial complexo de posto $r$, a classe de Chern total tem exatamente $r+1$ componentes homogêneas $c_0,\dots,c_r$. O grau de $c_i$ é $2i$ e o grau de $p_i$ é $4i$. As classes características topológicas e analíticas coincidem sob a comparação de de Rham/Chern-Weil; em particular, $c_r(E)=e(E)$ para um fibrado complexo visto como um fibrado real orientado de posto $2r$.

**Esboço da demonstração.** A construção do espaço classificante $BU(r)$ representa os fibrados complexos de posto $r$ a menos de isomorfismo, e $H^*(BU(r);\mathbb Z)=\mathbb Z[c_1,\dots,c_r]$ com $|c_i|=2i$; puxar as classes universais ao longo das aplicações classificantes fornece classes naturais e a unicidade. Princípio da cisão: após puxar o fibrado para um fibrado de bandeiras, $E$ se decompõe em fibrados de retas $L_1\oplus\cdots\oplus L_r$; a classe de Chern total é $\prod_i(1+c_1(L_i))$, o que fornece imediatamente a fórmula da soma de Whitney ao somar fibrados de retas e mostra que todas as componentes acima do grau $r$ se anulam. A normalização fixa o gerador sobre $\mathbb{CP}^1$. As afirmações sobre os graus decorrem da gradação de $H^{2i}$ e $H^{4i}$. A classe de Euler é a classe de Chern de grau máximo de um fibrado complexo porque as matrizes de transição estão em $\mathrm{GL}(r,\mathbb C)\subset\mathrm{SO}(2r)$ e o pfaffiano é igual ao determinante.

## Exemplo resolvido

Um fibrado vetorial complexo de posto três tem classe de Chern total $c(E)=1+c_1+c_2+c_3$, logo possui $3+1=4$ componentes homogêneas, incluindo o termo constante. A terceira classe de Chern $c_3$ está em $H^6(M;\mathbb Z)$, portanto seu grau de cohomologia é $2\cdot3=6$. Para um fibrado vetorial real de posto 5, a classe de Pontryagin $p_2$ está em $H^8(M;\mathbb Z)$ porque $4\cdot2=8$. Sobre $\mathbb{CP}^1\cong S^2$, o fibrado de retas complexo tautológico tem $c_1$ emparelhado com a classe fundamental igual a 1, enquanto o fibrado de retas trivial tem $c_1=0$.

## Contraexemplo

As classes características não são um invariante completo dos fibrados vetoriais. O fibrado tangente $TS^2$ é não trivial, mas todas as suas classes de Stiefel-Whitney se anulam porque $w_1(TS^2)=0$ e $w_2(TS^2)$ reduz a característica de Euler 2 módulo 2, que é zero. A classe de Euler inteira $e(TS^2)$ é não nula e distingue o fibrado, mostrando que se deve usar a classe e o anel de coeficientes corretos. Além disso, uma classe não nula pode se anular após o pullback ao longo de uma aplicação que mata a cohomologia relevante.

## Erros comuns

As classes características não classificam todos os fibrados; são invariantes com relações e fenômenos de torção. Além disso, as classes de Chern têm grau $2i$, as classes de Pontryagin têm grau $4i$ e as classes de Stiefel-Whitney têm grau $i$, de modo que suas regras de grau diferem. A classe total se multiplica sob somas diretas, e não se soma componente a componente para as classes de grau superior.

## Conceitos relacionados

Baseia-se em fibrados principais, fibrados vetoriais e funtorialidade. Conduz diretamente às classes de Chern, à classe de Euler e à teoria de Chern-Weil.
