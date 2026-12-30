# Normalização de curvas e variedades

A normalização substitui uma variedade pelo seu fecho integral em seu corpo de funções, produzindo uma variedade normal que é finita e birracional sobre a original. Para curvas, a normalização é sempre uma curva lisa e separa os ramos nos pontos singulares. A diferença entre a curva original e sua normalização é medida por invariantes delta e pela queda do gênero aritmético para o gênero geométrico.

## Definições e hipóteses

Seja $X$ uma variedade afim irredutível sobre um corpo $k$ com anel de coordenadas $A=k[X]$ e corpo de frações $K=k(X)$. Um elemento $b\in K$ é integral sobre $A$ se satisfaz uma equação polinomial mônica
$$b^m+a_{m-1}b^{m-1}+\dots+a_0=0,\qquad a_i\in A.$$
O fecho integral $\overline{A}=\{b\in K:b\text{ é integral sobre }A\}$ é um domínio normal, e a normalização de $X$ é a variedade afim $X^\nu$ com anel de coordenadas $\overline{A}$.

**Definição.** Um anel $A$ é normal se é integralmente fechado em seu corpo de frações. Uma variedade é normal quando todos os seus anéis locais são domínios integralmente fechados. Para uma curva sobre um corpo algebricamente fechado, normal é equivalente a lisa. A normalização vem acompanhada de um morfismo finito e birracional $\nu:X^\nu\to X$. Em um ponto singular $P\in X$, a fibra $\nu^{-1}(P)$ é finita e sua cardinalidade é igual ao número de ramos analíticos que passam por $P$.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva plana afim irredutível sobre um corpo algebricamente fechado. Então sua normalização $C^\nu$ é uma curva afim lisa e a aplicação de normalização $\nu:C^\nu\to C$ é finita e birracional. Se $C$ tem gênero aritmético $p_a(C)$ e invariante delta total $\delta(C)=\sum_{P\in C}\delta_P$, onde $2\delta_P$ é a queda na dimensão do anel local em relação à sua normalização, então
$$g(C)=p_a(C)-\delta(C)$$
é o gênero geométrico de $C$. Para uma curva plana de grau $d$, $p_a(C)=(d-1)(d-2)/2$.

**Esboço da demonstração.** O fecho integral de um domínio finitamente gerado em seu corpo de frações é novamente finitamente gerado e finito como módulo sobre o anel original, pelo teorema de Emmy Noether e pelo teorema de Krull-Akizuki em dimensão um. Localizando em um ideal maximal, obtêm-se anéis normais semilocais, cada uma de cujas localizações é um anel de valoração discreta, logo lisa. A normalização é birracional porque tem o mesmo corpo de frações $K$, e finita porque o anel de coordenadas é finito como módulo. Em cada ponto singular, o ideal condutor local mede o defeito; a soma dos comprimentos dos quocientes de normalização fornece $2\delta_P$, e a fórmula do gênero decorre de Riemann-Roch comparado em $C$ e $C^\nu$. Essa derivação explica por que a normalização não altera o corpo de funções, mas remove as singularidades.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $C=V(y^2-x^3)\subset\mathbb{A}^2_k$ sobre um corpo algebricamente fechado de característica diferente de 2 e de 3. O anel de coordenadas $A=k[x,y]/(y^2-x^3)$ está contido em $K=k(t)$ via $x=t^2$ e $y=t^3$. O elemento $t=y/x\in K$ satisfaz a equação mônica $t^2-x=0$ com $x\in A$, logo $t$ é integral sobre $A$. Portanto $\overline{A}=k[t]$ e a aplicação de normalização é
$$\nu:\mathbb{A}^1_k\to C,\qquad t\mapsto(t^2,t^3).$$
Ela é finita porque $k[t]$ é gerado como $A$-módulo por 1 e $t$: toda potência $t^n$ com $n\ge2$ está em $A=k[t^2,t^3]$, de modo que $A+tA=k[t]$. A aplicação é bijetora nos pontos, mas não é um isomorfismo.

**Contraexemplo.** A aplicação de normalização não precisa ser um isomorfismo. Para a cúspide acima, $A=k[t^2,t^3]$ é um subanel próprio de $\overline{A}=k[t]$, e a expressão inversa $t=y/x$ não é uma função regular em $C$ na origem. Outro exemplo é o nó $V(y^2-x^2(x+1))$: sua normalização tem duas pré-imagens distintas sobre a origem singular, separando os dois ramos analíticos, de modo que a normalização não é injetora nos pontos em singularidades.

**Erro comum.** Os estudantes frequentemente pensam que a normalização altera os pontos singulares ao eliminá-los ou ao modificar o corpo de funções. A normalização é birracional e mantém o mesmo corpo de funções; ela substitui um ponto singular por finitos pontos lisos, um para cada ramo. Para uma cúspide há um único ramo e a aplicação de normalização é bijetora nos pontos, enquanto para um nó os dois ramos produzem dois pontos distintos sobre a singularidade.

## Conceitos relacionados

Esta aula se apoia em pontos lisos, anéis locais e corpos de funções. Ela alimenta o gênero geométrico de curvas singulares, Riemann-Roch e o estudo de valorações em corpos de funções de curvas.
