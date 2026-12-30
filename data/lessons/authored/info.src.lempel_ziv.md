# Análise de dicionário e compressão de Lempel-Ziv

A codificação de Lempel-Ziv analisa uma cadeia de origem em frases e armazena cada frase referindo-se a uma frase anterior mais um novo símbolo. É um esquema universal que se adapta à estrutura empírica da entrada sem conhecer previamente a distribuição da fonte.

## Análise de dicionário e frases de LZ78

O LZ78 constrói um dicionário que contém a frase vazia. Percorrendo da esquerda para a direita, ele estende a frase atual até que acrescentar o próximo símbolo produza uma cadeia que ainda não está no dicionário. Essa nova cadeia torna-se uma entrada do dicionário e uma frase, codificada como o ponteiro para o seu prefixo e o novo símbolo. A análise então recomeça após esse símbolo. Cada frase é nova e o dicionário cresce em uma entrada por frase, de modo que, após $m$ frases, há $m+1$ entradas, incluindo a frase vazia.

## Limites de compressão para análise universal

O número de frases $c(s)$ em uma cadeia de comprimento $n$ sobre um alfabeto de tamanho $k$ satisfaz $c(s)\le n/(1-\epsilon)\log_k n$ para $n$ grande e um $\epsilon$ pequeno adequado, por um argumento de contagem de frases: se há $c$ frases, seu comprimento total é no máximo a soma dos comprimentos necessários para distingui-las no dicionário. Para uma fonte estacionária ergódica, o comprimento comprimido por símbolo converge para a taxa de entropia $H(\mathcal X)$, porque o dicionário acaba contendo essencialmente todas as frases de alta probabilidade. A convergência é lenta, mas não exige nenhum modelo da fonte.

## Capacidade do dicionário e codificação de ponteiros

O número de cadeias binárias não vazias distintas de comprimento no máximo $L$ é
$$\sum_{m=1}^{L}2^m=2^{L+1}-2.$$
Se o dicionário contém atualmente $D$ frases, um ponteiro deve selecionar entre $D+1$ opções, incluindo a frase vazia, o que exige $\lceil\log_2(D+1)\rceil$ bits. Cada frase também transmite o novo símbolo usando $\lceil\log_2 k\rceil$ bits para um alfabeto de tamanho $k$. Assim, o custo por frase cresce logaritmicamente com o tamanho do dicionário, enquanto cada frase cobre um número crescente de símbolos da fonte.

## Dedução

O LZ78 acrescenta uma nova entrada ao dicionário por frase, de modo que, após $c$ frases, o dicionário tem $c+1$ entradas, incluindo a frase vazia. Distinguir $c$ frases cujo comprimento total é $n$ por meio de seus prefixos no dicionário fornece o limite de contagem de frases $c(s)\le n/(1-\epsilon)\log_k n$ para $n$ grande. O número de cadeias binárias não vazias distintas de comprimento no máximo $L$ é
$$\sum_{m=1}^L 2^m=2^{L+1}-2,$$
de modo que um ponteiro para $D+1$ opções do dicionário custa $\lceil\log_2(D+1)\rceil$ bits, e o novo símbolo custa $\lceil\log_2 k\rceil$ bits sobre um alfabeto de tamanho $k$.

## Exemplo resolvido

Analise a cadeia binária 010011 com o LZ78. Lendo da esquerda para a direita, a primeira frase nova é 0, depois 1, depois 00, porque 0 está no dicionário e 00 é nova, e depois 11, porque 1 é conhecido e 11 é nova. A análise produz quatro frases e o dicionário após a análise tem cinco entradas, incluindo a cadeia vazia. Um dicionário de $D=10$ frases exige $\lceil\log_2 11\rceil=4$ bits de ponteiro. Um dicionário binário completo contendo todas as cadeias não vazias de comprimento no máximo 4 tem $2^5-2=30$ entradas.

## Contraexemplo

A compressão de Lempel-Ziv pode expandir cadeias muito curtas. A cadeia 01 é analisada em duas frases de comprimento um, e cada frase de LZ78 exige um ponteiro mais um bit de símbolo, de modo que a representação codificada usa mais do que os dois bits brutos da entrada. A otimalidade é assintótica para cadeias longas e fontes válidas; ela não garante que toda mensagem curta individual diminua.

### Erro comum

Um erro comum é omitir a frase vazia ao calcular a largura do ponteiro, usando $\lceil\log_2 D\rceil$ em vez de $\lceil\log_2(D+1)\rceil$. Outro erro é acreditar que o LZ78 precisa da distribuição da fonte ou que suas frases são todas símbolos únicos; as frases reutilizam entradas anteriores do dicionário e crescem com o tempo.

## Conceitos relacionados

Esta aula se apoia na taxa de entropia e na codificação aritmética e conduz à codificação universal de fonte e à redundância minimax.
