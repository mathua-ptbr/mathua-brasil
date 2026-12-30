# Canais discretos sem memória e matrizes de transição

Um canal discreto sem memória especifica a lei condicional de um símbolo de saída dado um símbolo de entrada, e usos sucessivos são condicionalmente independentes. Sua matriz de transição é o objeto central para calcular distribuições de saída, entropia condicional e informação mútua.

## Canais discretos sem memória e matrizes de transição

Um canal discreto sem memória consiste em um alfabeto de entrada finito $\mathcal X$, um alfabeto de saída finito $\mathcal Y$ e uma matriz estocástica $W(y\mid x)$ com $W(y\mid x)\ge 0$ e $\sum_{y\in\mathcal Y}W(y\mid x)=1$ para cada entrada $x$. A ausência de memória significa que, para uma sequência de entradas $x^n$, a lei de saída se fatora como
$$p(y^n\mid x^n)=\prod_{i=1}^n W(y_i\mid x_i).$$
Para uma distribuição de entrada $p(x)$, a lei conjunta é $p(x,y)=p(x)W(y\mid x)$ e a marginal de saída é $r(y)=\sum_x p(x)W(y\mid x)$.

## Composição de canais e entropia condicional de saída

Dada uma distribuição de entrada $p(x)$, a entropia condicional de saída é a entropia média das linhas
$$H(Y\mid X)=\sum_x p(x)H(W(\cdot\mid x))=-\sum_{x,y}p(x)W(y\mid x)\log_2 W(y\mid x).$$
A informação mútua por uso do canal é $I(X;Y)=H(Y)-H(Y\mid X)$, em que $H(Y)$ usa a marginal de saída $r$. Se um canal $W_1$ é seguido por um canal $W_2$, a composição é $W_2(y\mid x)=\sum_z W_1(z\mid x)W_2(y\mid z)$ e permanece um canal discreto sem memória, pois o estado interno é somado a cada uso.

## Avaliações resolvidas e suporte de erro zero

Para avaliar um canal sobre uma distribuição de entrada, primeiro forme as massas conjuntas $p(x)W(y\mid x)$ e some as linhas para obter a marginal de saída. Um canal tem distinguibilidade com erro zero apenas quando os conjuntos de saída são disjuntos: se duas entradas compartilham uma saída com probabilidade positiva, alguma ambiguidade permanece. Para um canal binário com probabilidades de transição $W(1\mid 0)$ e $W(1\mid 1)$, a probabilidade de saída igual a um é $r(1)=p(0)W(1\mid 0)+p(1)W(1\mid 1)$ e as duas entropias condicionais são $h_2(W(1\mid 0))$ e $h_2(W(1\mid 1))$.

## Dedução

Para um canal discreto sem memória, a ausência de memória fatora a lei de bloco como $p(y^n\mid x^n)=\prod_{i=1}^n W(y_i\mid x_i)$. Para uma distribuição de entrada $p(x)$, a marginal de saída é $r(y)=\sum_x p(x)W(y\mid x)$, e a média das entropias das linhas fornece
$$H(Y\mid X)=\sum_x p(x)H(W(\cdot\mid x))=-\sum_{x,y}p(x)W(y\mid x)\log_2 W(y\mid x).$$
Portanto, $I(X;Y)=H(Y)-H(Y\mid X)=\sum_{x,y}p(x)W(y\mid x)\log_2(W(y\mid x)/r(y))$. Compor $W_1$ seguido por $W_2$ fornece $W_2(y\mid x)=\sum_z W_1(z\mid x)W_2(y\mid z)$.

## Exemplo resolvido

Considere um canal binário sem memória com $W(1\mid 0)=1/4$, $W(1\mid 1)=3/4$ e distribuição de entrada $p(0)=3/4$, $p(1)=1/4$. A probabilidade de saída igual a um é
$$r(1)=\tfrac34\cdot\tfrac14+\tfrac14\cdot\tfrac34=\tfrac{3}{16}+\tfrac{3}{16}=\tfrac38.$$
A probabilidade conjunta $P(X=1,Y=0)$ é $p(1)W(0\mid 1)=\tfrac14\cdot\tfrac14=\tfrac1{16}$. A entropia de saída é $H(Y)=h_2(3/8)=0,954434$ bits e $H(Y\mid X)=\tfrac34 h_2(1/4)+\tfrac14 h_2(3/4)=h_2(1/4)=0,811278$ bits, pois $h_2(3/4)=h_2(1/4)$. Assim, $I(X;Y)=0,954434-0,811278=0,143156$ bits.

## Contraexemplo

Entrada uniforme nem sempre maximiza a informação mútua. Para um canal binário com $W(1\mid 0)=0$ e $W(1\mid 1)=1/2$, a entrada uniforme fornece probabilidade de saída $1/4$ e informação mútua $h_2(1/4)-\tfrac12 h_2(1/2)=0,811278-0,5=0,311278$ bits. Escolher $p(1)=0,4$ fornece probabilidade de saída 0,2 e $I=h_2(0,2)-0,4=0,721928-0,4=0,321928$ bits, que é maior. O canal não é simétrico, então a entrada uniforme não é ótima.

### Erro comum

Um erro comum é calcular a informação mútua como $H(Y)-H(X)$ em vez de $H(Y)-H(Y\mid X)$, ou esquecer a distribuição de entrada ao formar a marginal de saída. Outro erro é supor a fatoração sem memória para um canal com realimentação ou memória; a lei de produto $p(y^n\mid x^n)=\prod W(y_i\mid x_i)$ faz parte da definição e deve ser verificada.

## Conceitos relacionados

Esta aula se baseia em informação mútua e matrizes de transição e leva aos canais binário simétrico e de apagamento, à capacidade de canal e à típicalidade conjunta.
