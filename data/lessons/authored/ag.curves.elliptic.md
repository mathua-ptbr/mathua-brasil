# Curvas elípticas como variedades de grupo

Uma curva elíptica é uma curva projetiva lisa de gênero um juntamente com um ponto de origem escolhido. Seu grupo de classes de divisores de grau zero acaba sendo isomorfo à própria curva, dotando-a de uma lei de grupo algébrica. Em coordenadas de Weierstrass essa lei se torna a construção da corda-tangente, e os pontos de torção têm uma estrutura de grupo completamente explícita sobre corpos algebricamente fechados de característica zero.

## Definições e hipóteses

Seja $k$ um corpo algebricamente fechado de característica diferente de 2 e de 3. Uma curva elíptica sobre $k$ é uma curva projetiva lisa $E$ de gênero um equipada com um ponto racional $O\in E$ como origem. Na forma de Weierstrass, ela é o fecho projetivo liso de
$$y^2=x^3+ax+b,\qquad a,b\in k,\quad \Delta=-16(4a^3+27b^2)\neq0,$$
com $O=[0:1:0]$ o ponto no infinito.

**Definição.** A lei de grupo em $E(k)$ é definida declarando-se $P+Q=R$ quando o divisor $[P]+[Q]-[R]-[O]$ é principal. Equivalentemente, para três pontos $P,Q,R$ situados sobre uma reta, a soma $P+Q+R=O$ no grupo, e para uma reta tangente o ponto de tangência é contado duas vezes. O inverso de $P$ é o terceiro ponto de interseção da reta vertical por $P$ com $E$, e $O$ é o elemento neutro.

## Teorema e demonstração

**Teorema.** Seja $E$ uma curva elíptica sobre um corpo algebricamente fechado $k$ de característica diferente de 2 e de 3 (e, para os enunciados de torção, de característica zero ou prima a $n$). Então:
1. A aplicação $P\mapsto [P]-[O]$ identifica $E(k)$ bijetivamente com $\operatorname{Pic}^0(E)$, de modo que a regra da corda-tangente torna $E(k)$ um grupo abeliano.
2. Para todo inteiro $n\ge1$, o subgrupo de $n$-torção satisfaz $E[n]\cong(\mathbb{Z}/n\mathbb{Z})^2$, logo tem $n^2$ pontos sobre $k$.
3. O divisor canônico de $E$ é principal, e uma forma diferencial holomorfa não nula $\omega$ em $E$ satisfaz $\operatorname{div}(\omega)=0$.
4. O grau da aplicação de multiplicação por $n$, $[n]:E\to E$, é $n^2$.

**Esboço da demonstração.** Para uma curva lisa de gênero um, Riemann-Roch fornece $l(D)=d$ para todo divisor de grau $d>0$, e $l(0)=1$. Para identificar $E(k)$ com $\operatorname{Pic}^0(E)$, seja $D$ uma classe de grau zero. Então $\deg(D+[O])=1>0$, de modo que Riemann-Roch fornece $l(D+[O])=1$: existe um único divisor efetivo $P$ na classe de $D+[O]$, logo $D\sim[P]-[O]$. O divisor $n[P]-n[O]$ é principal precisamente quando $[P]-[O]$ é $n$-torção nessa lei de grupo. Em característica zero ou característica prima a $n$, a multiplicação por $n$ é uma isogenia separável finita de grau $n^2$, pois sua aplicação induzida no espaço tangente unidimensional é a multiplicação por $n$; portanto seu núcleo $E[n]$ tem $n^2$ pontos sobre um corpo algebricamente fechado. Essa dedução liga a lei de grupo às classes de divisores e explica a contagem $n^2$ de torção.

A aplicação de Abel-Jacobi também mostra que um morfismo de curvas elípticas que preserva a origem é um homomorfismo de grupos.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Considere a curva elíptica $E:y^2=x^3-x$ sobre $\mathbb{C}$, com origem $O=[0:1:0]$. O ponto $P=(0,0)$ pertence a $E$. A reta tangente em $P$ é calculada a partir do gradiente de $F=y^2-x^3+x$: em $(0,0)$ a parte linear é $dx$, logo a reta tangente é $x=0$. Intersectando $x=0$ com $E$ obtém-se $y^2=0$ em $P$ com multiplicidade dois e o ponto $O$ no infinito. Assim, a reta encontra $E$ em $P,P,O$, de modo que, pela lei da corda-tangente, $2P+O=O$, logo $2P=O$ e $P$ é um ponto de ordem dois. As três raízes de $x^3-x=x(x-1)(x+1)$ fornecem três pontos de ordem dois: $(0,0),(1,0),(-1,0)$.

**Contraexemplo.** Uma cúbica plana singular, como a curva nodal $y^2=x^2(x+1)$, não é uma curva elíptica. Sua normalização é $\mathbb{P}^1$ de gênero zero, e os pontos lisos da cúbica nodal formam um grupo isomorfo ao grupo multiplicativo $\mathbb{G}_m$, e não uma variedade abeliana completa. A construção da corda-tangente não consegue produzir uma lei de grupo na curva singular inteira porque o nó precisa ser excluído. Tanto a lisura quanto o gênero um são necessários.

**Erro comum.** Os estudantes frequentemente pensam que qualquer cúbica plana é uma curva elíptica ou que a lei de grupo é uma estrutura extra independente da escolha da origem. Uma cúbica singular não é elíptica, e mudar a origem altera a lei de grupo por uma translação, que é um isomorfismo de grupos algébricos, mas não o mesmo elemento neutro. Além disso, sobre um corpo de característica $p$, a contagem de torção $n^2$ exige que $p$ não divida $n$; aplicações de multiplicação inseparáveis têm menos pontos de torção primos à potência distintos.

## Conceitos relacionados

Esta aula se apoia em Riemann-Roch, classes de divisores e curvas de gênero um. Ela é fundamental para a criptografia de curvas elípticas, formas modulares e teoria da interseção em superfícies aritméticas.
