# Teorema da codificação de fonte sem ruído de Shannon

O teorema da codificação de fonte sem ruído de Shannon identifica a entropia como o custo assintótico exato da compressão sem perdas. Códigos de um único símbolo pagam no máximo um bit extra, enquanto códigos de bloco reduzem essa sobrecarga por símbolo a zero.

## Teorema da codificação de fonte sem ruído de Shannon

Seja $X$ uma fonte discreta com entropia finita $H(X)$ bits por símbolo. Para qualquer código binário unicamente decodificável, o comprimento esperado satisfaz $L\ge H(X)$ pela desigualdade de McMillan e pela desigualdade de Gibbs. Reciprocamente, existe um código de prefixo binário com comprimento esperado $L<H(X)+1$. Agrupar $n$ símbolos iid dá um comprimento esperado por símbolo que satisfaz
$$H(X)\le \frac{L_n}{n}<H(X)+\frac1n,$$
de modo que o ínfimo das taxas alcançáveis é $H(X)$ bits por símbolo.

## Codificação em blocos e limites de taxa

Para provar a alcançabilidade, atribua ao $i$-ésimo símbolo do bloco de comprimento $n$ o comprimento de Shannon $l_i=\lceil\log_2(1/p_i)\rceil$. Então $l_i<\log_2(1/p_i)+1$, de modo que tomar a esperança dá $L_n<H(X^n)+1=nH(X)+1$ para blocos iid. A soma de Kraft satisfaz $\sum_i 2^{-l_i}\le \sum_i p_i=1$, então os comprimentos são realizáveis por um código de prefixo. Dividir por $n$ fornece o limite por símbolo. A recíproca segue porque todo código de bloco é um código unicamente decodificável sobre o alfabeto de blocos e McMillan se aplica.

## Comprimentos ideais de palavra-código e alcançabilidade

Os comprimentos ideais são $l_i^*=\log_2(1/p_i)$ e satisfazem a igualdade de Kraft exatamente quando todas as probabilidades são potências de $1/2$. Para probabilidades gerais, arredondar para cima introduz no máximo um bit por símbolo, o que se torna desprezível em blocos longos. Probabilidades não diádicas, como $p=(1/3,1/3,1/3)$, exigem comprimento médio de código maior que $\log_2 3$ em um único símbolo, mas a diferença desaparece por símbolo à medida que o comprimento do bloco cresce, porque a codificação aritmética se aproxima do comprimento ideal em blocos.

## Exemplo resolvido

Seja uma fonte com probabilidades $(1/3,1/3,1/3)$. Sua entropia é $H=\log_2 3=1,584963$ bits. Os comprimentos de Shannon são $l_i=\lceil\log_2 3\rceil=2$ para cada símbolo, então o código de um único símbolo tem comprimento esperado $L=2$ bits. A diferença $L-H=0,415037$ bit está abaixo de um bit, como o teorema garante, e é estritamente positiva porque as probabilidades não são potências de $1/2$. Para um bloco de $n=4$ símbolos iid, o limite superior por símbolo é $H+1/4=1,834963$ bits, e para uma fonte diádica com $H=1,5$ bits os comprimentos $(1,2,2)$ atingem $L=H=1,5$ bits já no comprimento de bloco um.

## Contraexemplo

O teorema não promete que um código de prefixo de um único símbolo atinja $L=H$ para toda fonte. Para os três símbolos equiprováveis acima, todo código de prefixo binário tem comprimento esperado de pelo menos $5/3=1,666667$ bits e o código de Shannon dá 2 bits, ambos estritamente acima de $\log_2 3=1,584963$ bits. A diferença só se fecha quando o comprimento do bloco tende ao infinito ou quando as probabilidades são diádicas.

### Erro comum

Os estudantes frequentemente confundem o limite inferior da entropia com um comprimento alcançável de um único símbolo e afirmam que a codificação uniforme de 2 bits é ótima para três símbolos, ou afirmam que a codificação de Shannon sempre produz um código de Huffman. Os comprimentos de Shannon são uma ferramenta construtiva de alcançabilidade com $L<H+1$, enquanto a codificação de Huffman dá o ótimo exato para uma fonte fixa e comprimento de bloco um.

## Conceitos relacionados

Esta aula se baseia em Kraft e McMillan e se conecta à codificação de Huffman, à codificação de Shannon-Fano-Elias e aos argumentos de bloco da AEP.
