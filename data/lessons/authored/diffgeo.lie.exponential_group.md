# Aplicação exponencial de um grupo de Lie

A aplicação exponencial de um grupo de Lie envia um elemento da álgebra de Lie ao ponto no tempo um de seu subgrupo a um parâmetro. É um difeomorfismo local na identidade, mas pode deixar de ser injetora ou sobrejetora globalmente.

## Definição

Seja $G$ um grupo de Lie com álgebra de Lie $\mathfrak g=T_eG$. Para $X\in\mathfrak g$, existe um único subgrupo a um parâmetro $\gamma_X:\mathbb R\to G$ com $\gamma_X(0)=e$ e $\gamma_X'(0)=X$. A aplicação exponencial é
$$\exp:\mathfrak g\to G,\qquad \exp(X)=\gamma_X(1).$$
Ela satisfaz $\gamma_X(t)=\exp(tX)$ para todo $t\in\mathbb R$ e $\exp(0)=e$. Para um grupo de Lie matricial $G\subseteq\mathrm{GL}(n,\mathbb R)$ ela coincide com a exponencial matricial convergente
$$\exp(X)=\sum_{k=0}^\infty\frac{X^k}{k!}.$$
A aplicação é natural: um homomorfismo de grupos de Lie $F:G\to H$ satisfaz $F(\exp_G X)=\exp_H(dF_eX)$.

## Teorema e demonstração

**Teorema.** A aplicação exponencial de um grupo de Lie é suave, envia retas $t\mapsto tX$ a subgrupos a um parâmetro e tem diferencial $d\exp_0=\mathrm{id}_{\mathfrak g}$, de modo que é um difeomorfismo de uma vizinhança de 0 sobre uma vizinhança de $e$. A imagem de $\exp$ contém uma vizinhança da identidade e gera a componente conexa da identidade de $G$. Ela não é, em geral, injetora nem sobrejetora: em $S^1$ é sobrejetora mas não injetora, e em $\mathrm{SL}(2,\mathbb R)$ não é sobrejetora. Para álgebras de Lie nilpotentes, a exponencial matricial satisfaz $\exp(N)=I+N+\cdots+N^{k-1}/(k-1)!$ quando $N^k=0$.

**Esboço da demonstração.** Para um grupo de Lie matricial, a série de potências converge e define uma aplicação suave cuja derivada em 0 é a identidade, e a curva $t\mapsto\exp(tX)$ satisfaz a EDO $\gamma'=X\gamma$ (para a multiplicação matricial à esquerda invariante), logo é o subgrupo a um parâmetro. Para um grupo de Lie abstrato, a translação à esquerda trivializa $TG$ e o campo vetorial gerado por $X$ é completo em uma vizinhança da identidade; seu fluxo fornece $\gamma_X$, e a dependência suave em relação aos dados iniciais fornece a suavidade de $\exp$. A derivada em 0 é obtida derivando $t\mapsto\exp(tX)$ em $t=0$, o que fornece $X$, de modo que o teorema da função inversa se aplica. A imagem contém uma vizinhança de $e$ e suas potências geram um subgrupo de vizinhança, que é aberto e, portanto, igual à componente conexa da identidade para grupos conexos. A inexistência de uma inversa global é mostrada pela periodicidade em $S^1$ e pela não sobrejetividade em $\mathrm{SL}(2,\mathbb R)$.

## Exemplo resolvido

Em $\mathrm{SO}(2)$, a álgebra de Lie consiste nas matrizes $\theta J$ com $J=\begin{pmatrix}0&-1\\1&0\end{pmatrix}$, e
$$\exp(\theta J)=\begin{pmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{pmatrix}.$$
Para $\theta=2\pi a/m$ com $a=1$ e $m=3$, o elemento é a rotação de $2\pi/3$ e tem ordem 3 em $\mathrm{SO}(2)$. Se $m=12$ e $a=4$, então $\exp(2\pi a/m\,J)$ é a rotação de $2\pi/3$ e tem ordem $3=12/\gcd(4,12)$. Em uma matriz nilpotente $2\times2$ $N$ com entrada superior direita 3 e $N^2=0$, $\exp(N)=I+N$ tem entrada superior direita 3, e $\exp(tN)$ tem entrada superior direita $3t$.

## Contraexemplo

A matriz $A=\operatorname{diag}(-2,-1/2)$ pertence a $\mathrm{SL}(2,\mathbb R)$ porque seu determinante é 1, mas não é $\exp(X)$ para nenhuma matriz real $2\times2$ de traço nulo $X$. Se $X$ tem autovalores reais, então $\exp(X)$ tem autovalores positivos; se $X$ tem autovalores complexos conjugados, então os autovalores de $\exp(X)$ são complexos conjugados com mesmo módulo, de modo que dois autovalores reais negativos distintos não podem ocorrer. Assim, $\exp:\mathfrak{sl}(2,\mathbb R)\to\mathrm{SL}(2,\mathbb R)$ não é sobrejetora. Além disso, $\exp$ em $\mathrm{SO}(2)$ não é injetora porque $\exp(2\pi J)=I=\exp(0)$.

## Erros comuns

A notação $\exp$ sugere uma lei de grupo $\exp(X)\exp(Y)=\exp(X+Y)$, o que é falso a menos que $[X,Y]=0$; a correção de Baker-Campbell-Hausdorff mede essa falha. Além disso, $\exp$ é apenas um difeomorfismo local perto de 0; ela não precisa ser globalmente injetora nem sobrejetora, mesmo para grupos de Lie conexos.

## Conceitos relacionados

Baseia-se em grupos de Lie e álgebras de Lie. Conduz à fórmula de Baker-Campbell-Hausdorff, aos homomorfismos de Lie e aos três teoremas de Lie.
