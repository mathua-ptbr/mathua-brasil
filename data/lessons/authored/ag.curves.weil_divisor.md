# Divisores de Weil

Um divisor de Weil é uma combinação inteira formal de pontos de uma curva, registrando zeros e polos de funções racionais e interseções com outras curvas. O grupo dos divisores carrega um homomorfismo de grau, e os divisores de funções racionais formam o subgrupo dos divisores principais. O quociente mede como as funções falham em separar pontos, o que é o primeiro passo em direção aos sistemas lineares e ao grupo de Picard.

## Definições e hipóteses

Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado $k$. Um divisor de Weil sobre $C$ é uma soma formal finita
$$D=\sum_{P\in C} n_P P,\qquad n_P\in\mathbb{Z},$$
com apenas finitos coeficientes não nulos. O suporte de $D$ é o conjunto finito $\{P:n_P\neq0\}$, o grau é $\deg D=\sum_P n_P$ e $D$ é efetivo, escrito $D\ge0$, quando todo $n_P\ge0$.

**Definição.** Para uma função racional não nula $f\in k(C)^\times$ o divisor principal é
$$(f)=\sum_{P\in C} v_P(f)\,P,$$
onde $v_P$ é a valoração em $P$. Dois divisores são linearmente equivalentes quando sua diferença é principal. O grupo de classes de divisores é $\operatorname{Div}(C)/\operatorname{Prin}(C)$ e a subclasse de grau zero é $\operatorname{Pic}^0(C)$. O divisor de uma diferencial não nula é definido de modo análogo usando expressões locais.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado. Então:
1. Todo divisor principal tem grau zero, de modo que $\deg$ desce a um homomorfismo $\operatorname{Pic}(C)\to\mathbb{Z}$.
2. Uma função racional $f$ é constante se e somente se $(f)=0$.
3. Se $C$ tem gênero $g\ge1$ então nem todo divisor de grau zero é principal; o quociente $\operatorname{Pic}^0(C)$ é uma variedade abeliana não trivial de dimensão $g$.

**Esboço da demonstração.** O grau zero de $(f)$ é a fórmula da soma para valorações: o total de zeros é igual ao total de polos. Se $(f)=0$ então $f$ não tem zeros nem polos, de modo que o morfismo $f:C\to\mathbb{P}^1$ tem fibras de grau zero sobre 0 e $\infty$; um morfismo não constante de uma curva projetiva para $\mathbb{P}^1$ é sobrejetor e tem grau positivo igual a $[k(C):k(f)]$, uma contradição. Logo $f$ é constante. Para a não trivialidade de $\operatorname{Pic}^0$ em gênero positivo, prova-se que sobre uma curva de gênero $g$ um sistema linear completo de grau $d$ tem dimensão no máximo $d$ para $d$ pequeno e, em particular, nenhuma função não constante pode ter um único zero simples e um único polo simples quando $g>0$; a aplicação de Abel-Jacobi então mergulha $C$ em $\operatorname{Pic}^0(C)$ após fixar um ponto base. Essa derivação separa a informação de grau da classe de equivalência mais fina.

Para a reta projetiva a aplicação de grau é um isomorfismo $\operatorname{Pic}(\mathbb{P}^1)\cong\mathbb{Z}$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre $\mathbb{P}^1_k$ com coordenada $t=x_1/x_0$ sejam $a,b\in k$ pontos finitos distintos e considere $f(t)=(t-a)/(t-b)$. Em $P=a$ a ordem é $v_a(f)=1$; em $P=b$ a ordem é $v_b(f)=-1$; a ordem em todos os outros pontos, incluindo o infinito onde $t\to\infty$ e $f\to1$, é zero. Portanto
$$(f)=a-b,\qquad \deg(f)=1-1=0.$$
Assim $[a]\sim[b]$ em $\operatorname{Pic}(\mathbb{P}^1)$: quaisquer dois pontos racionais da reta projetiva são linearmente equivalentes.

**Contraexemplo.** Sobre uma curva elíptica $E$ de gênero um, dois pontos distintos $P,Q\in E$ não são linearmente equivalentes. Se $(f)=P-Q$ para uma função racional não constante, então $f$ definiria um morfismo $E\to\mathbb{P}^1$ cuja fibra sobre 0 consiste no único ponto $P$ com multiplicidade um, de modo que seu grau seria um. Um morfismo de grau um entre curvas projetivas lisas é um isomorfismo, o que forçaria $E\cong\mathbb{P}^1$ e contradiria o gênero um. Logo grau zero não implica principal.

**Erro comum.** Um erro frequente é tratar todo divisor efetivo de mesmo grau como equivalente a qualquer outro. Sobre $\mathbb{P}^1$ isso por acaso é verdade, mas sobre uma curva de gênero $g\ge1$ o grupo $\operatorname{Pic}^0(C)$ é uma família $g$-dimensional de classes, de modo que um divisor de grau $d$ determina apenas sua classe de grau em $\mathbb{Z}$, não uma única classe de equivalência linear. Deve-se sempre acompanhar o gênero da curva.

## Conceitos relacionados

Esta lição se apoia em valorações e curvas projetivas lisas. Ela conduz aos divisores de Cartier, à equivalência linear, a Riemann-Roch e à geometria do grupo de Picard.
