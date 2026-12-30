# Talo e germes

O talo de um feixe em um ponto reúne todas as seções locais definidas em vizinhanças desse ponto, a menos da equivalência de coincidirem em uma vizinhança menor. Seus elementos são germes, que esquecem o tamanho da vizinhança e lembram apenas o comportamento arbitrariamente local. Os talos transformam questões locais sobre feixes em álgebra comum em um único ponto e, para o feixe estrutural de uma variedade, recuperam o anel local.

## Definições e hipóteses

Seja $\mathcal{F}$ um feixe sobre um espaço topológico $X$ e seja $x\in X$. O talo de $\mathcal{F}$ em $x$ é o colimite filtrado
$$\mathcal{F}_x=\varinjlim_{x\in U}\mathcal{F}(U),$$
em que as aplicações de transição são as restrições ao longo de vizinhanças abertas de $x$. Concretamente, os elementos de $\mathcal{F}_x$ são classes de equivalência de pares $(U,s)$ com $x\in U$ aberto e $s\in\mathcal{F}(U)$, a menos de $(U,s)\sim(V,t)$ quando existe $W\subset U\cap V$ com $x\in W$ e $s|_W=t|_W$.

**Definição.** Um elemento de $\mathcal{F}_x$ é chamado de germe em $x$. Para um feixe de anéis, o talo $\mathcal{F}_x$ é um anel com multiplicação e adição definidas sobre representantes em uma vizinhança comum. A aplicação natural $\mathcal{F}(U)\to\mathcal{F}_x$ envia uma seção ao seu germe em $x$. Para o feixe estrutural $\mathcal{O}_X$ de uma variedade em um ponto $P$, o talo é o anel local $\mathcal{O}_{X,P}$.

## Teorema e demonstração

**Teorema.** Seja $\varphi:\mathcal{F}\to\mathcal{G}$ um morfismo de feixes sobre um espaço topológico $X$. Então:
1. $\mathcal{F}=0$ como feixe se e somente se todo talo $\mathcal{F}_x=0$.
2. Uma sequência $0\to\mathcal{F}'\to\mathcal{F}\to\mathcal{F}''$ de feixes de grupos abelianos é exata à esquerda se e somente se é exata em todos os talos.
3. Para qualquer ponto $x\in X$ e qualquer vizinhança $U$ de $x$, o talo $\mathcal{F}_x$ é um colimite filtrado, e uma seção $s\in\mathcal{F}(U)$ determina o germe $s_x\in\mathcal{F}_x$.
4. Para uma variedade $X$ sobre um corpo algebricamente fechado, o talo de $\mathcal{O}_X$ em um ponto fechado $P$ é $k[X]_{\mathfrak{m}_P}$, um anel local de dimensão igual à dimensão de $X$.

**Esboço da demonstração.** O talo de um feixe nulo é nulo. Reciprocamente, se todos os talos se anulam e $s\in\mathcal{F}(U)$, então para cada $x\in U$ o germe $s_x=0$ significa que existe uma vizinhança $V_x\subset U$ com $s|_{V_x}=0$. Essas vizinhanças cobrem $U$, de modo que a localidade do feixe dá $s=0$. A exatidão nos talos decorre do fato de que colimites filtrados são exatos na categoria dos grupos abelianos: um germe representado por uma seção que se anula passa a se anular em alguma vizinhança menor e, de modo análogo, levanta-se localmente. Para o feixe estrutural, as seções em uma vizinhança afim aberta de $P$ são funções regulares, e a localização no ideal primo corresponde exatamente a permitir denominadores não nulos em $P$. Essa dedução explica por que a álgebra talo a talo detecta propriedades dos feixes.

Em uma curva suave, um germe de função regular em $P$ pode ser expandido usando o uniformizador local $t$, e sua ordem $v_P(f)$ está bem definida sobre o germe.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Na reta afim $\mathbb{A}^1_k$ na origem $P=0$, o talo do feixe estrutural é
$$\mathcal{O}_{\mathbb{A}^1,0}=k[x]_{(x)}=\left\{\frac{f(x)}{g(x)}:g(0)\neq0\right\}.$$
A função racional $x^2/(1-x)$ é um germe regular em 0 porque $1-x$ é uma unidade ali. Ela não é igual, como germe, a $x^2$: a diferença $x^2/(1-x)-x^2=x^3/(1-x)$ tem ordem três em 0 e, portanto, não é nula no anel local. Os elementos 1 e $1/(1-x)$ também são germes distintos, e $1/(1-x)$ é uma unidade com inverso $1-x$.

**Contraexemplo.** O anel local $k[x]_{(x)}$ não é um corpo: o elemento $x$ é não nulo, mas não tem inverso no anel local, porque $1/x$ tem um polo na origem e não é regular ali. Seu ideal maximal $(x)$ consiste exatamente nos germes que se anulam em 0. Sobre um corpo, isso mostra que um talo do feixe estrutural lembra o ponto e não é o corpo completo das funções racionais $k(x)$.

**Erro comum.** Um estudante pode pensar que um germe é uma função de fato definida em uma vizinhança fixa ou que a igualdade de germes exige igualdade em todo o aberto dado. Na definição, pode-se encolher a vizinhança, de modo que duas seções que coincidem apenas perto de $x$ definem o mesmo germe, mesmo que difiram mais longe. Por exemplo, $x$ e $x+x^2$ definem germes diferentes porque sua diferença tem ordem dois, enquanto uma seção e sua restrição a uma vizinhança menor definem o mesmo germe. O ponto importante é que um germe não tem domínio de definição fixo.

## Conceitos relacionados

Esta aula se apoia em feixes e anéis locais. Ela dá suporte à feixificação, aos espaços anelados, aos feixes coerentes e ao estudo local de esquemas em pontos.
