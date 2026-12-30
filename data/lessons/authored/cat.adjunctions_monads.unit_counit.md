# Unidade e counidade de uma adjunção

Toda adjunção tem uma transformação natural unidade da identidade para o composto direita-esquerda e uma counidade do composto esquerda-direita para a identidade. Essas transformações satisfazem duas identidades triangulares e permitem definir a adjunção sem mencionar hom-conjuntos. Esta aula define unidade e counidade, calcula seus alvos para a adjunção produto-exponencial e explica como as identidades triangulares funcionam em categorias discretas.

## Definição e notação

Para uma adjunção $F\dashv G$ com $F:\mathcal{C}\to\mathcal{D}$ e $G:\mathcal{D}\to\mathcal{C}$, a **unidade** é uma transformação natural $\eta:1_{\mathcal{C}}\Rightarrow G\circ F$ e a **counidade** é uma transformação natural $\varepsilon:F\circ G\Rightarrow 1_{\mathcal{D}}$. Elas satisfazem as identidades triangulares $\varepsilon_{F(x)}\circ F(\eta_x)=1_{F(x)}$ e $G(\varepsilon_y)\circ\eta_{G(y)}=1_{G(y)}$ para todos os objetos $x,y$.

## A transformação natural unidade

Para a adjunção $F(X)=A\times X$ e $G(Y)=Y^A$ em conjuntos, $G(F(X))=(A\times X)^A$ é o conjunto das funções de $A$ em $A\times X$. Se $A$ tem $a$ elementos e $X$ tem $x$ elementos, então $A\times X$ tem $ax$ elementos e o alvo da componente da unidade tem $(ax)^a$ elementos. A componente $\eta_X:X\to(A\times X)^A$ envia $x$ à função $a\mapsto(a,x)$.

## A transformação natural counidade

A componente da counidade em $Y$ tem fonte $F(G(Y))=A\times Y^A$ e alvo $Y$. Se $A$ tem $a$ elementos e $Y$ tem $y$ elementos, então $Y^A$ tem $y^a$ elementos e a fonte da counidade tem $a\cdot y^a$ elementos. A componente $\varepsilon_Y:A\times Y^A\to Y$ é a avaliação, enviando $(a,f)$ a $f(a)$.

## Identidades triangulares e adjunções discretas

As identidades triangulares expressam que aplicar $F$ à unidade e em seguida a counidade recupera a identidade em $F(x)$ e que o composto dual recupera a identidade em $G(y)$. Entre categorias discretas com $n$ e $m$ objetos, uma adjunção é determinada por uma bijeção sobre os objetos e sua inversa. As componentes da unidade e da counidade são então todas identidades e as identidades triangulares valem automaticamente. Portanto, há $n!$ pares de funtores adjuntos quando $n=m$ e nenhum caso contrário.

## Teorema e esboço de prova

**Proposição.** Dada uma adjunção por meio de bijeções naturais $\varphi_{x,y}:\operatorname{Hom}(F(x),y)\to\operatorname{Hom}(x,G(y))$, definir $\eta_x=\varphi_{x,F(x)}(1_{F(x)})$ e $\varepsilon_y=\varphi_{G(y),y}^{-1}(1_{G(y)})$ produz transformações naturais que satisfazem as identidades triangulares. Reciprocamente, unidade e counidade que satisfazem as identidades triangulares determinam a bijeção da adjunção $f\mapsto G(f)\circ\eta_x$ com inversa $g\mapsto \varepsilon_y\circ F(g)$.

- Prova. A naturalidade de $\eta$ segue da naturalidade de $\varphi$ aplicada à família identidade em $F(x)$ e a naturalidade de $\varepsilon$ segue da bijeção natural inversa. Para o primeiro triângulo, $\varepsilon_{F(x)}\circ F(\eta_x)$ corresponde sob $\varphi$ a $\varphi(\varepsilon_{F(x)}\circ F(\eta_x))=\varphi(\varepsilon_{F(x)})\circ\eta_x=1_{G(F(x))}\circ\eta_x=\eta_x$, que é a imagem de $1_{F(x)}$, logo o composto é $1_{F(x)}$. O segundo triângulo é dual. Reciprocamente, dadas $\eta,\varepsilon$, as aplicações $f\mapsto G(f)\circ\eta_x$ e $g\mapsto\varepsilon_y\circ F(g)$ são inversas pelas identidades triangulares e naturais em $x,y$.

## Exemplo resolvido

Em $\mathbf{Set}$ com $|A|=2$, $|X|=3$ e $|Y|=4$, o alvo da componente da unidade tem $(2\cdot3)^2=6^2=36$ elementos. A fonte da componente da counidade tem $2\cdot4^2=2\cdot16=32$ elementos. Entre categorias discretas com 4 objetos, há $4!=24$ pares de funtores adjuntos, cada um com unidade e counidade identidade.

## Contraexemplo e erro comum

A unidade de uma adjunção nem sempre é um isomorfismo. Para a adjunção livre-esquecimento entre conjuntos e espaços vetoriais sobre um corpo, a unidade $X\to U(F(X))$ é a inclusão de uma base e é injetora, mas não sobrejetora quando $X$ é não vazio, pois o vetor nulo e as combinações lineares não são elementos da base. Somente quando a adjunção é uma equivalência é que tanto a unidade quanto a counidade são isomorfismos naturais.

### Erro comum

Um erro comum é confundir a direção da unidade e da counidade. A unidade vai da identidade em $\mathcal{C}$ para $G\circ F$, enquanto a counidade vai de $F\circ G$ para a identidade em $\mathcal{D}$. Escrever $\eta:F\circ G\Rightarrow1$ inverte a adjunção e geralmente descreve uma adjunção na direção oposta.

## Conceitos relacionados

Esta aula se baseia em funtores adjuntos e transformações naturais. Ela leva a mônadas, à definição de adjunção por hom-conjuntos, a diagramas triangulares e a equivalências adjuntas.
