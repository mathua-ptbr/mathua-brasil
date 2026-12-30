# Explosões e divisores excepcionais

A explosão substitui um ponto ou uma subvariedade pelo espaço de direções que apontam para ele, criando um divisor excepcional que registra a informação tangente limite. É a modificação básica usada para resolver a indeterminação de aplicações racionais e para separar ramos de curvas singulares. Longe do centro a explosão é um isomorfismo, enquanto sobre o centro o novo lugar excepcional tem geometria de codimensão um positiva.

## Definições e hipóteses

Seja $k$ um corpo e considere o espaço afim $n$-dimensional $\mathbb{A}^n_k$ com coordenadas $x_1,\dots,x_n$. A explosão de $\mathbb{A}^n_k$ na origem é o fecho em $\mathbb{A}^n_k\times\mathbb{P}^{n-1}_k$ do gráfico da aplicação racional
$$\pi_1:\mathbb{A}^n_k\dashrightarrow\mathbb{P}^{n-1}_k,\qquad (x_1,\dots,x_n)\mapsto[x_1:\dots:x_n].$$
Ela é descrita pelas equações $x_i y_j-x_j y_i=0$ para todos $i,j$, onde $y_1,\dots,y_n$ são coordenadas homogêneas em $\mathbb{P}^{n-1}_k$.

**Definição.** A explosão é coberta por $n$ cartas afins padrão $U_i$ onde $y_i\neq0$. Em $U_i$ define-se $u_j=x_j/x_i$ para $j\neq i$, de modo que a carta é isomorfa a $\mathbb{A}^n_k$ com coordenadas $x_i,u_j$. O divisor excepcional é a imagem inversa da origem, $E=\{x_i=0\text{ em toda carta}\}$, e é isomorfo a $\mathbb{P}^{n-1}_k$. O morfismo $\pi:\operatorname{Bl}_0\mathbb{A}^n_k\to\mathbb{A}^n_k$ é a projeção $(x,y)\mapsto x$.

## Teorema e demonstração

**Teorema.** Explodir a origem em $\mathbb{A}^n_k$ produz uma variedade lisa $\operatorname{Bl}_0\mathbb{A}^n_k$ coberta por $n$ cartas afins, e a projeção $\pi$ é um isomorfismo sobre $\mathbb{A}^n_k\setminus\{0\}$. O divisor excepcional $E\cong\mathbb{P}^{n-1}_k$ é um divisor liso com fibrado normal $\mathcal{O}_{\mathbb{P}^{n-1}}(-1)$ quando definido como o fibrado de retas tautológico, e a restrição de $\pi$ a $E$ é a aplicação constante na origem. Para uma curva irredutível $C\subset\mathbb{A}^n_k$ que passa pela origem com multiplicidade $m$, a transformada estrita $\widetilde{C}$ encontra $E$ em pontos que contam as direções tangentes distintas, com número de interseção total $m$.

**Esboço da demonstração.** Na carta $U_i$ as equações $x_j=x_i u_j$ e $y_j/y_i=u_j$ resolvem as equações de incidência e identificam a carta com coordenadas polinomiais $x_i,u_j$. Isso prova a lisura e a cobertura por cartas afins. Se $x\neq0$, então $[x]\in\mathbb{P}^{n-1}$ é determinado de forma única, logo $\pi$ é um isomorfismo fora da origem. Sobre $x=0$ as equações não impõem restrição alguma a $y$, então a fibra é todo o $\mathbb{P}^{n-1}$, que é $E$. Para uma curva parametrizada por $t\mapsto x(t)$ com termos dominantes $t^{\alpha} v$ e ordem $\alpha$, a aplicação de direções $[x(t)]$ tende a $[v]$, e as coordenadas da transformada estrita $x_i$ se anulam na ordem da multiplicidade. Essa derivação explica como a fibra excepcional armazena o cone tangente do centro.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Exploda a cúspide $C=V(y^2-x^3)$ na origem em $\mathbb{A}^2_k$. Na carta $U_x$ com $y=xv$ a transformada total da equação é
$$x^2v^2-x^3=x^2(v^2-x)=0.$$
O divisor excepcional $x=0$ aparece com multiplicidade dois, e a transformada estrita é $v^2-x=0$, que é lisa. A transformada estrita encontra $E=\{x=0\}$ onde $v^2=0$, um único ponto com multiplicidade dois. Assim, uma explosão resolve a singularidade da cúspide e substitui o ponto singular por um único ponto na curva excepcional.

**Contraexemplo.** A explosão de $\mathbb{A}^2_k$ na origem não é isomorfa a $\mathbb{A}^2_k$. Sua fibra sobre a origem é a reta projetiva $E\cong\mathbb{P}^1_k$ contendo infinitos pontos sobre um corpo infinito, enquanto um morfismo que fosse um isomorfismo sobre a origem teria um único ponto na pré-imagem. Além disso, a explosão não é afim, pois $E$ é uma curva completa dentro dela. Assim, uma modificação birracional pode alterar substancialmente a variedade no centro.

**Erro comum.** Um equívoco frequente é pensar que o divisor excepcional da explosão em um ponto é um ponto ou que a explosão simplesmente apaga o ponto singular. Em dimensão dois o divisor excepcional é uma reta projetiva, e em dimensão geral $n$ é o espaço projetivo $(n-1)$-dimensional. Após a explosão, o ponto singular é substituído por todo um espaço projetivo de direções, enquanto a transformada estrita preserva o comportamento limite dos ramos.

## Conceitos relacionados

Esta aula se apoia em aplicações racionais, variedades afins e espaços projetivos. Ela dá suporte à resolução de singularidades, às multiplicidades de interseção e à geometria birracional de superfícies.
