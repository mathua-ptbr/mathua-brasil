# Codificação de Shannon-Fano-Elias e codificação aritmética

A codificação de Shannon-Fano-Elias converte probabilidades acumuladas em intervalos binários e seleciona um ponto próximo ao ponto médio de cada intervalo. A codificação aritmética estende a mesma ideia de intervalo de um único símbolo para blocos inteiros, atingindo a entropia por símbolo no limite.

## Atribuição de intervalos e probabilidades acumuladas

Ordene os símbolos da fonte de modo que cada um tenha probabilidade $p(x)>0$ e defina a distribuição acumulada $F(x)=\sum_{y<x}p(y)$ e o ponto médio $\bar F(x)=F(x)+p(x)/2$. O intervalo $[F(x),F(x)+p(x))$ particiona $[0,1)$. O ponto médio está estritamente dentro de seu intervalo e sua expansão binária codifica o símbolo. Os intervalos de símbolos diferentes são disjuntos e cobrem o intervalo unitário.

## Comprimentos de palavra-código de Shannon-Fano-Elias

A palavra-código SFE para o símbolo $x$ é a expansão binária de $\bar F(x)$ truncada em
$$l(x)=\left\lceil\log_2\frac1{p(x)}\right\rceil+1$$
bits. Adicionar o bit extra faz com que o intervalo diádico representado de comprimento $2^{-l(x)}$ caiba dentro do intervalo do símbolo, pois $2^{-l(x)}\le p(x)/2$. O código resultante é livre de prefixo e tem comprimento esperado $L<H(X)+2$, já que $l(x)<\log_2(1/p(x))+2$ e tomar a esperança fornece o limitante. Ele costuma ficar dentro de dois bits da entropia, em vez de um bit como na codificação de Huffman.

## Codificação aritmética como limite de comprimento de bloco

A codificação aritmética aplica a subdivisão de intervalos a uma sequência inteira. Cada novo símbolo mapeia o intervalo atual para um subintervalo proporcional à sua probabilidade. Após $n$ símbolos, o intervalo final tem comprimento $\prod_{i=1}^n p(x_i)$ e qualquer ponto dentro dele identifica a sequência com cerca de $\sum_i\log_2(1/p(x_i))$ bits. Para uma fonte ergódica, o comprimento médio por símbolo tende à taxa de entropia $H(\mathcal X)$, de modo que a sobrecarga constante da SFE de símbolo único desaparece por símbolo no limite de bloco.

## Dedução

Ordene os símbolos e defina $F(x)=\sum_{y<x}p(y)$ e $\bar F(x)=F(x)+p(x)/2$. O ponto médio está dentro do intervalo $[F(x),F(x)+p(x))$. Truncar a expansão binária de $\bar F(x)$ em
$$l(x)=\left\lceil\log_2\frac1{p(x)}\right\rceil+1$$
bits representa um intervalo diádico de comprimento $2^{-l(x)}\le p(x)/2$ em torno do ponto médio, que está dentro do intervalo do símbolo. Portanto, palavras-código diferentes não podem ser prefixos uma da outra. Como $l(x)<\log_2(1/p(x))+2$, a média fornece $L<H(X)+2$.

## Exemplo resolvido

Considere a fonte ordenada com probabilidades $(1/4,1/4,1/2)$ nos símbolos $a,b,c$. As probabilidades acumuladas são $F(a)=0$, $F(b)=1/4$ e $F(c)=1/2$. Os pontos médios são $\bar F(a)=1/8$, $\bar F(b)=1/4+1/8=3/8$ e $\bar F(c)=1/2+1/4=3/4$. Seus comprimentos SFE são $\lceil\log_2 4\rceil+1=3$ para $a$, 3 para $b$ e $\lceil\log_2 2\rceil+1=2$ para $c$. Truncar as expansões binárias fornece as palavras-código 001, 011 e 11, cuja soma de Kraft é $1/8+1/8+1/4=1/2$. O comprimento esperado é $\tfrac14\cdot3+\tfrac14\cdot3+\tfrac12\cdot2=2.5$ bits, enquanto $H=1.5$ bits, de modo que a penalidade da SFE ultrapassa um bit e permanece abaixo do limitante superior $H+2=3.5$ bits.

## Contraexemplo

O limitante SFE $L<H+2$ não pode ser melhorado para $L<H+1$ em geral. Para a fonte ternária uniforme $p=(1/3,1/3,1/3)$, a entropia é $\log_2 3=1.584963$ bits, enquanto todo comprimento SFE é $\lceil\log_2 3\rceil+1=3$ bits, logo $L=3>H+1=2.584963$. A codificação de Huffman melhora essa fonte para comprimento médio $5/3$ bits.

### Erro comum

Um erro comum é truncar $\bar F(x)$ em $\lceil\log_2(1/p(x))\rceil$ bits e descartar o bit extra de guarda, o que pode causar sobreposição de intervalos binários em fronteiras diádicas. Outro erro é confundir SFE com codificação aritmética e afirmar que a SFE atinge a entropia exatamente para símbolos únicos; a codificação aritmética atinge a entropia apenas no limite de bloco.

## Conceitos relacionados

Esta aula se baseia na codificação de fonte de Shannon e prepara para compressão por dicionário, prática de codificação aritmética e codificação universal.
