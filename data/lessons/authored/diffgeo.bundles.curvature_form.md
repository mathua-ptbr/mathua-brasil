# Formas de curvatura em fibrados

A forma de curvatura de uma conexão mede a falha dos levantamentos horizontais em comutar. É uma dois-forma horizontal com valores na álgebra de Lie que satisfaz a equação de estrutura de Cartan e a identidade de Bianchi.

## Definição

Seja $\omega\in\Omega^1(P;\mathfrak g)$ uma um-forma de conexão em um fibrado principal $G$. A dois-forma de curvatura é
$$\Omega=d\omega+\frac12[\omega,\omega],$$
onde o colchete é estendido a formas com valores na álgebra de Lie; para grupos matriciais usa-se a convenção $\Omega=d\omega+\omega\wedge\omega$. Localmente na base, com potencial de gauge $A_\alpha$,
$$F_\alpha=dA_\alpha+\frac12[A_\alpha,A_\alpha]=dA_\alpha+A_\alpha\wedge A_\alpha$$
para potenciais matriciais. Para um grupo de estrutura abeliano o colchete se anula e $F=dA$. A forma de curvatura é horizontal, ou seja, anula-se sobre campos vetoriais verticais, e é equivariante: $R_g^*\Omega=\operatorname{Ad}_{g^{-1}}\Omega$.

## Teorema e demonstração

**Teorema.** A dois-forma de curvatura satisfaz a equação de estrutura de Cartan $\Omega=d\omega+\frac12[\omega,\omega]$ e a identidade de Bianchi
$$d\Omega+[\omega,\Omega]=0,$$
ou, na linguagem matricial local de gauge, $dF+A\wedge F-F\wedge A=0$. Em uma base de dimensão $n$ com álgebra de Lie de dimensão $d$, uma dois-forma de curvatura com valores na álgebra de Lie tem $\binom n2 d$ componentes escalares independentes. Uma conexão é plana, ou seja, $\Omega=0$, se e somente se sua holonomia restrita é trivial; em uma base simplesmente conexa, a planaridade é equivalente ao transporte paralelo independente do caminho.

**Esboço da demonstração.** A equivariância horizontal de $\omega$ implica equivariância e horizontalidade de $d\omega$ e $\frac12[\omega,\omega]$, de modo que $\Omega$ desce localmente a uma dois-forma $F_\alpha$ na base. Em notação matricial, $F_\alpha=dA_\alpha+A_\alpha\wedge A_\alpha$ decorre da normalização do campo vetorial fundamental $\omega(A^*)=A$ e da equação de Maurer-Cartan para a forma de Maurer-Cartan invariante à direita em $G$. Derivando $F$ e usando $d^2=0$ mais a regra de Leibniz graduada, obtém-se a identidade de Bianchi; os termos de colchete se cancelam porque o colchete de Lie satisfaz a identidade de Jacobi. Uma dois-forma em um espaço de dimensão $n$ é determinada por $\binom n2$ componentes de dois-forma coordenadas, e cada componente pertence a $\mathfrak g$, de dimensão $d$, o que fornece a contagem. Planaridade significa que a distribuição horizontal é integrável; em uma base simplesmente conexa, isso fornece um referencial paralelo global e holonomia restrita trivial.

## Exemplo resolvido

Em $\mathbb R^2$, tome a conexão abeliana $U(1)$ $A=3x\,dy+5y\,dx$. Então
$$F=dA=3\,dx\wedge dy-5\,dx\wedge dy=-2\,dx\wedge dy.$$
Para a conexão $A=3x\,dy$, a curvatura é $3\,dx\wedge dy$, e seu fluxo sobre o retângulo $[0,2]\times[0,4]$ é $3\cdot2\cdot4=24$. Em uma base tridimensional com álgebra de Lie bidimensional, uma dois-forma com valores em $\mathfrak g$ tem $\binom32\cdot2=6$ componentes escalares.

## Contraexemplo

Para uma conexão não abeliana, não se pode omitir o termo quadrático $A\wedge A$: se $A=g^{-1}dg$ é um gauge puro em um aberto, então $dA=-A\wedge A$, de modo que $dA$ sozinho é não nulo mesmo que a conexão seja plana e a curvatura completa $dA+A\wedge A$ se anule. Reciprocamente, a conexão abeliana $A=x\,dy$ tem $F=dx\wedge dy\ne0$, de modo que uma um-forma simples com derivada exterior não nula pode ter curvatura não nula, apesar de parecer uma translação.

## Erros comuns

A forma de curvatura é uma dois-forma horizontal com valores na álgebra de Lie no fibrado principal, não uma dois-forma escalar comum na base; localmente ela é representada por $F_\alpha$ com uma lei de transformação não homogênea. Na teoria de gauge não abeliana, o termo de colchete ou de produto wedge é essencial. Além disso, curvatura nula fornece independência de caminho apenas em domínios simplesmente conexos; conexões planas em fibrados não triviais podem ter holonomia não trivial através do grupo fundamental.

## Conceitos relacionados

Baseia-se em conexões em fibrados principais e formas exteriores. Conduz à holonomia, às classes de Chern, às classes de Pontryagin e aos instantons da teoria de gauge.
