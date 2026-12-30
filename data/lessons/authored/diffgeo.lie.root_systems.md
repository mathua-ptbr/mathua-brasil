# Sistemas de raízes e matrizes de Cartan

Os sistemas de raízes codificam a estrutura das álgebras de Lie semissimples complexas por meio dos autovalores de uma subálgebra de Cartan. As matrizes de Cartan e os diagramas de Dynkin classificam os sistemas de raízes finitos irredutíveis.

## Definição

Seja $\mathfrak g$ uma álgebra de Lie semissimples complexa de dimensão finita. Uma subálgebra de Cartan $\mathfrak h$ é uma subálgebra abeliana maximal formada por elementos semissimples e igual ao seu próprio normalizador. Para $\alpha\in\mathfrak h^*$ defina o espaço de raiz
$$\mathfrak g_\alpha=\{X\in\mathfrak g:[H,X]=\alpha(H)X\text{ para todo }H\in\mathfrak h\}.$$
As raízes $\Phi=\{\alpha\ne0:\mathfrak g_\alpha\ne0\}$ formam um sistema de raízes finito em $\mathfrak h^*$: ele gera $\mathfrak h^*$, é invariante sob as reflexões $s_\alpha(\beta)=\beta-\frac{2\langle\beta,\alpha\rangle}{\langle\alpha,\alpha\rangle}\alpha$ e satisfaz $\frac{2\langle\beta,\alpha\rangle}{\langle\alpha,\alpha\rangle}\in\mathbb Z$. Escolha raízes simples $\alpha_1,\dots,\alpha_r$ com $r=\dim\mathfrak h$. A matriz de Cartan é
$$A_{ij}=\frac{2\langle\alpha_i,\alpha_j\rangle}{\langle\alpha_j,\alpha_j\rangle}$$
(em uma convenção padrão de colunas), com entradas diagonais iguais a 2, entradas fora da diagonal inteiras não positivas e $A_{ij}A_{ji}\in\{0,1,2,3\}$ para raízes simples.

## Teorema e demonstração

**Teorema.** Decomposição em espaços de raiz: para uma álgebra de Lie semissimples complexa,
$$\mathfrak g=\mathfrak h\oplus\bigoplus_{\alpha\in\Phi}\mathfrak g_\alpha,$$
cada espaço de raiz $\mathfrak g_\alpha$ é unidimensional e $\dim\mathfrak g=\operatorname{rank}\mathfrak g+|\Phi|$. Os sistemas de raízes finitos irredutíveis reduzidos são classificados pelos diagramas/tipos de Dynkin
$A_n$ ($n\ge1$), $B_n$ ($n\ge2$), $C_n$ ($n\ge2$), $D_n$ ($n\ge4$), $E_6,E_7,E_8,F_4,G_2$.
As contagens de raízes incluem $|\Phi(A_n)|=n(n+1)$, $|\Phi(B_n)|=2n^2$, $|\Phi(C_n)|=2n^2$ e $|\Phi(D_n)|=2n(n-1)$. A matriz de Cartan de uma álgebra de Lie simples de posto $r$ é uma matriz inteira $r\times r$, e $\mathfrak h$ é abeliana, de modo que todas as matrizes de Cartan comutam com a decomposição em raízes; em particular $\mathfrak{sl}(n+1,\mathbb C)$ tem tipo $A_n$ e $\dim\mathfrak{sl}(n+1,\mathbb C)=(n+1)^2-1=r+|\Phi|=n+n(n+1)$.

**Esboço da demonstração.** A existência de uma subálgebra de Cartan decorre da teoria da estrutura das álgebras de Lie semissimples complexas por meio da representação adjunta e da decomposição primária; como $\mathfrak h$ age de forma semissimples sobre $\mathfrak g$, $\mathfrak g$ é a soma direta do espaço de peso nulo $\mathfrak h$ e dos espaços de peso $\mathfrak g_\alpha$. A forma de Killing restrita a $\mathfrak h$ é não degenerada, de modo que identifica $\mathfrak h^*$ com $\mathfrak h$ e fornece o produto interno sobre as raízes. A teoria das representações de $\mathfrak{sl}(2,\mathbb C)$ aplicada a cada cadeia de raízes mostra que cada $\mathfrak g_\alpha$ é unidimensional, que $2\alpha/\langle\alpha,\alpha\rangle$ define uma corraiz e que as reflexões $s_\alpha$ levam raízes em raízes com inteiros de Cartan inteiros. A irredutibilidade do sistema de raízes corresponde a um diagrama de Dynkin conexo, e a classificação dos diagramas de Dynkin conexos decorre das restrições impostas pelo grupo de reflexões finito à matriz de Gram das raízes simples; o cálculo das raízes positivas para cada família clássica fornece as contagens indicadas $n(n+1)$ para $A_n$ e $2n^2$ para $B_n$.

## Exemplo resolvido

O sistema de raízes de tipo $A_2$ corresponde a $\mathfrak{sl}(3,\mathbb C)$. Seu posto é 2, e o número de raízes é
$$|\Phi|=2(2+1)=6.$$
A dimensão é $\operatorname{rank}+|\Phi|=2+6=8=3^2-1$. As raízes simples fornecem a matriz de Cartan
$$\begin{pmatrix}2&-1\\-1&2\end{pmatrix},$$
cujo determinante é $4-1=3$. Para o tipo $B_3$ a contagem de raízes é $2\cdot3^2=18$, de modo que a álgebra de Lie simples correspondente tem dimensão $3+18=21=\dim\mathfrak{so}(7,\mathbb C)$. A matriz de Cartan de uma álgebra de Lie simples de posto 4 tem $4^2=16$ entradas.

## Contraexemplo

A matriz inteira simétrica
$$\begin{pmatrix}2&-2\\-2&2\end{pmatrix}$$
tem entradas diagonais iguais a 2 e entradas fora da diagonal não positivas, e seu determinante é zero, de modo que é uma matriz de Cartan de tipo afim $A_1^{(1)}$, e não de uma álgebra de Lie semissimples de dimensão finita. De modo análogo, uma matriz inteira arbitrária com diagonal 2 não precisa satisfazer as restrições do sistema de raízes: uma matriz com produto fora da diagonal maior que 3 não provém de um sistema de raízes finito. Assim, verificar apenas a diagonal é insuficiente.

## Erros comuns

As matrizes de Cartan não precisam ser simétricas: os tipos $B_n$ e $C_n$ têm matrizes de Cartan não simétricas, e a classificação usa matrizes de Cartan simetrizadas e diagramas de Dynkin. Além disso, posto e dimensão são diferentes: a dimensão de uma álgebra de Lie semissimples é o posto mais o número de raízes, e não o dobro do posto nem o número de raízes positivas.

## Conceitos relacionados

Baseia-se na forma de Killing, na representação adjunta e em autovalores. Conduz à teoria das representações das álgebras de Lie semissimples, ao grupo de Weyl e à classificação dos grupos de Lie compactos.
