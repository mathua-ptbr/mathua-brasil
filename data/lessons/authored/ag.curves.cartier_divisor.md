# Divisores de Cartier e fibrados de retas

Os divisores de Cartier descrevem divisores localmente por meio de funções racionais únicas, tornando-os compatíveis com fibrados de retas e trivializações locais. Sobre uma curva lisa, eles coincidem com os divisores de Weil, mas em variedades singulares os divisores de Weil podem não ser de Cartier porque um anel local pode não ser fatorial. O fibrado de retas associado a um divisor transforma equivalência linear em isomorfismo de feixes invertíveis.

## Definições e hipóteses

Seja $X$ uma curva projetiva lisa sobre um corpo algebricamente fechado $k$. Um divisor de Cartier sobre $X$ é dado por uma cobertura $\{U_i\}$ de $X$ e funções racionais $f_i\in k(X)^\times$ tais que $f_i/f_j$ é uma função regular que não se anula em $U_i\cap U_j$. Dois desses dados definem o mesmo divisor de Cartier quando diferem por uma unidade global em cada interseção.

**Definição.** O divisor de Cartier representado por $\{(U_i,f_i)\}$ é localmente o divisor de $f_i$; sobre uma curva lisa, isso coincide com o divisor de Weil $\sum_P v_P(f_i)P$ em cada $U_i$. O fibrado de retas associado $\mathcal{O}_X(D)$ tem funções de transição $g_{ij}=f_j/f_i$ e seções locais obtidas multiplicando por $f_i$. Um divisor de Cartier é principal se é globalmente representado por uma única função racional, e efetivo se suas funções definidoras locais satisfazem $f_i\in\mathcal{O}_{U_i}$.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado. Então:
1. Os divisores de Cartier sobre $C$ coincidem com os divisores de Weil, e o homomorfismo de grau se estende a esse grupo.
2. Existe uma bijeção entre as classes de equivalência linear de divisores de Cartier e as classes de isomorfismo de feixes invertíveis (fibrados de retas) sobre $C$.
3. O grau de $\mathcal{O}_C(D)$ é igual a $\deg D$, e $H^0(C,\mathcal{O}_C(D))\cong L(D)=\{f\in k(C)^\times:\operatorname{div}(f)+D\ge0\}\cup\{0\}$.
4. Para a reta projetiva, todo fibrado de retas é isomorfo a $\mathcal{O}_{\mathbb{P}^1}(n)$ para um único inteiro $n$, e $h^0(\mathbb{P}^1,\mathcal{O}(n))=n+1$ para $n\ge0$ e 0 para $n<0$.

**Esboço da demonstração.** Sobre uma curva lisa, todo anel local é um anel de valoração discreta, logo um domínio de ideais principais. Um divisor de Weil com suporte em um conjunto finito de pontos fornece equações locais $t_P^{n_P}$ em vizinhanças pequenas, e estas definem um divisor de Cartier ao se escolher uma cobertura aberta finita que separa os pontos. As funções de transição de um divisor de Cartier satisfazem a relação de cociclo, de modo que colam um fibrado de retas; reciprocamente, um fibrado de retas com trivializações locais escolhidas fornece funções de transição e, portanto, equações racionais locais que definem um divisor de Cartier. A equivalência linear corresponde à multiplicação por uma função racional global, que é um isomorfismo dos fibrados de retas associados. As seções de $\mathcal{O}(D)$ são funções racionais cujos polos são limitados por $D$, o que dá $L(D)$. Sobre $\mathbb{P}^1$, o divisor $n\cdot[\infty]$ dá $\mathcal{O}(n)$ com seções dadas por polinômios homogêneos de grau $n$, de dimensão $n+1$. Essa dedução mostra como a aritmética de divisores se torna cohomologia de feixes.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre $\mathbb{P}^1_k$, tome o divisor de Cartier $D=3[\infty]$, definido na carta $x_0\neq0$ pela função 1 e na carta $x_1\neq0$ pela função $t^3$, onde $t=x_1/x_0$. A razão de transição $t^3$ é regular e não nula fora de $x_1=0$, o que confirma a descrição local. O fibrado de retas é $\mathcal{O}_{\mathbb{P}^1}(3)$, e
$$H^0(\mathbb{P}^1,\mathcal{O}(3))\cong\langle 1,t,t^2,t^3\rangle$$
tem dimensão $4=3+1$. Um divisor de Cartier $D=[P]+[Q]$ de grau dois tem espaço de seções de dimensão três, gerado por funções racionais com polos no máximo simples em $P,Q$ e limitadas no infinito.

**Contraexemplo.** Sobre uma curva singular, um divisor de Weil não precisa ser de Cartier. Para a cúbica nodal $C=V(y^2-x^2(x+1))$ na origem, o anel local $\mathcal{O}_{C,0}$ não é um domínio de fatoração única e seu ideal maximal $(x,y)$ tem altura um, mas não é principal. Como o grupo de classes local é não trivial, um divisor de Weil com suporte no nó não pode ser prescrito por uma única equação local: o ideal $(x,y)$ define um feixe coerente de posto um que não é invertível localmente, de modo que o divisor de Weil correspondente não é de Cartier. A lisura é a hipótese que faz com que Weil e Cartier coincidam.

**Erro comum.** Os estudantes frequentemente supõem que todo divisor de Weil é de Cartier em qualquer variedade e, portanto, que todo feixe reflexivo de posto um é um fibrado de retas. Sobre curvas lisas a igualdade vale, mas em curvas singulares ou em variedades singulares de dimensão superior o grupo de classes local pode ser não nulo. Além disso, é preciso lembrar que $\mathcal{O}(D)$ tem seções globais apenas quando $D$ é efetivo ou tem grau suficientemente grande; um divisor de grau negativo não tem seções não nulas sobre uma curva projetiva.

## Conceitos relacionados

Esta aula se apoia em divisores de Weil e anéis locais. Ela conduz a sistemas lineares, Riemann-Roch, dualidade de Serre e cohomologia de feixes de fibrados de retas sobre curvas.
