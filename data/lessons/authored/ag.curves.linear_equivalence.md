# Equivalência linear e grupos de classes de divisores

A equivalência linear identifica divisores que diferem pelo divisor de uma função racional. O quociente de todos os divisores pelos divisores principais é o grupo de classes de divisores, e restringindo aos divisores de grau zero obtém-se a componente Pic^0 do grupo de Picard. As classes de equivalência linear de divisores efetivos formam sistemas lineares projetivos, que traduzem questões sobre divisores em álgebra linear das seções globais.

## Definições e hipóteses

Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado $k$. Dois divisores $D,D'$ em $C$ são linearmente equivalentes, escrito $D\sim D'$, quando $D-D'=(f)$ para alguma função racional não nula $f\in k(C)^\times$.

**Definição.** O grupo de classes de divisores é $\operatorname{Cl}(C)=\operatorname{Div}(C)/\operatorname{Prin}(C)$. Como os divisores principais têm grau zero, a aplicação grau desce a um homomorfismo $\deg:\operatorname{Cl}(C)\to\mathbb{Z}$ com núcleo $\operatorname{Pic}^0(C)$. Para um divisor $D$ de grau $d$, o sistema linear completo é
$$|D|=\{E\ge0:E\sim D\},$$
que está em bijeção com a projetivização $\mathbb{P}(L(D))$ do espaço das funções racionais com $\operatorname{div}(f)+D\ge0$.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado. Então:
1. O sistema linear completo $|D|$ é um espaço projetivo de dimensão $l(D)-1$, onde $l(D)=\dim_k L(D)$.
2. Se $\deg D<0$ então $l(D)=0$ e $|D|=\emptyset$; se $\deg D=0$ então $l(D)=1$ se $D\sim0$ e $l(D)=0$ caso contrário.
3. Em $\mathbb{P}^1_k$ quaisquer dois divisores efetivos do mesmo grau são linearmente equivalentes, e $|d[\infty]|\cong\mathbb{P}^d_k$.
4. Em uma curva de gênero $g\ge1$ existem divisores efetivos do mesmo grau que não são linearmente equivalentes, e $\operatorname{Pic}^0(C)$ é um grupo algébrico de dimensão $g$.

**Esboço da demonstração.** Uma seção de $L(D)$ é determinada por uma função racional $f$ sem polos piores que $D$; multiplicar $f$ por um escalar não nulo não altera o divisor $(f)+D\ge0$. Assim, $|D|$ é a projetivização do espaço vetorial $L(D)$, o que dá dimensão $l(D)-1$. Uma função com $(f)+D\ge0$ e $\deg D<0$ teria um divisor de grau não negativo equivalente a um divisor de grau negativo, contradizendo a invariância do grau zero dos divisores principais. Em $\mathbb{P}^1$, seja $D$ um divisor efetivo de grau $d$ com parte finita $D_f=\sum_{a_i\neq\infty} n_i[a_i]$ de grau $d_f$ e coeficiente $m$ no infinito, de modo que $d=d_f+m$. O polinômio mônico $p(t)=\prod_{a_i\neq\infty}(t-a_i)^{n_i}$ tem divisor $D_f-d_f[\infty]$, logo $D_f\sim d_f[\infty]$, e portanto $D=D_f+m[\infty]\sim d_f[\infty]+m[\infty]=d[\infty]$. Todo divisor efetivo de grau $d$ é, portanto, linearmente equivalente a $d[\infty]$. Essa dedução produz equivalências explícitas na reta projetiva. Para gênero $g\ge1$, o teorema de Abel e a variedade jacobiana identificam a componente neutra do grupo de classes de divisores com uma variedade abeliana de dimensão $g$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $\mathbb{P}^1_k$ com coordenada $t$, a função $f(t)=t$ tem divisor
$$(t)=[0]-[\infty],$$
logo $[0]\sim[\infty]$. Mais geralmente, para quaisquer dois pontos distintos $[a],[b]$, a função $(t-a)/(t-b)$ tem divisor $[a]-[b]$, o que dá $[a]\sim[b]$. Consequentemente, o divisor efetivo $2[0]$ é linearmente equivalente a $2[\infty]$, e o sistema linear completo $|2[\infty]|$ consiste em todos os divisores efetivos de grau dois. Ele é isomorfo a $\mathbb{P}^2_k$ porque as formas binárias homogêneas de grau dois módulo escalar não nulo formam um espaço vetorial tridimensional cuja projetivização é um plano projetivo com coordenadas $[a:b:c]$.

**Contraexemplo.** Em uma curva elíptica $E$ com origem $O$, os divisores $[P]$ e $[Q]$ para $P\neq Q$ têm ambos grau um, mas não são linearmente equivalentes. Isso permite definir a estrutura de grupo em $E$ declarando $P\sim Q$ em $\operatorname{Pic}^0$ após subtrair o ponto base $O$, o que produz um grupo não trivial. Mais diretamente, se $[P]-[Q]=(f)$ então $f$ teria um zero simples e um polo simples, definindo uma aplicação de grau um $E\to\mathbb{P}^1$ e forçando $E\cong\mathbb{P}^1$, uma contradição.

**Erro comum.** Um estudante pode supor que $\operatorname{Pic}^0(C)$ é trivial porque qualquer divisor pode ser movido para qualquer outro divisor do mesmo grau. Isso é verdade em $\mathbb{P}^1$, mas falso em curvas de gênero positivo, onde a dimensão de $\operatorname{Pic}^0(C)$ é o gênero $g$. Além disso, não se deve confundir equivalência linear com igualdade de divisores: em $\mathbb{P}^1$ os divisores $[0]$ e $[\infty]$ são distintos como somas formais, mas são linearmente equivalentes porque $(t)=[0]-[\infty]$.

## Conceitos relacionados

Esta aula se apoia em divisores de Weil, divisores de Cartier e funções racionais. Ela dá suporte ao teorema de Riemann-Roch, à lei de grupo em curvas elípticas e à geometria dos sistemas lineares em curvas.
