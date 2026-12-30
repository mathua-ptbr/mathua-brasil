# Decomposição em valores singulares de operadores compactos

Todo operador compacto entre espaços de Hilbert admite uma decomposição em valores singulares com valores singulares não negativos tendendo a zero. A decomposição reduz o operador a uma ação diagonal entre duas famílias ortonormais e torna transparentes o posto, as normas e os dados espectrais.

## Decomposição em valores singulares de operadores compactos

Sejam $H_1$ e $H_2$ espaços de Hilbert separáveis e seja $T:H_1\to H_2$ compacto.

## Teorema

Então existem famílias ortonormais $(e_n)$ em $H_1$ e $(f_n)$ em $H_2$ e valores singulares não negativos não crescentes $s_1\ge s_2\ge\cdots$, com finitos termos não nulos ou $s_n\to0$, tais que $Tx=\sum_n s_n\langle x,e_n\rangle f_n$ e $T^*y=\sum_n s_n\langle y,f_n\rangle e_n$.

### Esboço da demonstração

**Esboço da demonstração:** $T^*T$ é compacto, positivo e autoadjunto. O teorema espectral para operadores compactos autoadjuntos fornece uma base ortonormal de autovetores $e_n$ com autovalores $\lambda_n\downarrow0$ no complemento ortogonal do núcleo. Defina $s_n=\sqrt{\lambda_n}$ e, quando $s_n>0$, defina $f_n=s_n^{-1}Te_n$. Então $\langle f_n,f_m\rangle=s_n^{-1}s_m^{-1}\langle T^*Te_n,e_m\rangle=\delta_{nm}$, e a série converge na norma de operador porque $\|T-T_N\|=\sup_{n>N}s_n\to0$. A compacidade é usada para tornar o problema espectral discreto com valores singulares tendendo a zero.

## Autovalores de T*T e valores singulares

Os valores singulares de $T$ são as raízes quadradas não negativas dos autovalores não nulos de $T^*T$, contados com multiplicidade. O maior valor singular é a norma de operador, $\|T\|=s_1$. A soma dos quadrados dos valores singulares é o quadrado da norma de Hilbert-Schmidt, $\|T\|_{HS}^2=\sum_n s_n^2$, e a soma dos valores singulares é a norma traço $\|T\|_1=\sum_n s_n$. Para um operador de posto finito a soma é finita; para um operador compacto ela pode divergir.

## Exemplo resolvido

Para um operador compacto diagonal com entradas diagonais $a=-15$, $b=15$ e $c=0$, os valores singulares são 15, 15 e 0, a norma de operador é 15, a norma nuclear é 30 e o posto é 2. A fórmula minimax para valores singulares decorre da decomposição restringindo $T$ ao subespaço gerado pelos primeiros $k+1$ vetores singulares à direita e observando que qualquer operador de posto $k$ tem núcleo não nulo nesse subespaço.

## Exemplos diagonais e de dimensão finita

Para um operador compacto diagonal $D=\operatorname{diag}(a,b,c)$ a base canônica é uma base ortonormal de autovetores e os valores singulares são $|a|$, $|b|$ e $|c|$. O maior valor singular é $\max(|a|,|b|,|c|)$, a norma nuclear é $|a|+|b|+|c|$ e o posto é o número de entradas não nulas entre $a,b,c$. Para $a=-15$, $b=15$ e $c=0$ o maior valor singular é 15 e a norma nuclear é 30. Em dimensão finita a SVD é $T=F\Sigma E^*$ com matrizes unitárias $E$ e $F$ e uma matriz diagonal retangular $\Sigma$ de valores singulares. O posto é igual ao número de entradas diagonais positivas de $\Sigma$, e a dimensão do núcleo é o número de valores singulares nulos quando o domínio é igual ao contradomínio. Para operadores compactos as mesmas fórmulas valem com $e_n$ e $f_n$ sequências em vez de bases finitas.

## Contraexemplo

Seja $I$ o operador identidade no espaço $\ell^2$ de dimensão infinita. Seus valores singulares seriam todos iguais a 1, de modo que não tendem a zero e as somas parciais da SVD $P_N=\sum_{n=1}^N\langle\cdot,e_n\rangle e_n$ satisfazem $\|I-P_N\|=1$ para todo $N$. Portanto a série da SVD não converge para $I$ na norma de operador, ainda que convirja fortemente. Isso refuta a afirmação de que todo operador limitado tem uma decomposição em valores singulares convergente em norma; a compacidade é exatamente o que faz a norma da cauda tender a zero.

### Erro comum

Confundir valores singulares com autovalores, ou esquecer de tomar valores absolutos nas entradas diagonais. Os valores singulares são não negativos por definição, mesmo quando os autovalores são negativos ou complexos. Além disso, a convergência em norma da série da SVD exige compacidade; para um operador limitado não compacto a série de valores singulares pode convergir apenas fortemente.

## Conceitos relacionados

Esta aula se apoia em Operadores compactos, teorema espectral para operadores compactos autoadjuntos e espaços de Hilbert. Ela prepara para classes de Schatten, melhor aproximação de posto baixo e ideais de operadores compactos.
