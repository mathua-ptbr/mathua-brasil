# Espaço tangente de Zariski

O espaço tangente de Zariski em um ponto é definido algebricamente como o dual do espaço cotangente proveniente do anel local. Para uma variedade mergulhada no espaço afim, ele é o núcleo da matriz jacobiana das equações que a definem no ponto. Sua dimensão pode exceder a dimensão local precisamente nos pontos singulares, o que o torna um teste algébrico sensível para a suavidade.

## Definições e hipóteses

Seja $X\subset\mathbb{A}^n_k$ uma variedade afim sobre um corpo $k$ e seja $P\in X$ um ponto fechado com ideal maximal $\mathfrak{m}_P\subset k[X]$. O espaço cotangente de Zariski em $P$ é
$$\mathfrak{m}_P/\mathfrak{m}_P^2,$$
um $k$-espaço vetorial de dimensão finita, e o espaço tangente de Zariski é o seu dual $T_PX=(\mathfrak{m}_P/\mathfrak{m}_P^2)^*$.

**Definição.** Se $X=V(f_1,\dots,f_m)$ com $f_i\in k[x_1,\dots,x_n]$ e $P=(a_1,\dots,a_n)$, a matriz jacobiana tem entradas $J_{ij}(P)=\partial f_i/\partial x_j(P)$. Como funções que diferem por combinações lineares dos $f_i$ não afetam a parte linear em $P$, o espaço tangente é
$$T_PX=\ker\bigl(J(P):k^n\to k^m\bigr),$$
de modo que $\dim_k T_PX=n-\operatorname{rank} J(P)$ sempre que os geradores $f_i$ geram o ideal de $X$ localmente em $P$.

## Teorema e demonstração

**Teorema.** Seja $X$ uma variedade afim irredutível de dimensão $d$ sobre um corpo algebricamente fechado $k$ e seja $P\in X$. Então $\dim_k T_PX\ge d$, com igualdade se e somente se o anel local $\mathcal{O}_{X,P}$ é regular, equivalentemente, $P$ é um ponto suave de $X$. Se $I(X)=(f_1,\dots,f_m)$, então o posto da jacobiana em $P$ satisfaz $\operatorname{rank} J(P)\le n-d$, e a igualdade vale precisamente nos pontos suaves.

**Esboço da demonstração.** Escreva $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)/I(X)$. Os termos lineares dos polinômios em $\mathfrak{m}_P$ dão uma sobrejeção $\mathfrak{m}_P/\mathfrak{m}_P^2\to \mathfrak{m}_P^{\mathrm{lin}}$ sobre o espaço das linhas da jacobiana no dual de $k^n$, e o núcleo consiste nas classes representadas por polinômios com parte linear nula. Logo $\dim T_PX=n-\operatorname{rank}J(P)$. O teorema do ideal principal de Krull e a dimensão do anel local implicam que um anel local regular de dimensão $d$ tem dimensão de mergulho $d$, enquanto anéis locais não regulares têm dimensão de mergulho estritamente maior que sua dimensão de Krull. Assim, $\dim T_PX\ge d$ e a igualdade é o critério de regularidade. Essa dedução transforma o espaço tangente geométrico em um cálculo de posto de álgebra linear.

Em característica $p$, ainda é preciso usar um ideal que gere a variedade reduzida e o critério jacobiano enunciado para variedades sobre um corpo perfeito; equações nilpotentes podem alterar o espaço tangente esquemático sem alterar os pontos.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Tome a cúspide $X=V(y^2-x^3)\subset\mathbb{A}^2_k$ sobre um corpo algebricamente fechado de característica diferente de 2 e de 3. O ideal é gerado por $f=y^2-x^3$, com gradiente $(\partial f/\partial x,\partial f/\partial y)=(-3x^2,2y)$. Na origem $(0,0)$ o gradiente é $(0,0)$, logo $\operatorname{rank}J=0$ e $\dim_k T_{(0,0)}X=2-0=2$. Como $\dim X=1$, o espaço tangente tem dimensão $2>1$ e a origem é singular. No ponto $(1,1)$ o gradiente é $(-3,2)$, que tem posto um, logo $\dim T_{(1,1)}X=2-1=1$ e o ponto é suave.

**Contraexemplo.** Poder-se-ia conjecturar que a dimensão do espaço tangente sempre é igual à dimensão da variedade, porque as derivadas medem deformações de primeira ordem. O cálculo da cúspide refuta isso na origem: o espaço tangente de Zariski é todo o $k^2$, enquanto a curva tem dimensão um. A direção tangente extra reflete a singularidade, onde as equações de primeira ordem se anulam em ordem superior.

**Erro comum.** Um estudante pode calcular a reta tangente a partir da derivada de uma parametrização e supor que ela fornece o espaço tangente de Zariski. Para a parametrização da cúspide $t\mapsto(t^2,t^3)$ a derivada se anula em $t=0$, mas o espaço tangente de Zariski na origem é bidimensional. A jacobiana da equação que define a variedade, e não a derivada de uma parametrização arbitrária, calcula o espaço tangente de Zariski; parametrizações podem ser ramificadas e perder informação nos pontos singulares.

## Conceitos relacionados

Esta aula se apoia em anéis de coordenadas, anéis locais e dimensão. Ela conduz aos pontos suaves e singulares, aos anéis locais de variedades, à multiplicidade de interseção e ao ideal jacobiano do lugar singular.
