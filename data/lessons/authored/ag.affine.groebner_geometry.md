# Bases de Groebner e formas normais

As bases de Groebner tornam algorítmica a aritmética de ideais em anéis de polinômios. Depois de fixar uma ordem monomial, uma base de Groebner de um ideal transforma cada polinômio em uma forma normal única e faz da pertinência ao ideal um processo finito de redução. Geometricamente, os termos líderes recortam o ideal inicial, cujos monômios padrão formam uma base do anel quociente e cujo conjunto de zeros captura o cone tangente e a dimensão da variedade.

## Definições e hipóteses

Fixe uma ordem monomial em $k[x_1,\dots,x_n]$, por exemplo a ordem lexicográfica com $x_1>x_2>\dots>x_n$. Para um polinômio $f$, seja $\operatorname{LM}(f)$ seu monômio líder e seja $\operatorname{in}(I)$ o ideal monomial gerado por todos os monômios líderes dos elementos não nulos de $I$.

**Definição.** Um conjunto finito $G=\{g_1,\dots,g_s\}\subset I$ é uma base de Groebner de $I$ quando $\operatorname{in}(I)=(\operatorname{LM}(g_1),\dots,\operatorname{LM}(g_s))$. Equivalentemente, o resto de todo polinômio na divisão por $G$ é independente da ordem das reduções. Um monômio é padrão para $I$ quando não é divisível por nenhum monômio líder de $G$. A forma normal $\operatorname{NF}_G(f)$ é o resto único de $f$ após a redução por $G$.

O teorema clássico de Buchberger afirma que $G$ é uma base de Groebner precisamente quando todos os $S$-polinômios $S(g_i,g_j)$ se reduzem a zero por $G$. O algoritmo acrescenta os restos não nulos dos $S$-polinômios até terminar, o que é garantido porque o ideal de monômios líderes satisfaz a condição da cadeia ascendente.

## Teorema e demonstração

**Teorema.** Seja $G$ uma base de Groebner de um ideal $I\subset k[x_1,\dots,x_n]$. Então os monômios padrão formam uma base do $k$-espaço vetorial $k[x_1,\dots,x_n]/I$, todo ideal tem uma base de Groebner reduzida em relação a uma ordem monomial fixada e essa base é única. Além disso, $f\in I$ se e somente se $\operatorname{NF}_G(f)=0$.

**Esboço da demonstração.** A divisão por $G$ dá $f=q_1g_1+\dots+q_sg_s+r$, em que nenhum termo de $r$ é divisível por qualquer monômio líder dos $g_i$. Se $f\in I$, então $r=f-\sum q_ig_i\in I$, e seu monômio líder estaria em $\operatorname{in}(I)$ a menos que $r=0$, contradizendo a forma de $r$; logo $r=0$. A independência linear das classes laterais dos monômios padrão decorre de que uma relação linear não trivial com termo líder $m$ colocaria $m\in\operatorname{in}(I)$ embora $m$ seja padrão, uma contradição. A geração decorre de reduzir qualquer polinômio a uma combinação linear de monômios padrão. Essa derivação mostra por que as formas normais são canônicas uma vez fixada uma base de Groebner.

Para um ideal de dimensão zero, o quociente $k[x_1,\dots,x_n]/I$ é de dimensão finita e sua dimensão é igual ao número de monômios padrão, que é computável contando os pontos da rede fora da escada dos monômios líderes.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $k[x,y]$ com ordem lex $x>y$, tome $I=(x^2-y,y^2)$. O conjunto $G=\{x^2-y,y^2\}$ é uma base de Groebner porque o único $S$-polinômio se reduz a zero: os monômios líderes $x^2$ e $y^2$ dão $S=y^2(x^2-y)-x^2(y^2)=-y^3$, que se reduz por $y^2$ a 0. Os monômios padrão evitam $x^2$ e $y^2$, a saber, $1,x,y,xy$, de modo que $\dim_k k[x,y]/I=4$. A forma normal de $x^2y$ é calculada por $x^2y\mapsto y\cdot y=y^2\mapsto0$, logo $x^2y\in I$.

**Contraexemplo.** Os geradores $\{x^2-y,xy\}$ de um ideal não formam uma base de Groebner na ordem lex $x>y$. Seu $S$-polinômio é $S=y(x^2-y)-x(xy)=-y^2$, que é não nulo e tem monômio líder $y^2$ não divisível por $x^2$ nem por $xy$. Usando apenas os monômios líderes dos dois geradores, restariam infinitos monômios padrão $y^m$, enquanto o quociente verdadeiro satisfaz $y=x^2$ e $xy=x^3=0$, de modo que tem dimensão 3 com base $1,x,x^2$. Completar a base acrescentando $y^2$ restaura a contagem finita correta.

**Erro comum.** Um equívoco frequente é que qualquer conjunto gerador de um ideal tem o mesmo ideal de monômios líderes que uma base de Groebner. O contraexemplo acima mostra que o cancelamento entre termos líderes cria novos monômios líderes, como $y^2$. A redução e o teste de pertinência devem sempre usar uma base de Groebner certificada pelo critério de Buchberger ou por uma implementação verificada.

## Conceitos relacionados

Esta aula se apoia em anéis de coordenadas e ideais de polinômios. Ela dá suporte ao cálculo efetivo de dimensões, multiplicidades de interseção e ideais de eliminação em geometria afim.
