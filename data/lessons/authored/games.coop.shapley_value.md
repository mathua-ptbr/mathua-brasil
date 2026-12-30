# Valor de Shapley e contribuições marginais

O valor de Shapley é uma imputação única que satisfaz os axiomas de eficiência, simetria, jogador nulo e aditividade. Ele interpreta o valor de cada jogador como a contribuição marginal média sobre todas as ordens possíveis em que os jogadores podem se juntar à grande coalizão. A fórmula é fundamental para alocação de custos, poder de voto e barganha cooperativa.

## Valor de Shapley a partir das contribuições marginais

Para um jogo com $n$ jogadores, o valor de Shapley do jogador $i$ é
$$\phi_i(v)=\sum_{S\subseteq N\setminus\{i\}}\frac{|S|!(n-|S|-1)!}{n!}\bigl(v(S\cup\{i\})-v(S)\bigr).$$
Para três jogadores, os pesos são $1/3$ para a coalizão vazia, $1/6$ para cada coalizão unitária e $1/3$ para cada par. Um jogo simétrico com $v(\{i\})=0$, todo valor de par $p$ e valor da grande coalizão $V$ fornece
$$\phi_i=\frac13(0)+\frac16(p-0)+\frac16(p-0)+\frac13(V-p)=\frac{p}{3}+\frac{V-p}{3}=\frac{V}{3}.$$
O valor de par $p$ se cancela porque é compartilhado simetricamente e o valor total é dividido igualmente. Por exemplo, com $p=24$ e $V=90$, cada jogador recebe 30.

## Valor de Shapley de um jogo quadrático

Para o jogo $v(S)=a|S|+b|S|^2$, adicionar um jogador a uma coalizão de tamanho $k$ altera o valor em
$$v(S\cup\{i\})-v(S)=a+b\bigl((k+1)^2-k^2\bigr)=a+b(2k+1).$$
Em uma ordenação uniformemente aleatória de $n$ jogadores, o número $k$ de jogadores que precedem o jogador $i$ é uniforme em $0,1,\dots,n-1$. Fazendo a média de $2k+1$, obtém-se
$$\frac1n\sum_{k=0}^{n-1}(2k+1)=n,$$
de modo que o valor de Shapley de cada jogador é $a+bn$. Por exemplo, com $a=10$, $b=2$ e $n=4$, cada jogador recebe $10+2(4)=18$, e os quatro valores somam $72=v(N)$, pois $10(4)+2(16)=72$.

## Linearidade do valor de Shapley

O valor de Shapley é aditivo entre jogos: se o jogador $i$ tem valor $a$ no jogo $v$ e valor $b$ no jogo $w$, então no jogo soma $(v+w)(S)=v(S)+w(S)$ o valor de Shapley é
$$\phi_i(v+w)=\phi_i(v)+\phi_i(w)=a+b.$$
Por exemplo, se $\phi_1(v)=25$ e $\phi_1(w)=18$, então $\phi_1(v+w)=43$. A linearidade decorre imediatamente da fórmula das contribuições marginais, pois as contribuições marginais se somam ponto a ponto sobre as coalizões. Esse axioma é um dos quatro que caracterizam de forma única o valor de Shapley.

## Definição

Para um jogo com utilidade transferível (TU) $v$ sobre o conjunto de jogadores $N$ com $n=|N|$, o valor de Shapley atribui a cada jogador $i$ o número
$$\phi_i(v)=\sum_{S\subseteq N\setminus\{i\}}\frac{|S|!(n-|S|-1)!}{n!}\bigl(v(S\cup\{i\})-v(S)\bigr).$$
Equivalentemente, faz-se a média da contribuição marginal $v(P_i\cup\{i\})-v(P_i)$ sobre todas as $n!$ permutações de $N$, em que $P_i$ é o conjunto de jogadores que precedem $i$ na permutação. O valor satisfaz eficiência, simetria, a propriedade do jogador nulo e aditividade.

## Dedução

Agrupe as permutações pelo conjunto $S$ de jogadores que precedem o jogador $i$. Para um $S$ fixo de tamanho $k$, os jogadores de $S$ podem ser ordenados de $k!$ maneiras e os $n-k-1$ jogadores restantes de $(n-k-1)!$ maneiras, de modo que a fração de todas as $n!$ permutações com conjunto predecessor $S$ é $k!(n-k-1)!/n!$. A contribuição marginal do jogador $i$ é sempre $v(S\cup\{i\})-v(S)$, então somar sobre $S$ fornece a fórmula. Para $n=3$: $S=\varnothing$ tem peso $1/3$, cada coalizão unitária tem peso $1/6$ e o par dos outros jogadores tem peso $1/3$, o que coincide com a expressão para três jogadores.

## Exemplo resolvido

Considere um jogo de produção com três jogadores, sem valor para coalizões unitárias, valores de par $p=30$ e valor da grande coalizão $V=120$. Para o jogador 1, a contribuição marginal é 0 ao começar sozinho, 30 ao se juntar a um dos jogadores 2 ou 3, e $120-30=90$ ao se juntar a ambos. Os pesos são $1/3$ sobre o conjunto predecessor vazio, $1/6$ sobre cada conjunto predecessor unitário e $1/3$ sobre o conjunto predecessor de par:
$$\phi_1=\frac13(0)+\frac16(30)+\frac16(30)+\frac13(90)=5+5+30=40.$$
Por simetria, cada jogador recebe 40 e os três valores somam 120.

## Contraexemplo

O valor de Shapley não precisa estar no núcleo (core) de um jogo TU geral. Em um jogo com três jogadores em que a grande coalizão vale 0, mas cada par vale 30 e as coalizões unitárias valem 0, a simetria faz com que cada jogador receba 0 pelo valor de Shapley, enquanto os pares podem ganhar 30 juntos. Uma alocação que dá 0 a cada jogador é bloqueada por qualquer par, de modo que o valor de Shapley está fora de um núcleo vazio. A condição de existência do núcleo é separada dos axiomas de Shapley.

### Erro comum

Os estudantes frequentemente calculam a média da contribuição marginal de um jogador apenas sobre os tamanhos de coalizão ponderados igualmente, em vez de ponderar pelo número de ordenações, ou confundem o valor de Shapley com a média de $v(S)/|S|$ sobre as coalizões que contêm o jogador. Use exatamente os pesos de permutação $|S|!(n-|S|-1)!/n!$.

## Conceitos relacionados

Esta aula se baseia em Jogos coalizionais com utilidade transferível e Fatoriais. Ela fornece a base para Jogos de votação ponderada e índice de poder de Banzhaf e Jogos cooperativos convexos supermodulares.
