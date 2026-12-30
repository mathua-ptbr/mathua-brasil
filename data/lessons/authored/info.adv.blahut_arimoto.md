# Otimização alternada de Blahut-Arimoto

O algoritmo de Blahut-Arimoto calcula a capacidade de um canal discreto sem memória alternando atualizações da distribuição de entrada e de uma posterior auxiliar sobre a entrada dado a saída. É um exemplo concreto de otimização convexa alternada com convergência monótona.

## Iteração de Blahut-Arimoto para capacidade de canal

Seja $W(y\mid x)$ um canal com alfabetos de entrada e saída finitos. Comece de qualquer distribuição de entrada estritamente positiva $q^{(0)}(x)$. Na iteração $k$, calcule a distribuição de saída
$$r^{(k)}(y)=\sum_x q^{(k)}(x)W(y\mid x)$$
e a posterior auxiliar
$$Q^{(k)}(x\mid y)=\frac{q^{(k)}(x)W(y\mid x)}{r^{(k)}(y)}$$
sempre que $r^{(k)}(y)>0$. A próxima distribuição de entrada é
$$q^{(k+1)}(x)=\frac{q^{(k)}(x)\,2^{D(W(\cdot\mid x)\Vert r^{(k)})}}{\sum_{x'}q^{(k)}(x')\,2^{D(W(\cdot\mid x')\Vert r^{(k)})}}.$$
Equivalentemente, a atualização multiplica a probabilidade de entrada atual pela exponencial da divergência daquela linha de entrada em relação à distribuição de saída atual e renormaliza.

## Otimização alternada e convergência

A identidade
$$I(q,W)=\max_{Q(x\mid y)}\sum_{x,y}q(x)W(y\mid x)\log_2\frac{Q(x\mid y)}{q(x)}$$
é uma representação variacional da informação mútua em que o máximo sobre $Q$ é atingido na posterior verdadeira. A maximização alternada sobre $Q$ e $q$ fornece os passos de Blahut-Arimoto. O objetivo $I(q^{(k)},W)$ aumenta monotonicamente e converge para a capacidade do canal $C=\max_q I(q,W)$. A sequência converge geometricamente perto de um ótimo único quando o maximizador é único e a uma taxa governada pela segunda derivada da informação mútua. Arimoto estendeu a mesma iteração para taxa-distorção e outros problemas convexos de informação.

## Atualização da saída e posterior auxiliar

A atualização da saída $r(y)=\sum_x q(x)W(y\mid x)$ é apenas a lei marginal de $Y$ sob a lei de entrada atual. A posterior $Q(x\mid y)=q(x)W(y\mid x)/r(y)$ é a regra de Bayes normalizada sobre as entradas. Para um canal binário com $W(1\mid 0)=a$, $W(1\mid 1)=b$ e $q(0)=q_0$, tem-se $r(1)=q_0a+(1-q_0)b$ e $Q(0\mid 1)=q_0a/r(1)$. Em um ponto fixo que atinge a capacidade, a lei de entrada atualizada é igual à anterior, de modo que todo símbolo de entrada ativo tem a mesma divergência $D(W(\cdot\mid x)\Vert r)=C$ e os símbolos inativos têm divergência menor.

## Dedução

Comece de $I(q,W)=\sum_{x,y}q(x)W(y\mid x)\log_2(W(y\mid x)/r(y))$ com $r(y)=\sum_x q(x)W(y\mid x)$. Maximizar sobre a posterior $Q(x\mid y)$ com $q$ fixo fornece a regra de Bayes $Q(x\mid y)=q(x)W(y\mid x)/r(y)$. Maximizar sobre $q$ com $r$ mantido fixo no denominador fornece
$$q^{(k+1)}(x)\propto q^{(k)}(x)\,2^{D(W(\cdot\mid x)\Vert r^{(k)})},$$
a atualização exponencial-divergência renormalizada. Alternar as duas maximizações não pode diminuir o objetivo e, em um ponto fixo, todo símbolo de entrada ativo tem a mesma divergência $D(W(\cdot\mid x)\Vert r)=C$.

## Exemplo resolvido

Considere um canal binário com $W(1\mid 0)=1/4$, $W(1\mid 1)=3/4$ e entrada inicial $q(0)=3/4$, $q(1)=1/4$. A probabilidade de saída é
$$r(1)=\tfrac34\cdot\tfrac14+\tfrac14\cdot\tfrac34=\tfrac{3}{16}+\tfrac{3}{16}=\tfrac38.$$
A posterior auxiliar para a entrada 0 dada a saída 1 é
$$Q(0\mid 1)=\frac{(3/4)(1/4)}{3/8}=\frac{3/16}{3/8}=\frac12.$$
A informação mútua nessa entrada é $I(q,W)=H(3/8)-\tfrac34 h_2(1/4)-\tfrac14 h_2(3/4)=0,954434-0,811278=0,143156$ bits. Como as linhas são simétricas e o ótimo é uniforme, a atualização move $q$ em direção a $(1/2,1/2)$, onde a informação mútua atinge a capacidade $1-h_2(1/4)=0,188722$ bits.

## Contraexemplo

Uma única atualização de Blahut-Arimoto não atinge a capacidade para um canal assimétrico. Considere o canal binário com $W(1\mid 0)=0$ e $W(1\mid 1)=1/2$, em que a entrada uniforme fornece informação mútua de 0,311278 bits, enquanto a capacidade é maior. Calcular a divergência de cada linha em relação à saída uniforme $r(1)=1/4$ fornece valores diferentes para as duas entradas, de modo que a atualização multiplicativa altera as probabilidades de entrada e aumenta a informação mútua. Um único passo permanece abaixo do ótimo, e a convergência exige atualizações alternadas repetidas.

### Erro comum

Um erro comum é calcular $Q(x\mid y)$ usando a distribuição de entrada atualizada em vez da $q^{(k)}$ atual, ou normalizar $Q$ sobre as saídas em vez de sobre as entradas. Outro erro é definir $r(y)$ dividindo pelo número de saídas em vez de marginalizar $q(x)W(y\mid x)$. O algoritmo exige ambas as atualizações na ordem correta e usa a iterada atual em cada passo.

## Conceitos relacionados

Esta aula se baseia em capacidade de canal e otimização alternada e se conecta à divergência KL, à dualidade convexa e ao cálculo de taxa-distorção.
