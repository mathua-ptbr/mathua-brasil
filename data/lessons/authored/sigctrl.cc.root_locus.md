# Regras de Evans para o lugar das raízes e assíntotas

O lugar das raízes traça as posições dos polos de malha fechada à medida que um único parâmetro de ganho varia de zero a infinito. As regras de Evans determinam os pontos de início e fim dos ramos, as assíntotas e os segmentos sobre o eixo real sem resolver repetidamente as raízes. As condições de ângulo e de módulo permitem verificações quantitativas em pontos selecionados e explicam como o ganho de realimentação desloca os polos em direção à instabilidade ou para longe dela.

## Definição

Para um sistema com realimentação unitária e função de transferência de malha aberta $K L(s)$, em que $L(s)$ é uma função racional de grau $n$ no denominador e $m$ no numerador, o lugar das raízes é o conjunto dos $s$ que satisfazem $1+K L(s)=0$ para $K\ge0$. Essa equação complexa se separa na condição de ângulo $\angle L(s)=(2k+1)180^\circ$ e na condição de módulo $K=1/|L(s)|$. Há $n$ ramos, começando nos $n$ polos de malha aberta para $K=0$ e terminando nos $m$ zeros de malha aberta ou no infinito quando $K\to\infty$. As $n-m$ assíntotas têm centróide $\sigma_a=(\sum p_i-\sum z_i)/(n-m)$ e ângulos $(2k+1)180^\circ/(n-m)$ para $k=0,\dots,n-m-1$.

## Centróide das assíntotas

A soma dos polos de malha aberta menos a soma dos zeros de malha aberta, dividida pela diferença entre suas quantidades, localiza o ponto de interseção comum de todas as assíntotas. Para polos em 0, $-p$ e $-q$ com um zero em $-z$, o centróide é $\sigma_a=(0-p-q+z)/(3-1)$. Deslocar o zero mais para a esquerda reduz o numerador e desloca o centróide para a esquerda; acrescentar um polo o desloca para a esquerda na medida do polo sempre que a diferença entre as quantidades mudar de acordo.

## Ângulos das assíntotas e número de ramos

Se houver $q=n-m$ polos a mais do que zeros, $q$ ramos vão para o infinito ao longo de raios igualmente espaçados em ângulos $(2k+1)180^\circ/q$. O índice do ramo $k$ varia de zero a $q-1$. Para $q=3$ os ângulos são $60^\circ$, $180^\circ$ e $300^\circ$; para $q=4$ são $45^\circ$, $135^\circ$, $225^\circ$ e $315^\circ$. Mais assíntotas reduzem o espaçamento angular entre ramos adjacentes.

## Condição de módulo no eixo real

Em qualquer ponto real $s=-r$ sobre o lugar das raízes, a condição de módulo determina o ganho $K=1/|L(-r)|$. Para $L(s)=1/[(s+p)(s+q)]$ com $r>p,q$, isso é $K=|(-r+p)(-r+q)|=(r-p)(r-q)$. Um ponto real pertence ao lugar das raízes somente quando também satisfaz a condição de ângulo, que exige um número ímpar de polos e zeros reais de malha aberta à sua direita ao longo do eixo real.

## Dedução

Substitua $L(s)=N(s)/D(s)$ em $1+KL(s)=0$ para obter $D(s)+KN(s)=0$. Em $K=0$ as raízes são os polos $D(s)=0$; quando $K\to\infty$ os primeiros $m$ ramos terminam nos zeros $N(s)=0$ e as $n-m$ raízes restantes crescem como $(-K)^{1/(n-m)}$ vezes a razão dos coeficientes líderes. Igualando os termos de maior grau $s^n+K s^m=0$ obtêm-se os ângulos assintóticos $(2k+1)180^\circ/(n-m)$. Dividindo os termos de ordem seguinte determina-se o centróide. Escrever a equação complexa na forma polar fornece as condições de módulo e de ângulo separadamente.

## Exemplo resolvido

Para polos de malha aberta em 0, $-2$ e $-6$ com um zero em $-4$, o centróide é $(0-2-6+4)/(3-1)=(-4)/2=-2{,}00$. Com $n=4$ e $m=1$, há 3 assíntotas e o ramo $k=1$ tem ângulo $(2\times1+1)180^\circ/3=180{,}00^\circ$. Para $L(s)=1/[(s+2)(s+5)]$ no ponto real $s=-8$, a condição de módulo dá $K=(8-2)(8-5)=6\times3=18$.

## Contraexemplo

Pode-se supor que as assíntotas sempre partem da origem. Para polos de malha aberta em 0, $-2$ e $-4$ sem zeros, o centróide é $(0-2-4)/3=-2{,}00$, e não zero, de modo que as três assíntotas se encontram em $s=-2$. De modo semelhante, se houver zeros o centróide se desloca em direção a eles; ignorar os zeros fornece o ponto de interseção errado e posiciona incorretamente os ramos assintóticos.

### Erro comum

Erros comuns incluem usar o número de zeros como número de ramos em vez do número de polos, esquecer o denominador $(n-m)$ no centróide e misturar graus com radianos na fórmula do ângulo. Outra armadilha frequente é esquecer que ramos complexos ocorrem em pares conjugados para coeficientes reais, o que reduz à metade o número de ramos do semiplano superior desenhados de forma independente.

## Conceitos relacionados

Esta aula se apoia no critério algébrico de estabilidade de Routh-Hurwitz e em Polos, zeros e resposta em frequência geométrica. Ela prepara Margem de ganho, margem de fase e robustez e Compensadores avanço e atraso no domínio da frequência.
