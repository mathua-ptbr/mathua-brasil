# Pares duais

Um par dual $(X,Y,\langle\cdot,\cdot\rangle)$ é um espaço vetorial $X$ emparelhado com um espaço $Y$ de funcionais lineares por meio de uma forma bilinear não degenerada. Os pares duais organizam as topologias fracas, os conjuntos polares e a dualidade de Hahn-Banach entre subespaços e anuladores sem escolher uma norma.

## Emparelhamentos bilineares e topologia fraca

Sejam $X$ e $Y$ espaços vetoriais sobre o mesmo corpo. Uma forma bilinear $\langle\cdot,\cdot\rangle:X\times Y\to\mathbb{F}$ é **separante** quando, para todo $x\in X$ não nulo, existe $y\in Y$ com $\langle x,y\rangle\ne0$, e, para todo $y\in Y$ não nulo, existe $x\in X$ com $\langle x,y\rangle\ne0$. Um par dual é uma tripla $(X,Y,\langle\cdot,\cdot\rangle)$ que satisfaz essa condição. A topologia fraca $\sigma(X,Y)$ é a topologia inicial para as aplicações $x\mapsto\langle x,y\rangle$ com $y\in Y$; suas vizinhanças básicas de $x_0$ são interseções finitas de conjuntos $\{x:|\langle x-x_0,y_i\rangle|<\varepsilon\}$. A separação de pontos faz com que $\sigma(X,Y)$ seja de Hausdorff. Em um espaço normado, o par dual usual é $(X,X^*)$ com $\langle x,f\rangle=f(x)$, e a topologia fraca $\sigma(X,X^*)$ é exatamente a topologia fraca de $X$.

## Conjuntos polares e o teorema bipolar

Para um subconjunto $A\subseteq X$, seu polar em $Y$ é $A^\circ=\{y\in Y:\sup_{x\in A}|\langle x,y\rangle|\le1\}$. Os conjuntos polares são sempre fechados, convexos e equilibrados em $Y$ sob $\sigma(Y,X)$.

## Teorema

O **teorema bipolar** afirma que $A^{\circ\circ}=\overline{\operatorname{conv}}(A\cup\{0\})$, em que o fecho é tomado em $\sigma(X,Y)$, desde que o emparelhamento seja um par dual e a envoltória convexa inclua 0.

### Esboço da demonstração

**Esboço da demonstração:** todo elemento de $\operatorname{conv}(A\cup\{0\})$ tem coeficientes convexos não negativos que somam 1, logo satisfaz toda desigualdade que define $A^{\circ\circ}$. Reciprocamente, se $x_0$ está fora do conjunto convexo fechado, a separação de Hahn-Banach no espaço localmente convexo $(X,\sigma(X,Y))$ fornece $y\in Y$ com $\sup_{a\in A}\langle a,y\rangle<\langle x_0,y\rangle$ e, após reescalonar, $y\in A^\circ$ com $\langle x_0,y\rangle>1$. Assim, $x_0\notin A^{\circ\circ}$.

## Conjugação de Hölder e cotas de emparelhamento

No par dual $(\ell^p,\ell^q)$ o emparelhamento é $\sum x_n y_n$, em que $1<p<\infty$ e $q=p/(p-1)$ é o expoente conjugado. A desigualdade de Hölder fornece $|\langle x,y\rangle|\le\|x\|_p\|y\|_q$, e a igualdade é atingida para vetores não nulos adequados.

## Exemplo resolvido

Para $p=3$ o expoente conjugado é $q=3/2=1,50$; multiplicando por $m=8$ obtém-se 12,00. Em $\mathbb{R}^3$ com o emparelhamento usual por produto interno, $x=(-2,4,1)$ e $f=(3,-1,5)$ emparelham para $(-2)(3)+4(-1)+1(5)=-5$. Para a caixa $A=\{|x_1|\le a,\ |x_2|\le b\}$, sua função suporte é $h_A(f)=a|f_1|+b|f_2|$; com $a=3$, $b=2$ e $f=(4,-5)$ isso dá $12+10=22$.

## Contraexemplo

Em $(\mathbb{R},\{0\},\langle x,y\rangle=0)$ a forma bilinear não separa pontos, pois todo $x$ não nulo emparelha com zero com todo $y$. A topologia fraca gerada por essa forma é a topologia indiscreta, que não é de Hausdorff. Assim, a não degenerescência do emparelhamento não é uma condição cosmética; abandoná-la destrói a separação e o teorema bipolar em sua forma enunciada.

### Erro comum

Confundir o polar $A^\circ$ com o anulador $A^\perp=\{y:\langle x,y\rangle=0\ \forall x\in A\}$. Os conjuntos polares são definidos por uma cota uniforme $\le1$ e codificam envoltórias convexas fechadas, enquanto os anuladores dependem apenas do espaço gerado e são usados em fórmulas de quociente e de fecho.

## Conceitos relacionados

Esta aula se apoia em Espaços duais e Espaços localmente convexos. Ela prepara Topologia fraca, Topologia fraca-estrela e os argumentos de dualidade por trás da separação de Hahn-Banach.
