# Canais gaussianos paralelos e preenchimento por água

Um canal gaussiano paralelo consiste em vários subcanais AWGN independentes que compartilham um orçamento total de potência de transmissão. A alocação ótima não é a divisão igualitária, mas o preenchimento por água, que dá mais potência aos subcanais mais silenciosos até que os modos ativos compartilhem um nível de água comum.

## Canais gaussianos paralelos e restrição de potência total

Considere $m$ subcanais gaussianos reais independentes $Y_i=X_i+Z_i$ com $Z_i\sim N(0,N_i)$ e restrição de potência média $\sum_{i=1}^m \mathbb E[X_i^2]\le P$, com $P_i\ge 0$ e $\sum_i P_i\le P$. A capacidade é a soma das capacidades de cada subcanal:
$$C=\max_{P_i\ge0,\ \sum P_i\le P}\sum_{i=1}^m \frac12\log_2\left(1+\frac{P_i}{N_i}\right).$$
Isso decorre do fato de que os subcanais são independentes e entradas gaussianas maximizam cada termo dada a potência alocada a ele. A otimização é uma alocação de recursos côncava sobre um simplex.

## Alocação por preenchimento por água

A condição do multiplicador de Lagrange para um canal ativo $P_i>0$ exige que o ganho marginal seja constante:
$$\frac{1}{N_i+P_i}=\nu^{-1},\qquad P_i=(\nu-N_i)^+,$$
onde $\nu$ é o nível de água escolhido de modo que $\sum_i(\nu-N_i)^+=P$. Canais com variância de ruído $N_i\ge\nu$ recebem potência zero e são desligados. Para dois canais ativos, a forma fechada é
$$\nu=\frac{P+N_1+N_2}{2},\qquad P_1=\frac{P+N_2-N_1}{2},\qquad P_2=\frac{P+N_1-N_2}{2}.$$
Ambos estão ativos exatamente quando $P>|N_1-N_2|$.

## Capacidade dos canais paralelos

Uma vez conhecidas as potências do preenchimento por água, a capacidade é a soma $C=\sum_{i:P_i>0}\frac12\log_2(1+P_i/N_i)$. Variâncias de ruído iguais fazem o preenchimento por água reduzir-se à alocação uniforme de potência $P_i=P/m$. Variâncias de ruído desiguais fazem os canais mais silenciosos receberem mais potência, pois sua capacidade marginal por unidade de potência é maior. A mesma estrutura de otimização convexa reaparece para canais seletivos em frequência, autovalores de MIMO e subcanais com ruído colorido.

## Dedução

Para subcanais reais independentes $Y_i=X_i+Z_i$ com $Z_i\sim N(0,N_i)$ e $\sum_i\mathbb E[X_i^2]\le P$, a capacidade é limitada por $\sum_i I(X_i;Y_i)\le\sum_i\tfrac12\log_2(1+P_i/N_i)$. Maximizar sujeito a $P_i\ge0$ e $\sum_i P_i\le P$ fornece a condição do multiplicador de Lagrange
$$\frac{1}{N_i+P_i}=\frac1\nu,\qquad P_i=(\nu-N_i)^+,$$
onde $\nu$ satisfaz $\sum_i(\nu-N_i)^+=P$. Qualquer subcanal com $N_i\ge\nu$ não recebe potência, e a forma fechada para dois canais decorre da resolução da restrição de soma.

## Exemplo resolvido

Tome dois canais gaussianos reais paralelos com variâncias de ruído $N_1=1$ e $N_2=4$ e potência total $P=6$. Como $P>|N_1-N_2|=3$, ambos os canais estão ativos e
$$\nu=\frac{6+1+4}{2}=5.5,\quad P_1=\frac{6+4-1}{2}=4.5,\quad P_2=\frac{6+1-4}{2}=1.5.$$
A capacidade é
$$C=\tfrac12\log_2\left(1+\frac{4.5}{1}\right)+\tfrac12\log_2\left(1+\frac{1.5}{4}\right)=\tfrac12\log_2 5.5+\tfrac12\log_2 1.375=1.459432\text{ bits por uso}.$$
A alocação igualitária de potência $P_1=P_2=3$ em vez disso dá $\tfrac12\log_2 4+\tfrac12\log_2 1.75=1.403678$ bits, estritamente menor que o preenchimento por água.

## Contraexemplo

A alocação igualitária de potência não atinge a capacidade em geral. Com os mesmos ruídos $N_1=1$, $N_2=4$ e potência 6, potências iguais dão capacidade 1.403678 bits por uso, enquanto o preenchimento por água dá 1.459432 bits. A diferença é 0.055754 bits por uso, obtida ao mover potência do segundo canal mais ruidoso para o primeiro canal mais silencioso. Por outro lado, despejar toda a potência em um único canal também perde, pois os rendimentos decrescentes limitam sua capacidade logarítmica.

### Erro comum

Um erro comum é usar o preenchimento por água sem a parte positiva $(\nu-N_i)^+$, atribuindo potência negativa a canais ruidosos quando a forma fechada é negativa. Outro erro é maximizar a soma das potências em vez de usar a igualdade da restrição de potência total; potência não utilizada nunca ajuda, então a restrição é ativa, mas um canal ainda pode receber zero por meio da parte positiva.

## Conceitos relacionados

Esta aula baseia-se na capacidade AWGN e na otimização convexa e leva ao ruído gaussiano colorido, canais MIMO e carregamento prático de potência em OFDM.
