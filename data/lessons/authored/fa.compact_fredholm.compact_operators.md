# Operadores compactos

Um operador linear limitado entre espaços de Banach é compacto quando leva conjuntos limitados em conjuntos relativamente compactos. Os operadores compactos formam um ideal bilateral fechado e, em um espaço de Hilbert, são exatamente os limites na norma de operadores de posto finito e são caracterizados por valores singulares tendendo a zero.

## Operadores compactos e imagens pré-compactas

Seja $T:X\to Y$ um operador linear limitado entre espaços de Banach. Então $T$ é **compacto** quando a imagem $T(B_X)$ da bola unitária fechada é relativamente compacta em $Y$, equivalentemente, toda sequência limitada $(x_n)$ em $X$ tem uma subsequência cuja imagem $(Tx_{n_k})$ converge em $Y$. Todo operador de posto finito é compacto. A identidade $I$ em $X$ é compacta se e somente se $\dim X<\infty$: em dimensão infinita, o lema de Riesz produz uma sequência de vetores unitários separados por uma distância positiva, de modo que a bola unitária não é relativamente compacta. Somas e múltiplos escalares de operadores compactos são compactos; se $T$ é compacto e $S$ é limitado, então $ST$ e $TS$ são compactos; e o espaço $K(X,Y)$ é fechado em $B(X,Y)$ porque um limite na norma de operadores compactos leva conjuntos limitados em conjuntos totalmente limitados. Em $\ell^2$, o operador diagonal $D=\operatorname{diag}(d_n)$ é compacto exatamente quando $d_n\to0$, porque a distância de $D$ às suas primeiras $N$ coordenadas é $\sup_{n>N}|d_n|$.

## Valores singulares e melhores aproximações de posto k

Em um espaço de Hilbert, o operador diagonal compacto com valores singulares $\sigma_n=a/n$ tem erro da melhor aproximação de posto $k$ igual ao próximo valor singular $\sigma_{k+1}=a/(k+1)$. Com $a=6$ e $k=2$, o erro é $6/3=2$. Para valores singulares $a/n^2$, o valor no índice $n$ é $a/n^2$; com $a=12$ e $n=7$, isso é $12/49$, que arredonda para 0,24.

## Teorema

A caracterização extremal geral é $\sigma_{k+1}(T)=\inf\{\|T-F\|:F\text{ é limitado de posto no máximo }k\}$.

### Esboço da demonstração

**Esboço da demonstração:** se $F$ tem posto no máximo $k$, então $F$ tem núcleo não nulo no espaço de dimensão $(k+1)$ gerado pelos primeiros $k+1$ vetores singulares à direita de $T$; um vetor unitário $x$ nesse núcleo satisfaz $\|(T-F)x\|=\|Tx\|\ge\sigma_{k+1}$, o que fornece a cota inferior. Truncar a expansão em valores singulares após $k$ termos fornece um operador $F$ com $\|T-F\|=\sigma_{k+1}$, o que fornece a cota superior. Assim, o decaimento dos valores singulares mede a compressibilidade de um operador compacto.

## Decaimento espectral de operadores diagonais compactos

Um operador diagonal compacto com valores singulares $a/n$ tem apenas finitamente muitos valores singulares acima de qualquer limiar positivo.

## Exemplo resolvido

A desigualdade $a/n>a/d$ é equivalente a $n<d$, de modo que o número de valores singulares estritamente maiores que $a/d$ é $d-1$; para $d=12$, isso dá 11. Em geral, os valores singulares de um operador compacto satisfazem $\sigma_n\to0$, de modo que, para cada $\varepsilon>0$, apenas finitamente muitos satisfazem $\sigma_n\ge\varepsilon$. Esse decaimento é exatamente o que faz as truncagens de posto finito convergirem na norma de operadores e o que força o espectro não nulo de um operador compacto a consistir em autovalores isolados de multiplicidade finita. A compacidade do próprio $D$ decorre do mesmo cálculo de cauda $\|D-D_N\|=\sup_{n>N}|a/n|\to0$. A compacidade é uma condição estrita: um operador diagonal limitado com entradas que não tendem a zero deixa de ser compacto.

## Contraexemplo

O operador identidade $I$ em $\ell^2$ é limitado com $\|I\|=1$, mas não é compacto. A base canônica $(e_n)$ está na bola unitária fechada e $\|e_n-e_m\|_2=\sqrt2$ para $n\ne m$, de modo que $(e_n)$ não tem subsequência convergente. Portanto, a bola unitária não é relativamente compacta e a afirmação de que todo operador limitado em um espaço de Hilbert é compacto é falsa.

### Erro comum

Tratar a compacidade como limitação, ou pensar que um operador compacto deve levar conjuntos limitados em conjuntos compactos fechados em vez de conjuntos relativamente compactos. Também confundir compacto com posto finito: o operador diagonal com entradas $1/n$ é compacto com imagem de dimensão infinita e não tem posto finito.

## Conceitos relacionados

Esta aula se baseia em Operadores limitados e espaços de Banach. Ela prepara Aproximação de posto finito, teoria de Riesz-Schauder, operadores de Hilbert-Schmidt e decomposição em valores singulares de operadores compactos.
