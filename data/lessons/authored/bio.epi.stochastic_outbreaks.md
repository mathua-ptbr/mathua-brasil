# Surtos por processo de ramificação e probabilidade de extinção

No início de um surto, quando quase todos são suscetíveis, os casos podem ser aproximados por um processo de ramificação de Galton-Watson. Cada indivíduo infectado produz um número aleatório de casos secundários de acordo com uma distribuição de descendência. Mesmo quando o número médio de descendentes excede um, um surto pode se extinguir por acaso; a probabilidade de extinção é o menor ponto fixo da função geradora de probabilidades da descendência.

## Hipóteses do modelo

Seja $X$ o número de infecções secundárias produzidas por um indivíduo infeccioso, com função de probabilidade $p_k=P(X=k)$ e média $R_0=E[X]$. Suponha que as gerações sejam discretas, que os descendentes de cada caso sejam independentes e que o tamanho da população seja grande o suficiente para que o esgotamento de suscetíveis seja desprezível durante a ramificação inicial. A função geradora de probabilidades é $G(s)=\sum_{k\ge 0}p_k s^k$ para $s\in[0,1]$. A probabilidade de extinção $q$ é a menor solução de $q=G(q)$ em $[0,1]$; se $R_0\le 1$ então $q=1$ e se $R_0>1$ então $q<1$. A distribuição geométrica de descendência com média $R_0$ tem $p_k=\frac{1}{1+R_0}\left(\frac{R_0}{1+R_0}\right)^k$ para $k=0,1,2,\dots$ e $G(s)=\frac{1}{1+R_0-R_0s}$.

## Processo de ramificação de Galton-Watson

Em um processo de Galton-Watson, seja $Z_n$ o número de casos na geração $n$ com $Z_0=1$. Dado $Z_n$, cada um dos $Z_n$ casos produz independentemente descendentes com distribuição $p_k$, de modo que $Z_{n+1}=\sum_{i=1}^{Z_n}X_i$. A média satisfaz $E[Z_n]=R_0^n$ com $R_0=E[X]$. Se $R_0<1$ então $E[Z_n]\to 0$ e a extinção ocorre com probabilidade um. Se $R_0>1$ então $E[Z_n]\to\infty$, mas a extinção ainda pode ocorrer com probabilidade positiva, pois as gerações iniciais podem se extinguir. A função geradora de $Z_n$ é a composição n-vezes $G_n(s)=G(G_{n-1}(s))$ e a probabilidade de extinção é o limite de $G_n(0)$ quando $n\to\infty$.

## Dedução

### Probabilidade de extinção e distribuição de descendência

Seja $q$ a probabilidade de que um processo de ramificação descendente de um caso eventualmente se extinga. Condicionado ao primeiro caso produzir $k$ descendentes, todas as $k$ linhagens descendentes devem se extinguir, o que ocorre com probabilidade $q^k$. Fazendo a média sobre $k$, obtém-se $q=\sum p_k q^k=G(q)$. A solução trivial $q=1$ sempre satisfaz a equação. Para $R_0>1$ existe uma única segunda raiz $q_*\in(0,1)$ e ela é a probabilidade biológica de extinção; a derivada de $G$ em um é $R_0$, então o ponto fixo em um é repulsivo quando $R_0>1$. Para a distribuição geométrica $G(q)=\frac{1}{1+R_0-R_0q}$, resolver $q(1+R_0-R_0q)=1$ dá $R_0q^2-(1+R_0)q+1=0=(q-1)(R_0q-1)$. As raízes são $q=1$ e $q=1/R_0$, então para $R_0>1$ a probabilidade de extinção é $q=1/R_0$ e a probabilidade de surto é $1-1/R_0$.

## Cálculos com descendência geométrica

Para descendência geométrica com média $R_0$, as probabilidades são $p_0=\frac{1}{1+R_0}$ e $p_k=p_0\left(\frac{R_0}{1+R_0}\right)^k$. A probabilidade de produzir exatamente $k$ casos secundários é $p_k=\frac{1}{1+R_0}\left(\frac{R_0}{1+R_0}\right)^k$. A probabilidade de nenhum caso secundário é $p_0=\frac{1}{1+R_0}$, que é maior que $e^{-R_0}$ para descendência de Poisson quando $R_0$ é grande. As probabilidades somam um porque é uma série geométrica de razão $R_0/(1+R_0)<1$. Em termos percentuais, $P(X=0)=100/(1+R_0)$ quando $R_0$ é expresso como decimal, ou $P(X=0)=10000/(100+R_{0,pct})$ se $R_{0,pct}=100R_0$.

## Exemplo resolvido

Considere uma distribuição geométrica de descendência com média $R_0=2.5$. A probabilidade de extinção é $q=1/R_0=1/2.5=0.4$, então há 40 por cento de chance de o surto se extinguir e 60 por cento de chance de ele se estabelecer. A probabilidade de zero casos secundários é $p_0=1/(1+2.5)=1/3.5\approx 0.2857$, ou 28,57 por cento. A probabilidade de exatamente dois casos secundários é $p_2=\frac{1}{3.5}\left(\frac{2.5}{3.5}\right)^2=\frac{1}{3.5}\cdot\frac{6.25}{12.25}\approx 0.1458$, ou 14,58 por cento. A média é $R_0=2.5$ e a função geradora satisfaz $G(0.4)=1/(1+2.5-2.5\cdot 0.4)=1/2.5=0.4$, confirmando o ponto fixo.

## Contraexemplo e limitações

A aproximação por ramificação despreza o esgotamento de suscetíveis, então ela descreve o risco de surto inicial e não o tamanho final total. Para uma população finita, a probabilidade de extinção pode ser maior que a fórmula de ramificação quando o surto cresce o suficiente para esgotar os suscetíveis, mas o evento de extinção inicial é bem capturado. As distribuições de descendência não são determinadas unicamente pela média $R_0$: uma distribuição de Poisson com média 2,5 tem $p_0$ e probabilidade de extinção diferentes de uma geométrica. Usar a fórmula geométrica $1/R_0$ para uma doença com uma distribuição de descendência diferente é um erro de modelagem. Por fim, se $R_0\le 1$ a fórmula $1/R_0$ seria pelo menos um e não é a probabilidade de extinção; o valor correto é um.

### Erro comum

Os estudantes frequentemente dizem que, quando $R_0>1$, um surto é certo. O processo de ramificação mostra uma probabilidade positiva de extinção mesmo para transmissão supercrítica, porque os casos iniciais podem, por acaso, produzir zero descendentes. Outro erro é tomar a maior raiz da equação de ponto fixo; para descendência geométrica as raízes são $1/R_0$ e 1, e 1 é trivial. Por fim, eles podem esquecer de converter entre $R_0$ como porcentagem e como decimal ao calcular $1/(1+R_0)$.

## Conceitos relacionados

Esta aula se baseia no limiar de R0 e em funções geradoras de probabilidades. Ela se conecta à avaliação de risco de surtos, à superpropagação e à modelagem epidêmica estocástica.
