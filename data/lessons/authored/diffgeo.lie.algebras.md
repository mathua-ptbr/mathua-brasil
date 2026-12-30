# Álgebras de Lie e colchete de Lie

Uma álgebra de Lie é um espaço vetorial com um colchete que mede a não comutatividade. A identidade de Jacobi substitui a associatividade, e os comutadores de matrizes fornecem os principais exemplos.

## Definição

Uma álgebra de Lie sobre um corpo $\mathbb F$ (aqui $\mathbb F=\mathbb R$ ou $\mathbb C$) é um espaço vetorial $\mathfrak g$ com uma aplicação bilinear $[\cdot,\cdot]:\mathfrak g\times\mathfrak g\to\mathfrak g$ tal que
$$[X,X]=0\quad\text{e}\quad[X,[Y,Z]]+[Y,[Z,X]]+[Z,[X,Y]]=0$$
para todos $X,Y,Z\in\mathfrak g$. A alternância implica $[X,Y]=-[Y,X]$ em característica diferente de dois. Uma subálgebra de Lie é um subespaço fechado em relação ao colchete; um ideal é um subespaço $I$ com $[X,Y]\in I$ para $X\in\mathfrak g$ e $Y\in I$; o centro é $\{X:[X,Y]=0\text{ para todo }Y\}$. A álgebra derivada é $[\mathfrak g,\mathfrak g]=\operatorname{span}\{[X,Y]\}$. Grupos de matrizes têm álgebras de Lie
$$\mathfrak{gl}(n,\mathbb R)=M_n(\mathbb R),\quad \mathfrak{sl}(n,\mathbb R)=\{X:\operatorname{tr}X=0\},$$
$$\mathfrak{so}(n)=\{X:X^T=-X\},\quad \mathfrak{su}(n)=\{X:X^*=-X,\ \operatorname{tr}X=0\},$$
com o colchete de comutador $[X,Y]=XY-YX$. A álgebra de Lie de Heisenberg de dimensão $2k+1$ tem base $X_i,Y_i,Z$ com $[X_i,Y_i]=Z$ e todos os demais colchetes nulos.

## Teorema e demonstração

**Teorema.** Cada exemplo de grupo de matrizes acima é uma álgebra de Lie com seu comutador de matrizes. Suas dimensões são $\dim\mathfrak{so}(n)=n(n-1)/2$, $\dim\mathfrak{su}(n)=n^2-1$, $\dim\mathfrak{sl}(n,\mathbb R)=n^2-1$ e a álgebra de Heisenberg tem dimensão $2k+1$. Para todo $X$, a aplicação adjunta $\operatorname{ad}_X(Y)=[X,Y]$ é uma derivação do colchete de Lie, $\operatorname{ad}_X([Y,Z])=[\operatorname{ad}_XY,Z]+[Y,\operatorname{ad}_XZ]$. Uma álgebra de Lie é abeliana se e somente se seu colchete é identicamente nulo; nesse caso, seu centro é toda a álgebra.

**Esboço da demonstração.** Matrizes antissimétricas satisfazem $\operatorname{tr}([X,Y])=0$ em qualquer álgebra associativa, e o comutador preserva as condições $X^T=-X$ ou $X^*=-X$: para matrizes antissimétricas, $[X,Y]^T=(XY-YX)^T=Y^TX^T-X^TY^T=Y(-X)-(-X)Y=-XY+YX=-[X,Y]$. A condição sobre o traço para $\mathfrak{sl}$ e $\mathfrak{su}$ é preservada porque $\operatorname{tr}(XY-YX)=0$. A dimensão de $\mathfrak{so}(n)$ é o número de entradas estritamente acima da diagonal, $n(n-1)/2$; para $\mathfrak{su}(n)$, uma matriz anti-hermitiana tem $n^2$ parâmetros reais e a condição sobre o traço remove um, dando $n^2-1$. A base de Heisenberg tem $k$ pares mais $Z$, dando $2k+1$, e qualquer colchete de dois geradores dá um múltiplo central de $Z$. A propriedade de derivação de $\operatorname{ad}_X$ é exatamente a identidade de Jacobi reescrita. A identidade de Jacobi também decorre da identidade da álgebra associativa para comutadores por meio da regra de Leibniz.

## Exemplo resolvido

Para $n=3$, a álgebra de Lie $\mathfrak{so}(3)$ tem dimensão $3\cdot2/2=3$ e consiste em matrizes antissimétricas $3\times3$. Com base
$$E_1=\begin{pmatrix}0&0&0\\0&0&-1\\0&1&0\end{pmatrix},\quad E_2=\begin{pmatrix}0&0&1\\0&0&0\\-1&0&0\end{pmatrix},\quad E_3=\begin{pmatrix}0&-1&0\\1&0&0\\0&0&0\end{pmatrix},$$
calcula-se $[E_1,E_2]=E_3$ e as permutações cíclicas. Em uma álgebra de Lie em que $[X,[Y,Z]]=3W$ e $[Y,[Z,X]]=5W$, a identidade de Jacobi força $[Z,[X,Y]]=-8W$, de modo que o coeficiente escalar é $-8$. Para a álgebra de Heisenberg com $k=2$, a dimensão é $2\cdot2+1=5$.

## Contraexemplo

Defina um colchete bilinear alternado em $\mathbb R^3$ com base $e_1,e_2,e_3$ por $[e_1,e_2]=e_1$, $[e_2,e_3]=e_2$ e $[e_3,e_1]=e_3$. A identidade de Jacobi em $e_1,e_2,e_3$ dá
$$[e_1,[e_2,e_3]]+[e_2,[e_3,e_1]]+[e_3,[e_1,e_2]]=[e_1,e_2]+[e_2,e_3]+[e_3,e_1]=e_1+e_2+e_3\ne0.$$
Assim, esse colchete alternado não é um colchete de Lie; a alternância por si só é insuficiente.

## Erros comuns

Um colchete de Lie não é associativo nem comutativo; ele é alternado e satisfaz a identidade de Jacobi. Além disso, o comutador de matrizes não é nulo apenas porque as matrizes são não nulas, e uma álgebra de Lie sobre um corpo de característica dois exige tratamento separado da alternância e da antissimetria.

## Conceitos relacionados

Baseia-se em grupos de Lie de matrizes e definições de grupos. Conduz à representação adjunta, à forma de Killing, a sistemas de raízes e aos teoremas de Lie.
