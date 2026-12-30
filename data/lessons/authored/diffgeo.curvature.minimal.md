# Subvariedades mínimas e curvatura média

Subvariedades mínimas são pontos críticos da área. Para uma superfície no espaço euclidiano, sua curvatura média se anula, de modo que as curvaturas principais ocorrem em pares opostos e a curvatura gaussiana é não positiva.

## Definição

Uma subvariedade suave $\Sigma^k\subseteq M^n$ é mínima se seu vetor curvatura média
$$H=\frac1k\operatorname{tr}_g\mathrm{II}=\frac1k\sum_{a=1}^k\mathrm{II}(e_a,e_a)$$
se anula em todo ponto, onde $e_1,\dots,e_k$ é um referencial ortonormal tangente. Para uma hipersuperfície, isso é equivalente a $\operatorname{tr}S=\sum k_i=0$. Equivalentemente, para toda variação normal suave $V$ de suporte compacto, a primeira variação da área satisfaz $\delta A(V)=0$. A minimalidade é uma condição local sobre a segunda forma fundamental; a minimalidade global da área é uma propriedade diferente.

## Teorema e demonstração

**Teorema.** Uma subvariedade é mínima se e somente se a primeira variação da área se anula para todas as variações normais de suporte compacto. Para uma superfície mínima no espaço euclidiano com curvaturas principais $k_1,k_2$, tem-se $k_2=-k_1$, logo $K=k_1k_2=-k_1^2\le0$. O catenoide e o helicoide são superfícies mínimas em $\mathbb R^3$. Uma hipersuperfície mínima em $\mathbb R^n$ tem a soma de suas $n-1$ curvaturas principais igual a zero.

**Esboço da demonstração.** Seja $F(t,s)$ uma variação normal com campo de variação $V$ de suporte compacto. Derivando o integrando da área em relação a $t$ em $t=0$, obtém-se
$$\frac d{dt}\Big|_{t=0}A(F_t)=-\int_\Sigma\langle H,V\rangle\,dA.$$
O integrando vem da variação do elemento de volume e do termo de curvatura média; o termo de divergente se integra a zero porque $V$ tem suporte compacto. Assim, a primeira variação se anula para todo $V$ exatamente quando $H=0$. Para uma superfície, $H=(k_1+k_2)/2=0$ força $k_2=-k_1$, logo $K=\det S=-k_1^2$. Para uma hipersuperfície de dimensão $k$, a condição de traço é a soma das $k=n-1$ curvaturas principais.

## Exemplo resolvido

O catenoide com parâmetro de cintura $a$ tem parametrização
$$X(u,v)=(a\cosh(v/a)\cos u,\ a\cosh(v/a)\sin u,\ v).$$
Suas curvaturas principais são $\pm1/(a\cosh^2(v/a))$. Na cintura $v=0$ com $a=2$, elas são $1/2$ e $-1/2$, logo a curvatura média é 0, a curvatura gaussiana é $K=(1/2)(-1/2)=-1/4$, e a norma ao quadrado da segunda forma fundamental é $(1/2)^2+(-1/2)^2=1/2$.

## Contraexemplo

A esfera de raio $R$ tem curvaturas principais $1/R$ e $1/R$, logo sua curvatura média é $1/R\ne0$ e ela não é mínima. O cilindro de raio $R$ tem curvaturas principais $1/R$ e 0, logo sua curvatura média é $1/(2R)\ne0$; sua curvatura gaussiana é zero, mas ele não é uma superfície mínima. Assim, curvatura gaussiana nula e minimalidade são condições diferentes.

## Equívocos comuns

Mínima não significa plana: o catenoide tem curvatura gaussiana negativa não nula e é mínima. Por outro lado, um cilindro é plano, mas não é mínimo. Para uma hipersuperfície mínima de dimensão pelo menos três, as curvaturas principais não precisam ocorrer em pares opostos; apenas sua soma se anula.

## Conceitos relacionados

Baseia-se na segunda forma fundamental e na equação das superfícies mínimas. Conduz à estabilidade de superfícies mínimas, ao problema de Plateau e à geometria calibrada.
