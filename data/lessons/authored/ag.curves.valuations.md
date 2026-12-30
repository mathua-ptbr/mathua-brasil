# Valorações e anéis locais em curvas

Em uma curva lisa, o anel local em um ponto é um anel de valoração discreta, de modo que toda função racional não nula tem aí uma ordem de anulamento inteira. As valorações transformam a multiplicação de funções em adição de ordens e fornecem os dados locais necessários para formar divisores principais. O cancelamento faz com que a valoração de uma soma seja pelo menos o mínimo das duas ordens, com possibilidade de desigualdade estrita quando os termos dominantes se cancelam.

## Definições e hipóteses

Seja $C$ uma curva projetiva lisa sobre um corpo algebricamente fechado $k$ e seja $P\in C$ um ponto fechado. O anel local $\mathcal{O}_{C,P}$ é um anel de valoração discreta com ideal maximal gerado por um uniformizante $t_P$. Toda função racional não nula $f\in k(C)^\times$ pode ser escrita localmente como
$$f=t_P^{m}u$$
com $m\in\mathbb{Z}$ e $u\in\mathcal{O}_{C,P}^\times$ uma unidade.

**Definição.** O inteiro $m$ é a valoração ou ordem de anulamento $v_P(f)$. Se $m>0$, então $f$ tem um zero de ordem $m$ em $P$; se $m<0$, então $f$ tem um polo de ordem $-m$; se $m=0$, então $f$ é um valor regular não nulo em $P$. A valoração satisfaz
$$v_P(fg)=v_P(f)+v_P(g),\qquad v_P(f+g)\ge\min\{v_P(f),v_P(g)\}.$$
O anel local é $\{f\in k(C):v_P(f)\ge0\}$ e seu ideal maximal é $\{f:v_P(f)\ge1\}$.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva projetiva lisa. Para toda função racional não nula $f\in k(C)^\times$, o conjunto dos pontos em que $v_P(f)\neq0$ é finito, e
$$\sum_{P\in C} v_P(f)=0.$$
Além disso, toda valoração discreta de $k(C)$ trivial sobre $k$ surge como $v_P$ para um único ponto fechado $P\in C$.

**Esboço da demonstração.** Escreva $f$ como quociente de duas funções regulares não nulas $a/b$ em um aberto afim $U$ que contém todos os pontos, exceto um número finito deles. Na curva afim lisa $U$, o lugar dos zeros de $a$ é finito ou vazio, a menos que $a=0$, e o mesmo vale para $b$. Logo $v_P(f)=0$ fora de um número finito de pontos. Para provar a fórmula da soma nula, veja $f:C\to\mathbb{P}^1$ como um morfismo finito de grau $n=[k(C):k(f)]$. A fibra sobre 0 consiste nos zeros contados com multiplicidades que somam $n$, e a fibra sobre $\infty$ consiste nos polos contados com multiplicidades que também somam $n$. Assim, a ordem total dos zeros é igual à ordem total dos polos. A bijeção entre pontos fechados e valorações discretas usa o fecho integral do anel local em $P$ e o fato de que um anel local regular de curva tem uma única valoração discreta. Essa derivação conecta as ordens locais com os graus globais das fibras.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Na reta projetiva $\mathbb{P}^1_k$ com coordenada $t=x_1/x_0$, tome a função racional
$$f(t)=t^2(t-1)^{-1}.$$
Em $P=0$, a coordenada local é $t$ e $t-1$ é uma unidade, logo $v_0(f)=2$. Em $P=1$, a coordenada local é $t-1$, enquanto $t^2$ é uma unidade, logo $v_1(f)=-1$, um polo simples. Perto do infinito, use a coordenada $s=1/t$. Substituindo $t=1/s$ em $f(t)=t^2/(t-1)$, obtém-se $f=(1/s^2)/((1-s)/s)=1/(s(1-s))$. Assim, no infinito $s=0$, a ordem é $-1$, outro polo simples. A soma total das valorações é $2-1-1=0$, como o teorema prevê.

**Contraexemplo.** A desigualdade $v_P(f+g)\ge\min(v_P(f),v_P(g))$ pode ser estrita. Em $P=0$ sobre $\mathbb{A}^1_k$, tome $f=t$ e $g=-t+t^2$. Ambas têm valoração um, mas $f+g=t^2$ tem valoração dois. Os termos lineares dominantes se cancelaram, produzindo um zero de ordem mais alta. Portanto, não se pode afirmar igualdade em geral.

**Erro comum.** Um estudante pode somar as ordens de anulamento de $f$ e $g$ ao formar $f+g$, ou esquecer que uma função racional tem polos além de zeros. As valorações são aditivas apenas sob multiplicação e divisão, nunca sob adição; para somas, o mínimo é uma cota inferior, com possível cancelamento. Além disso, uma função racional em uma curva projetiva deve ter a ordem total dos zeros igual à ordem total dos polos, de modo que um divisor com contagens de zeros e polos desemparelhadas não pode ser principal.

## Conceitos relacionados

Esta aula se apoia em anéis locais de variedades e curvas lisas. Ela prepara divisores de Weil, divisores principais, diferenciais canônicas e o teorema de Riemann-Roch.
