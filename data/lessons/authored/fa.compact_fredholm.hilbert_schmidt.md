# Operadores de Hilbert-Schmidt

Os operadores de Hilbert-Schmidt são operadores limitados cujos quadrados dos valores singulares formam uma série somável. Eles formam um espaço de Hilbert sob um produto interno de traço e um ideal bilateral contido nos operadores compactos.

## Norma de Hilbert-Schmidt e traço

Sejam $H$ e $K$ espaços de Hilbert separáveis e seja $T:H\to K$ limitado. Escolha uma base ortonormal $(e_i)$ de $H$. A norma de Hilbert-Schmidt é $\|T\|_{HS}=(\sum_i\|Te_i\|^2)^{1/2}$, e $T$ é **Hilbert-Schmidt** quando essa soma é finita. A soma é independente da base porque $\sum_i\|Te_i\|^2=\sum_{i,j}|\langle Te_i,f_j\rangle|^2$ para quaisquer bases ortonormais de ambos os espaços, que é a soma dos quadrados de todas as entradas da matriz. Equivalentemente, $\|T\|_{HS}^2=\operatorname{tr}(T^*T)=\sum_n s_n(T)^2$. Para valores singulares diagonais $a=12$, $b=15$ e $c=6$, o quadrado da norma de Hilbert-Schmidt é $144+225+36=405$. Para a matriz $2\times2$ com entradas $a=7$, $b=4$, $c=3$ e $d=1$, o quadrado da norma é $49+16+9+1=75$. Os operadores de Hilbert-Schmidt formam um espaço de Hilbert com produto interno $\langle S,T\rangle_{HS}=\operatorname{tr}(S^*T)$.

## Propriedade de ideal e cota pela norma de operador

Todo operador de Hilbert-Schmidt é compacto, pois $\sum_i\|Te_i\|^2<\infty$ implica $\|Te_i\|\to0$ e $T$ é o limite na norma de suas somas parciais de posto finito. A norma de operador é dominada pela norma de Hilbert-Schmidt: $\|T\|\le\|T\|_{HS}$, porque para um vetor unitário $x$ a norma $\|Tx\|$ é no máximo $(\sum_i\|Te_i\|^2)^{1/2}$.

## Teorema

A classe de Hilbert-Schmidt é um ideal bilateral: se $S\in B(H)$, então $\|ST\|_{HS}\le\|S\|\|T\|_{HS}$ e $\|TS\|_{HS}\le\|T\|_{HS}\|S\|$. Com $\|S\|=8$ e $\|T\|_{HS}=6$, a cota superior garantida é 48.

### Esboço da demonstração

**Esboço da demonstração:** $\|STe_i\|\le\|S\|\|Te_i\|$, então elevar ao quadrado e somar fornece a primeira desigualdade; a segunda segue aplicando a primeira a $ST^*$ e usando $\|S^*\|=\|S\|$ e $\|T^*\|_{HS}=\|T\|_{HS}$. As desigualdades são ótimas para operadores de posto um.

## Exemplos diagonais e compacidade

Para um operador diagonal $D=\operatorname{diag}(d_n)$ em $\ell^2$, a condição de Hilbert-Schmidt é $\sum_n|d_n|^2<\infty$, e o quadrado da norma de Hilbert-Schmidt é $\sum_n|d_n|^2$. Todo operador em um espaço de Hilbert de dimensão finita é Hilbert-Schmidt, porque a soma tem um número finito de termos.

## Exemplo resolvido

Em dimensão infinita, o operador diagonal compacto $D=\operatorname{diag}(1/\sqrt n)$ satisfaz $d_n\to0$ e é compacto, mas $\sum_n|d_n|^2=\sum_n1/n$ diverge, logo não é Hilbert-Schmidt. Isso mostra que a inclusão $S_2(H)\subseteq K(H)$ é estrita em dimensão infinita. A classe de Hilbert-Schmidt é fechada sob adjuntos porque $\|T^*\|_{HS}=\|T\|_{HS}$, o que segue somando as mesmas entradas da matriz na outra ordem.

## Contraexemplo

Em $\ell^2$, seja $T=\operatorname{diag}(1/\sqrt n)$. Então $\|Te_n\|=1/\sqrt n\to0$, logo $T$ é compacto e é o limite na norma de truncamentos de posto finito. No entanto, $\|T\|_{HS}^2=\sum_{n=1}^{\infty}1/n=\infty$, então $T$ não é Hilbert-Schmidt. Isso refuta a afirmação recíproca de que todo operador compacto é Hilbert-Schmidt: a compacidade exige que os valores singulares tendam a zero, enquanto Hilbert-Schmidt exige que seus quadrados sejam somáveis.

### Erro comum

Confundir a norma de Hilbert-Schmidt com a norma de operador, ou pensar que a compacidade implica somabilidade de Hilbert-Schmidt. A desigualdade é $\|T\|\le\|T\|_{HS}$ e pode ser estrita: a identidade em $\mathbb{C}^2$ tem norma de operador 1 e norma de Hilbert-Schmidt $\sqrt2$. Além disso, a norma de Hilbert-Schmidt é independente da base apenas para sistemas ortonormais completos.

## Conceitos relacionados

Esta aula se baseia em Operadores compactos e Espaços de Hilbert. Ela prepara para Operadores de classe traço, Classes de Schatten e teoria de operadores integrais.
