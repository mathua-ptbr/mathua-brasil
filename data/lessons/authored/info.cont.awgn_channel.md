# Canal de ruído gaussiano branco aditivo

O canal de ruído gaussiano branco aditivo é o canal canônico de entrada contínua da teoria da informação. Sua capacidade é dada por um logaritmo da relação sinal-ruído e é atingida por entradas gaussianas sob uma restrição de potência média.

## Modelo do canal AWGN e capacidade

Um canal de ruído gaussiano branco aditivo real de tempo discreto satisfaz $Y_i=X_i+Z_i$, em que a sequência de ruído $Z_i$ é independente e identicamente distribuída $N(0,N)$ e independente das entradas. A entrada está sujeita a uma restrição de potência média $\frac1n\sum_{i=1}^n X_i^2\le P$ com probabilidade tendendo a um. A capacidade em bits por uso real do canal é
$$C=\tfrac12\log_2\left(1+\frac PN\right).$$
Para canais de banda base complexos com $N_0$ de ruído por dimensão complexa e potência $P$, a fórmula correspondente é $\log_2(1+P/N_0)$ bits por uso complexo, pois cada uso complexo tem duas dimensões reais.

## Relação sinal-ruído e eficiência espectral

Escreva $\mathrm{SNR}=P/N$ para a relação sinal-ruído linear. A capacidade aumenta monotonicamente com o SNR e com a potência disponível, e é côncava em $\mathrm{SNR}$. Em decibéis, a relação é $\mathrm{SNR}_{\mathrm{dB}}=10\log_{10}(P/N)$, de modo que um aumento de 10 dB multiplica o SNR linear por dez. Para atingir uma eficiência espectral alvo $R$ bits por uso real com erro tendendo a zero, o SNR linear mínimo necessário é
$$\frac PN=2^{2R}-1.$$
Essa inversão segue diretamente ao resolver $R=\tfrac12\log_2(1+P/N)$ para $P/N$.

## SNR necessário e pontos de operação

A capacidade do AWGN é atingida escolhendo-se $X\sim N(0,P)$ independente entre os usos. A recíproca usa a desigualdade da potência da entropia ou a desigualdade da entropia máxima para variáveis gaussianas: $I(X;Y)=h(Y)-h(Y\mid X)=h(Y)-h(Z)\le \tfrac12\log_2(2\pi e(P+N))-\tfrac12\log_2(2\pi eN)=\tfrac12\log_2(1+P/N)$. Sob uma restrição de potência de pico ou de constelação discreta, a fórmula gaussiana é um limite superior e a taxa atingível é menor.

## Dedução

Para $Y=X+Z$ com $Z\sim N(0,N)$ independente de $X$ e $\mathbb E[X^2]\le P$, escreva $I(X;Y)=h(Y)-h(Y\mid X)=h(Y)-h(Z)$. O limite da entropia máxima gaussiana fornece $h(Y)\le\tfrac12\log_2(2\pi e(P+N))$ e $h(Z)=\tfrac12\log_2(2\pi e N)$, logo
$$I(X;Y)\le\tfrac12\log_2(1+P/N).$$
Escolher $X\sim N(0,P)$ faz $Y\sim N(0,P+N)$ e atinge a igualdade. Resolver $R=\tfrac12\log_2(1+P/N)$ para $P/N$ fornece $P/N=2^{2R}-1$.

## Exemplo resolvido

Um canal AWGN real tem potência de sinal $P=9$ e variância de ruído $N=1$. Sua capacidade é
$$C=\tfrac12\log_2(1+9)=\tfrac12\log_2 10=1,660964\text{ bits por uso do canal}.$$
Para uma relação sinal-ruído de 10 dB, a relação linear é $10^{10/10}=10$, então a capacidade é
$$\tfrac12\log_2(1+10)=\tfrac12\log_2 11=1,729716\text{ bits por uso}.$$
Para operar com eficiência espectral $R=1,5$ bits por uso real, o SNR linear mínimo é $2^{3}-1=7$, que é $10\log_{10}7\approx 8,451$ dB. Dobrar a eficiência espectral para 2 bits por uso exige $2^{4}-1=15$, mais que o dobro do SNR linear, ilustrando o custo exponencial da taxa.

## Contraexemplo

Entradas gaussianas são ótimas apenas sob uma restrição de potência média. Suponha que o transmissor esteja restrito à sinalização binária antipodal com $X\in\{-\sqrt P,+\sqrt P\}$. A entropia da entrada é no máximo 1 bit por uso, enquanto a fórmula da capacidade gaussiana com SNR $P/N=15$ daria $\tfrac12\log_2 16=2$ bits por uso. Nenhum esquema de entrada binária pode atingir dois bits por uso, independentemente do comprimento do bloco, de modo que a fórmula gaussiana é um limite superior e não uma taxa atingível para esse alfabeto restrito.

### Erro comum

Um erro comum é omitir o fator $1/2$ para um canal de banda base real e escrever $\log_2(1+P/N)$, o que conta dimensões complexas. Outro erro é tratar decibéis como lineares e calcular a capacidade diretamente a partir de $P_{dB}/N_{dB}$ em vez de converter $10^{\mathrm{SNR}_{dB}/10}$. A fórmula exige a relação de potência linear e uma contagem consistente de dimensões reais ou complexas.

## Conceitos relacionados

Esta aula se baseia em entropia diferencial e entropia máxima gaussiana e leva a Shannon-Hartley, compromissos entre potência e largura de banda e canais gaussianos paralelos.
