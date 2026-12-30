# Otimização da capacidade de um canal de informação

A capacidade de um canal é a informação mútua máxima que pode ser transferida por uso, otimizada sobre todas as distribuições de entrada. É um único número associado ao canal que governa a taxa assintótica de comunicação confiável.

## Capacidade como supremo da informação mútua

Para um canal discreto sem memória $W(y\mid x)$, a capacidade de informação em bits por uso é
$$C=\max_{p_X} I(X;Y)=\max_{p_X}\sum_{x,y}p_X(x)W(y\mid x)\log_2\frac{W(y\mid x)}{r(y)},$$
onde $r(y)=\sum_x p_X(x)W(y\mid x)$. O máximo é tomado sobre as distribuições de probabilidade $p_X$ no alfabeto de entrada finito. Para cada $p_X$ fixada, o valor $I(X;Y)$ é calculado a partir da marginal de saída induzida e da lei condicional $W$. A capacidade depende apenas da matriz do canal e não dos dados a priori.

## Otimização sobre as distribuições de entrada

O funcional $p_X\mapsto I(p_X,W)$ é côncavo em $p_X$, pois a informação mútua é côncava na distribuição de entrada para um canal fixo. Como o simplex das distribuições de entrada é compacto e o funcional é contínuo, o máximo existe e pode ser encontrado por otimização côncava. As cotas superiores padrão são $C\le\log_2|\mathcal X|$ e $C\le\log_2|\mathcal Y|$, pois $I(X;Y)\le H(X)\le\log_2|\mathcal X|$ e $I(X;Y)\le H(Y)\le\log_2|\mathcal Y|$. Canais fracamente simétricos têm ótimo em forma fechada com entrada uniforme.

## Cotas superiores e interpretação operacional

Operacionalmente, um código de bloco de taxa $R=(\log_2 M)/n$ bits por uso é atingível quando $R<C$: para todo $\epsilon>0$ existe, para $n$ grande, um código com $M\ge 2^{n(C-\epsilon)}$ mensagens e probabilidade de erro de bloco no máximo $\epsilon$. Reciprocamente, se $R>C$, a probabilidade de erro não pode tender a zero. A capacidade, portanto, separa as taxas nas quais a comunicação confiável é possível das taxas nas quais ela é impossível, sem especificar a construção do código.

## Teorema

Para um canal discreto sem memória $W(y\mid x)$, a capacidade de informação $C=\max_{p_X}I(X;Y)$ é igual ao supremo das taxas $R=(\log_2 M)/n$ para as quais existem códigos de bloco com probabilidade de erro tendendo a zero. Taxas abaixo de $C$ são atingíveis por codificação aleatória e taxas acima de $C$ são excluídas pela recíproca de Fano. A informação mútua é côncava em $p_X$ e o simplex é compacto, logo o máximo existe, e $I(X;Y)\le H(X)\le\log_2|\mathcal X|$ juntamente com $I(X;Y)\le H(Y)\le\log_2|\mathcal Y|$ fornece as duas cotas superiores elementares.

## Exemplo resolvido

Considere o canal binário $W(1\mid 0)=1/8$ e $W(1\mid 1)=3/4$ com entrada uniforme. A probabilidade de saída igual a um é
$$r(1)=\tfrac12\cdot\tfrac18+\tfrac12\cdot\tfrac34=\tfrac1{16}+\tfrac{6}{16}=\tfrac{7}{16}.$$
A entropia de saída é $H(Y)=h_2(7/16)=0.988699$ bits. A entropia condicional de saída é $H(Y\mid X)=\tfrac12 h_2(1/8)+\tfrac12 h_2(3/4)=0.5(0.543564+0.811278)=0.677421$ bits. Logo, com entrada uniforme, $I(X;Y)=0.988699-0.677421=0.311278$ bits. Esta é uma cota inferior para a capacidade, que é igual a 0.311278 bits se a otimização confirmar que a entrada uniforme é ótima para este canal.

## Contraexemplo

A capacidade não é a informação mútua em uma distribuição de entrada arbitrária. Para um BSC com probabilidade de cruzamento $1/4$, a capacidade é $1-h_2(1/4)=0.188722$ bits, atingida com entrada uniforme. Se a entrada for enviesada com $p(1)=0.9$, então a saída também é enviesada e o cálculo direto fornece $I\approx 0.070013$ bits, muito menor que a capacidade. Maximizar exige buscar sobre as distribuições de entrada em vez de fixar uma escolha conveniente.

### Erro comum

Um erro frequente é maximizar apenas $H(Y)$ ignorando $H(Y\mid X)$, ou supor que a entrada uniforme é sempre ótima. Outro equívoco é acreditar que a capacidade depende da distribuição da fonte; ela é uma propriedade apenas da lei de transição do canal, enquanto a taxa efetiva para uma dada distribuição de entrada é a informação mútua $I(p_X,W)$.

## Conceitos relacionados

Esta aula se apoia em matrizes de transição de DMC e em exemplos de BSC/BEC e conduz a canais simétricos, à atingibilidade da codificação e à recíproca da codificação.
