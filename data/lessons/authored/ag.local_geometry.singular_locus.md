# Lugar singular e ideal jacobiano

O lugar singular reúne todos os pontos nos quais uma variedade deixa de ser lisa. Para uma variedade definida por equações, ele é definido acrescentando ao ideal os menores maximais da matriz jacobiana, produzindo o ideal jacobiano. Em uma variedade irredutível sobre um corpo algebricamente fechado, o lugar singular é um subconjunto fechado próprio, de modo que os pontos genéricos são lisos e as singularidades são controladas por condições polinomiais explícitas.

## Definições e hipóteses

Seja $X=V(f_1,\dots,f_m)\subset\mathbb{A}^n_k$ uma variedade afim de dimensão pura $d$ sobre um corpo algebricamente fechado $k$. A matriz jacobiana é
$$J=\left(\frac{\partial f_i}{\partial x_j}\right)_{1\le i\le m,\ 1\le j\le n}.$$
Seja $r=n-d$. O ideal jacobiano $J_X$ é gerado em $k[x_1,\dots,x_n]/I(X)$ pelos menores $r\times r$ de $J$, e o lugar singular de $X$ é
$$X_{\mathrm{sing}}=V(I(X)+J_X)=\{P\in X:\operatorname{rank}J(P)<r\}.$$

**Definição.** Um ponto $P\in X$ é singular precisamente quando todos os menores $r\times r$ da matriz jacobiana se anulam em $P$. Em um ponto liso, o espaço tangente tem dimensão $d$; em um ponto singular, ele tem dimensão estritamente maior que $d$. Para uma hipersuperfície, $r=1$ e o ideal jacobiano é gerado pelas derivadas parciais do polinômio que a define.

## Teorema e demonstração

**Teorema.** Seja $X$ uma variedade afim irredutível de dimensão $d$ sobre um corpo algebricamente fechado. Então $X_{\mathrm{sing}}$ é um subconjunto fechado de Zariski de $X$, e $X_{\mathrm{sing}}\neq X$. Equivalentemente, o lugar liso $X_{\mathrm{sm}}$ é um subconjunto aberto denso não vazio de $X$. Além disso, o lugar singular de uma variedade redutível é a união dos lugares singulares de suas componentes irredutíveis juntamente com as interseções dois a dois de componentes distintas.

**Esboço da demonstração.** Cada menor $r\times r$ da matriz jacobiana é um polinômio nas coordenadas do espaço ambiente, de modo que acrescentar esses polinômios a $I(X)$ define um subconjunto fechado contido em $X$. Para a propriedade de ser próprio, a normalização de Noether fornece uma aplicação finita e sobrejetora $\pi:X\to\mathbb{A}^d_k$ e um subconjunto aberto não vazio $U\subset\mathbb{A}^d_k$ sobre o qual $\pi$ é étale após restringir; a pré-imagem de $U$ é lisa, logo $X_{\mathrm{sing}}$ não pode conter todos os pontos. Se duas componentes irredutíveis se intersectam, qualquer ponto em sua interseção tem pelo menos dois ramos locais independentes e, portanto, espaço tangente de dimensão maior que $d$; longe das interseções, o lugar singular é a união dos lugares singulares de cada componente. Essa dedução explica tanto a propriedade de ser fechado quanto a decomposição do lugar singular.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Para a cúspide $C=V(y^2-x^3)\subset\mathbb{A}^2_k$ sobre um corpo algebricamente fechado de característica diferente de 2 e de 3, a matriz jacobiana é a linha $(-3x^2,2y)$. Os menores $1\times1$ geram o ideal $(x^2,y)$. Intersectar com $C$ dá
$$V(y^2-x^3,x^2,y)=\{(0,0)\},$$
pois $x=0$ e $y=0$ são forçados. Assim, $C_{\mathrm{sing}}=\{(0,0)\}$ e $C_{\mathrm{sm}}=C\setminus\{(0,0)\}$ é denso e aberto na curva. Observe que o ideal jacobiano sozinho define um espessamento $V(x^2,y)$ da origem, de modo que se intersecta esse conjunto com $C$ para obter o lugar singular reduzido.

**Contraexemplo.** O lugar singular não precisa ser finito. Para a superfície $S=V(x^2-y^2z)\subset\mathbb{A}^3_k$, o gradiente é $(2x,-2yz,-y^2)$. Igualar a zero as três derivadas parciais juntamente com a equação fornece a reta inteira $\{x=0,\ y=0\}\subset S$, pois $x=0$ e $y=0$ forçam todas as derivadas a se anularem enquanto $z$ é arbitrário. Assim, uma superfície irredutível reduzida pode ter um lugar singular unidimensional.

**Erro comum.** Os estudantes frequentemente calculam pontos singulares a partir do gradiente de um polinômio que não é livre de quadrados sem substituir a equação por sua parte livre de quadrados. Para $g=x^2$ em $\mathbb{A}^1_k$, o gradiente $2x$ se anula apenas em 0, enquanto a variedade reduzida $V(x)$ é lisa em todos os pontos. De modo análogo, o teste jacobiano pressupõe que se tenham escolhido equações que geram o ideal radical da variedade reduzida, e não uma apresentação não reduzida arbitrária.

## Conceitos relacionados

Esta aula se baseia em pontos lisos e singulares, multiplicidade de interseção e dimensão. Ela prepara a resolução de singularidades, a normalização de curvas e a teoria de interseção em variedades singulares.
